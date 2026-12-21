package proxy

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
)

func (p *Proxy) forward(w http.ResponseWriter, r *http.Request, host string, rt route) {
	up, err := p.upstreamFor(host)
	if err != nil {
		p.fail(w, r, host, http.StatusBadGateway, "UNKNOWN", "invalid registry host")
		return
	}
	in := r.URL.Query()
	digest := in.Get("digest")
	if digest != "" && !digestRe.MatchString(digest) {
		p.fail(w, r, host, http.StatusBadRequest, "DIGEST_INVALID", "invalid digest")
		return
	}
	upload := rt.kind == "blobs/uploads"
	target, _ := url.Parse(up.base + "/v2/" + rt.repo + "/" + rt.kind + "/" + rt.ref)
	q := url.Values{}
	actions := "pull"
	if rt.write {
		actions = "push,pull"
	}
	scopes := []string{"repository:" + rt.repo + ":" + actions}
	mounted := ""
	switch {
	case upload && rt.ref != "":
		p.mu.Lock()
		s, ok := p.sessions[rt.ref]
		p.mu.Unlock()
		if !ok || s.host != host || s.repo != rt.repo {
			p.fail(w, r, host, http.StatusNotFound, "BLOB_UPLOAD_UNKNOWN", "unknown upload session")
			return
		}
		c := *s.url
		target, q = &c, c.Query()
	case upload:
		// Cross-repository mount: within this registry only (the query names a
		// repository, never a host); the destination is allowed (checked above).
		if from, mount := in.Get("from"), in.Get("mount"); repoName.MatchString(from) && digestRe.MatchString(mount) {
			mounted = mount
			q.Set("mount", mount)
			q.Set("from", from)
			scopes = append(scopes, "repository:"+from+":pull")
		}
	case rt.kind == "tags/list":
		for _, k := range []string{"n", "last"} {
			if v := in.Get(k); v != "" {
				q.Set(k, v)
			}
		}
		target.Path = strings.TrimSuffix(target.Path, "/")
	case rt.kind == "referrers":
		if v := in.Get("artifactType"); v != "" {
			q.Set("artifactType", v)
		}
	}
	if digest != "" {
		q.Set("digest", digest)
	}
	target.RawQuery = q.Encode()

	withBody := r.Method != http.MethodGet && r.Method != http.MethodHead && r.ContentLength != 0
	vmBody := &countingBody{r: r.Body}
	build := func() (*http.Request, error) {
		var body io.Reader // streamed, never buffered
		if withBody {
			body = vmBody
		}
		req, err := http.NewRequestWithContext(r.Context(), r.Method, target.String(), body)
		if err != nil {
			return nil, err
		}
		if withBody {
			req.ContentLength = r.ContentLength
			// The upstream refuses an expired credential before the body is
			// sent: the request can then go again with a renewed one.
			req.Header.Set("Expect", "100-continue")
		}
		// Only these headers go out: never the Authorization of the VM.
		for _, h := range []string{"Accept", "Content-Type", "Content-Range", "Range"} {
			if v := r.Header.Values(h); len(v) > 0 {
				req.Header[h] = v
			}
		}
		return req, nil
	}
	follow := r.Method == http.MethodGet || r.Method == http.MethodHead
	res, err := up.do(r.Context(), scopes, build, follow, func() bool { return !withBody || vmBody.n == 0 })
	if err != nil {
		p.failUpstream(w, r, host, err)
		return
	}
	defer res.Body.Close()

	if res.StatusCode >= 300 {
		p.failStatus(w, r, host, res)
		return
	}

	// Only these headers reach the VM: no cookie, no challenge, no upstream URL.
	out := w.Header()
	for _, h := range []string{"Content-Type", "Content-Length", "Content-Range", "Accept-Ranges", "Docker-Content-Digest", "Docker-Distribution-Api-Version", "Etag", "Range", "Oci-Chunk-Min-Length", "Oci-Subject", "Oci-Filters-Applied"} {
		if v := res.Header.Get(h); v != "" {
			out.Set(h, v)
		}
	}
	if rt.write {
		out.Del("Content-Length") // the body is dropped
		out.Del("Content-Range")
		loc, err := p.location(host, target, res, rt, digest, mounted)
		if err != nil {
			p.fail(w, r, host, http.StatusBadGateway, "UNKNOWN", "the upstream registry gave an unusable Location")
			return
		}
		out.Set("Location", loc)
		w.WriteHeader(res.StatusCode)
		p.seen(r, host, res.StatusCode, out, nil)
		return
	}
	w.WriteHeader(res.StatusCode)
	var sent bytes.Buffer
	if r.Method != http.MethodHead {
		src := io.Reader(res.Body)
		if p.observe != nil {
			// ponytail: tests only, the whole body stays in memory.
			src = io.TeeReader(src, &sent)
		}
		io.Copy(w, src) //nolint:errcheck // the VM sees a short body
	}
	p.seen(r, host, res.StatusCode, out, sent.Bytes())
}

// fail answers with a registry-style error.
func (p *Proxy) fail(w http.ResponseWriter, r *http.Request, host string, status int, code, msg string) {
	p.log.Warn("error", "method", r.Method, "host", host, "path", r.URL.EscapedPath(), "status", status, "reason", msg)
	b, _ := json.Marshal(map[string]any{"errors": []map[string]string{{"code": code, "message": msg}}})
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if r.Method != http.MethodHead {
		w.Write(b) //nolint:errcheck
	}
	p.seen(r, host, status, w.Header(), b)
}

func (p *Proxy) seen(r *http.Request, host string, status int, h http.Header, body []byte) {
	if status < 300 {
		p.log.Info("ok", "method", r.Method, "host", host, "path", r.URL.EscapedPath(), "status", status)
	}
	if p.observe != nil {
		p.observe(Exchange{Method: r.Method, Host: host, Path: r.URL.EscapedPath(), Status: status, Header: h.Clone(), Body: body})
	}
}

func errorCode(s string) bool {
	if len(s) == 0 || len(s) > 40 {
		return false
	}
	for _, c := range s {
		if (c < 'A' || c > 'Z') && c != '_' {
			return false
		}
	}
	return true
}

// redactErr drops the query of the URLs that an error quotes (a signed URL).
func redactErr(err error) string {
	var ue *url.Error
	if errors.As(err, &ue) {
		if u, perr := url.Parse(ue.URL); perr == nil {
			u.RawQuery, u.User = "", nil
			return ue.Op + " " + u.String() + ": " + ue.Err.Error()
		}
	}
	return err.Error()
}

// countingBody is the request body of the VM, sent upstream. Close does
// nothing: the server closes the body, and a request refused before its body
// was read (Expect: 100-continue) can go again with the same body.
type countingBody struct {
	r io.Reader
	n int64 // bytes read
}

func (b *countingBody) Read(p []byte) (int, error) {
	n, err := b.r.Read(p)
	b.n += int64(n)
	return n, err
}

func (b *countingBody) Close() error { return nil }

// failUpstream answers the VM when the upstream did not give a response.
func (p *Proxy) failUpstream(w http.ResponseWriter, r *http.Request, host string, err error) {
	switch {
	case errors.Is(err, errPrivate):
		p.fail(w, r, host, http.StatusForbidden, "DENIED", errPrivate.Error())
	case unauthorized(err):
		p.fail(w, r, host, http.StatusForbidden, "DENIED", "the upstream registry refused the credential")
	default:
		p.log.Error("upstream error", "host", host, "err", redactErr(err))
		p.fail(w, r, host, http.StatusBadGateway, "UNKNOWN", "the upstream registry did not answer")
	}
}

// failStatus answers the VM when the upstream answered with an error status.
func (p *Proxy) failStatus(w http.ResponseWriter, r *http.Request, host string, res *http.Response) {
	status, code := res.StatusCode, "UNKNOWN"
	var body struct{ Errors []struct{ Code string } }
	if json.NewDecoder(io.LimitReader(res.Body, 64<<10)).Decode(&body) == nil && len(body.Errors) > 0 && errorCode(body.Errors[0].Code) {
		code = body.Errors[0].Code
	}
	switch {
	case status == http.StatusUnauthorized || status == http.StatusForbidden:
		status, code = http.StatusForbidden, "DENIED" // a 401 would make the VM look for a credential
	case status < 400:
		status = http.StatusBadGateway
	}
	p.fail(w, r, host, status, code, "the upstream registry refused the request (HTTP "+http.StatusText(res.StatusCode)+")")
}

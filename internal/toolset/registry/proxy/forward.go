package proxy

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Headers that cross the proxy. Every other header stays on its side: the
// Authorization of the VM never goes out, and no cookie, challenge or upstream
// URL comes back.
var (
	requestHeaders  = []string{"Accept", "Content-Type", "Content-Range", "Range"}
	responseHeaders = []string{"Content-Type", "Content-Length", "Content-Range", "Accept-Ranges", "Docker-Content-Digest", "Docker-Distribution-Api-Version", "Etag", "Range", "Oci-Chunk-Min-Length", "Oci-Subject", "Oci-Filters-Applied"}
)

// forward sends one allowed request of the VM to the upstream of host and
// copies the answer back.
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

	target, mount, err := p.upstreamTarget(up, host, rt, in)
	if err != nil {
		p.failTarget(w, r, host, err)

		return
	}

	res, err := sendUpstream(r, up, target, scopes(rt, mount))
	if err != nil {
		p.failUpstream(w, r, host, err)

		return
	}
	defer func() { _ = res.Body.Close() }() // the body is read or dropped: its close error says nothing

	if res.StatusCode >= 300 {
		p.failStatus(w, r, host, res)

		return
	}

	copyResponseHeaders(w.Header(), res.Header)

	if rt.write {
		p.answerWrite(w, r, host, target, res, rt, digest, mount.digest)

		return
	}

	p.answerRead(w, r, host, res)
}

// answerRead copies the upstream answer of a read request to the VM.
func (p *Proxy) answerRead(w http.ResponseWriter, r *http.Request, host string, res *http.Response) {
	w.WriteHeader(res.StatusCode)

	if r.Method != http.MethodHead {
		_, _ = io.Copy(w, res.Body) // a copy error leaves the VM with a short body; nothing else to do
	}

	p.seen(r, host, res.StatusCode)
}

// failTarget answers the VM when upstreamTarget fails.
func (p *Proxy) failTarget(w http.ResponseWriter, r *http.Request, host string, err error) {
	if errors.Is(err, errUnknownSession) {
		p.fail(w, r, host, http.StatusNotFound, "BLOB_UPLOAD_UNKNOWN", err.Error())

		return
	}

	p.fail(w, r, host, http.StatusBadGateway, "UNKNOWN", "invalid registry host")
}

// scopes is the token scopes of the upstream request: the repository of rt,
// and the source repository of a cross-repository mount.
func scopes(rt route, mount crossMount) []string {
	out := []string{"repository:" + rt.repo + ":" + actions(rt)}
	if mount.from != "" {
		out = append(out, "repository:"+mount.from+":pull")
	}

	return out
}

// copyResponseHeaders copies the responseHeaders of the upstream to the answer.
func copyResponseHeaders(dst, src http.Header) {
	for _, h := range responseHeaders {
		if v := src.Get(h); v != "" {
			dst.Set(h, v)
		}
	}
}

// actions is the permission that rt needs on its repository.
func actions(rt route) string {
	if rt.write {
		return "push,pull"
	}

	return "pull"
}

// errUnknownSession is the error of a request that names an upload session
// that its host and repository did not open. Its text goes to the client.
var errUnknownSession = errors.New("unknown upload session")

// upstreamTarget is the upstream URL of rt, with the query parameters of in
// that the upstream may see.
func (p *Proxy) upstreamTarget(up *upstream, host string, rt route, in url.Values) (*url.URL, crossMount, error) {
	var (
		target *url.URL
		q      url.Values
		mount  crossMount
	)

	if rt.kind == "blobs/uploads" && rt.ref != "" {
		var ok bool
		if target, ok = p.sessionURL(host, rt); !ok {
			return nil, crossMount{}, errUnknownSession
		}

		q = target.Query()
	} else {
		var err error
		if target, err = url.Parse(up.base + "/v2/" + rt.repo + "/" + rt.kind + "/" + rt.ref); err != nil {
			return nil, crossMount{}, fmt.Errorf("parse upstream url: %w", err)
		}

		if rt.kind == "tags/list" {
			target.Path = strings.TrimSuffix(target.Path, "/")
		}

		q, mount = upstreamQuery(rt, in)
	}

	if digest := in.Get("digest"); digest != "" {
		q.Set("digest", digest)
	}

	target.RawQuery = q.Encode()

	return target, mount, nil
}

// sessionURL is a copy of the upstream URL of the upload session that rt
// names. It is false when host and the repository of rt did not open that
// session.
func (p *Proxy) sessionURL(host string, rt route) (*url.URL, bool) {
	p.mu.Lock()
	defer p.mu.Unlock()

	s, ok := p.sessions[rt.ref]
	if !ok || s.host != host || s.repo != rt.repo {
		return nil, false
	}

	s.used = time.Now()
	p.sessions[rt.ref] = s
	sessionURL := *s.url

	return &sessionURL, true
}

// crossMount is a cross-repository blob mount: from names a repository of the
// same registry, never a host.
type crossMount struct {
	from, digest string
}

// upstreamQuery keeps the query parameters of in that the upstream may see for
// rt, except the digest.
func upstreamQuery(rt route, in url.Values) (url.Values, crossMount) {
	q := url.Values{}

	var mount crossMount

	switch rt.kind {
	case "blobs/uploads":
		if from, digest := in.Get("from"), in.Get("mount"); repoName.MatchString(from) && digestRe.MatchString(digest) {
			mount = crossMount{from: from, digest: digest}
			q.Set("mount", digest)
			q.Set("from", from)
		}
	case "tags/list":
		for _, k := range []string{"n", "last"} {
			if v := in.Get(k); v != "" {
				q.Set(k, v)
			}
		}
	case "referrers":
		if v := in.Get("artifactType"); v != "" {
			q.Set("artifactType", v)
		}
	}

	return q, mount
}

// sendUpstream sends r to target with a token for scopes. The body of r is
// streamed, never buffered.
func sendUpstream(r *http.Request, up *upstream, target *url.URL, scopes []string) (*http.Response, error) {
	withBody := r.Method != http.MethodGet && r.Method != http.MethodHead && r.ContentLength != 0
	vmBody := &countingBody{r: r.Body}
	build := func() (*http.Request, error) {
		var body io.Reader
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

		for _, h := range requestHeaders {
			if v := r.Header.Values(h); len(v) > 0 {
				req.Header[h] = v
			}
		}

		return req, nil
	}
	follow := r.Method == http.MethodGet || r.Method == http.MethodHead

	return up.do(r.Context(), scopes, build, follow, func() bool { return !withBody || vmBody.n == 0 })
}

// answerWrite answers a push request. The upstream body is dropped and the
// Location is ours (see location).
func (p *Proxy) answerWrite(w http.ResponseWriter, r *http.Request, host string, sent *url.URL, res *http.Response, rt route, digest, mounted string) {
	out := w.Header()
	out.Del("Content-Length")
	out.Del("Content-Range")

	loc, err := p.location(host, sent, res, rt, digest, mounted)
	if errors.Is(err, errTooManyUploads) {
		p.fail(w, r, host, http.StatusTooManyRequests, "TOOMANYREQUESTS", err.Error())

		return
	}

	if err != nil {
		p.fail(w, r, host, http.StatusBadGateway, "UNKNOWN", "the upstream registry gave an unusable Location")

		return
	}

	out.Set("Location", loc)
	w.WriteHeader(res.StatusCode)
	p.seen(r, host, res.StatusCode)
}

// fail answers with a registry-style error.
func (p *Proxy) fail(w http.ResponseWriter, r *http.Request, host string, status int, code, msg string) {
	p.log.Warn("error", "method", clean(r.Method), "host", clean(host), "path", clean(r.URL.EscapedPath()), "status", status, "reason", msg)
	b, _ := json.Marshal(map[string]any{"errors": []map[string]string{{"code": code, "message": msg}}})

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	if r.Method != http.MethodHead {
		w.Write(b) //nolint:errcheck
	}

	p.seen(r, host, status)
}

// seen logs a request that was served.
func (p *Proxy) seen(r *http.Request, host string, status int) {
	if status < 300 {
		p.log.Info("ok", "method", clean(r.Method), "host", clean(host), "path", clean(r.URL.EscapedPath()), "status", status)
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

// clean removes the line breaks of a value that the VM controls, so that it
// cannot forge a log line.
func clean(s string) string {
	return strings.ReplaceAll(strings.ReplaceAll(s, "\n", ""), "\r", "")
}

// redactErr drops the query of the URLs that an error quotes (a signed URL).
func redactErr(err error) string {
	if ue, ok := errors.AsType[*url.Error](err); ok {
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

// Read implements io.Reader and counts the bytes read.
func (b *countingBody) Read(p []byte) (int, error) {
	n, err := b.r.Read(p)
	b.n += int64(n)

	return n, err
}

// Close implements io.Closer and does nothing (see countingBody).
func (b *countingBody) Close() error { return nil }

// failUpstream answers the VM when the upstream did not give a response.
func (p *Proxy) failUpstream(w http.ResponseWriter, r *http.Request, host string, err error) {
	switch {
	case errors.Is(err, errPrivate):
		p.fail(w, r, host, http.StatusForbidden, "DENIED", errPrivate.Error())
	case unauthorized(err):
		p.fail(w, r, host, http.StatusForbidden, "DENIED", "the upstream registry refused the credential")
	default:
		p.log.Error("upstream error", "host", clean(host), "err", clean(redactErr(err)))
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

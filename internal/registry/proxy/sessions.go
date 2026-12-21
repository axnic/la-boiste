package proxy

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"net/url"
)

type session struct {
	host, repo string
	url        *url.URL // upload URL given by the upstream; the VM never sees it
}

// location builds the Location for the VM from our own parts: the upstream
// value stays on the host (it can hold a signed token in its query).
func (p *Proxy) location(host string, sent *url.URL, res *http.Response, rt route, digest, mounted string) (string, error) {
	prefix := "/v2/" + rt.repo + "/"
	switch {
	case rt.kind == "manifests":
		ref := rt.ref
		if d := res.Header.Get("Docker-Content-Digest"); digestRe.MatchString(d) {
			ref = d
		}
		return prefix + "manifests/" + ref, nil
	case res.StatusCode == http.StatusCreated: // blob stored or mounted
		if digest == "" {
			digest = mounted
		}
		return prefix + "blobs/" + digest, nil
	}
	next := sent
	if l := res.Header.Get("Location"); l != "" {
		lu, err := url.Parse(l)
		if err != nil {
			return "", err
		}
		next = sent.ResolveReference(lu)
	} else if rt.ref == "" {
		return "", http.ErrNoLocation
	}
	if next.Scheme != "https" && next.Scheme != sent.Scheme {
		return "", http.ErrNoLocation // never downgrade to clear text
	}
	id := rt.ref
	if id == "" {
		b := make([]byte, 16)
		rand.Read(b) //nolint:errcheck // never fails
		id = hex.EncodeToString(b)
	}
	p.mu.Lock()
	if _, ok := p.sessions[id]; !ok {
		evictOne(p.sessions, maxSessions) // ponytail: a full table drops a random upload, maybe a live one; add an expiry if pushes break
	}
	p.sessions[id] = session{host, rt.repo, next}
	p.mu.Unlock()
	return prefix + "blobs/uploads/" + id, nil
}

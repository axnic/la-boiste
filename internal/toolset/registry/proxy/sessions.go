package proxy

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"time"
)

// sessionIdle is how long an upload session may stay unused before a full
// table can drop it.
const sessionIdle = time.Hour

var errTooManyUploads = errors.New("too many uploads in progress")

type session struct {
	host, repo string
	url        *url.URL  // upload URL given by the upstream; the VM never sees it
	used       time.Time // last request of the upload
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

	next, err := nextUploadURL(sent, res, rt)
	if err != nil {
		return "", err
	}

	id := rt.ref
	if id == "" {
		b := make([]byte, 16)
		_, _ = rand.Read(b) // crypto/rand.Read never fails
		id = hex.EncodeToString(b)
	}

	if err := p.keepSession(id, session{host, rt.repo, next, time.Now()}); err != nil {
		return "", err
	}

	return prefix + "blobs/uploads/" + id, nil
}

// nextUploadURL is the upstream URL of the next request of an upload: the
// Location of res, or the URL that was sent when res has none.
func nextUploadURL(sent *url.URL, res *http.Response, rt route) (*url.URL, error) {
	next := sent

	if l := res.Header.Get("Location"); l != "" {
		lu, err := url.Parse(l)
		if err != nil {
			return nil, fmt.Errorf("parse upstream location: %w", err)
		}

		next = sent.ResolveReference(lu)
	} else if rt.ref == "" {
		return nil, http.ErrNoLocation
	}

	if next.Scheme != "https" && next.Scheme != sent.Scheme {
		return nil, http.ErrNoLocation // never downgrade to clear text
	}

	return next, nil
}

// keepSession stores the upload session id. A full table first drops its idle
// sessions; it returns errTooManyUploads when none is idle.
func (p *Proxy) keepSession(id string, s session) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	if _, ok := p.sessions[id]; !ok && len(p.sessions) >= maxSessions {
		// Only an idle upload makes room: a live one is never dropped.
		for k, old := range p.sessions {
			if time.Since(old.used) > sessionIdle {
				delete(p.sessions, k)
			}
		}

		if len(p.sessions) >= maxSessions {
			return errTooManyUploads
		}
	}

	p.sessions[id] = s

	return nil
}

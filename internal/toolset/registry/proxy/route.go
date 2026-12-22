package proxy

// The request filter: pure functions, no network.

import (
	"errors"
	"net/http"
	"regexp"
	"strings"
)

const repoPart = `[a-z0-9]+(?:(?:\.|_|__|-+)[a-z0-9]+)*`

var (
	// apiPath is matched against the ESCAPED path, and no part accepts "%",
	// ".." or an empty segment: what is checked is what is forwarded.
	apiPath  = regexp.MustCompile(`^/v2/(` + repoPart + `(?:/` + repoPart + `)*)/(manifests|blobs/uploads|blobs|tags/list|referrers)(?:/([A-Za-z0-9_][A-Za-z0-9_.:=-]*)?)?$`)
	repoName = regexp.MustCompile(`^` + repoPart + `(?:/` + repoPart + `)*$`)
	digestRe = regexp.MustCompile(`^sha256:[a-f0-9]{64}$|^sha512:[a-f0-9]{128}$`)
	tagRe    = regexp.MustCompile(`^[A-Za-z0-9_][A-Za-z0-9_.-]{0,127}$`)
)

// route is one registry API request.
type route struct {
	repo, kind, ref string
	write           bool // needs the push permission
}

// Errors of the filter. Their text goes to the client.
var (
	errPath     = errors.New("only the registry API (/v2/<repository>/manifests|blobs|tags|referrers) is served")
	errDelete   = errors.New("delete is never allowed")
	errMethod   = errors.New("unsupported request")
	errNoCreds  = errors.New("push refused: this registry is not configured (anonymous pull only)")
	errNotMatch = errors.New("push refused: the repository matches no push glob of this registry")
)

// parse reads the escaped path and the method. The base path /v2/ is not a
// route: the caller answers it.
func parse(method, escapedPath string) (route, error) {
	m := apiPath.FindStringSubmatch(escapedPath)
	if m == nil {
		return route{}, errPath
	}

	r := route{repo: m[1], kind: m[2], ref: m[3]}
	if method == http.MethodDelete {
		return r, errDelete
	}

	permitted, write := methodPermitted(method, r)
	if !permitted {
		return r, errMethod
	}

	r.write = write

	return r, nil
}

// methodPermitted says if method may act on r, and if the request is part of
// a push.
func methodPermitted(method string, r route) (permitted, write bool) {
	read := method == http.MethodGet || method == http.MethodHead

	switch r.kind {
	case "manifests":
		validRef := digestRe.MatchString(r.ref) || tagRe.MatchString(r.ref)

		return validRef && (read || method == http.MethodPut), method == http.MethodPut
	case "blobs", "referrers":
		return read && digestRe.MatchString(r.ref), false
	case "tags/list":
		return read && r.ref == "", false
	case "blobs/uploads":
		// GET with a session reads the status of an upload: part of a push.
		switch method {
		case http.MethodPost:
			return r.ref == "", true
		case http.MethodGet, http.MethodPatch, http.MethodPut:
			return r.ref != "", true
		}
	}

	return false, false
}

// allow says if r may go out. configured: the registry has a credential set;
// push: its globs.
func allow(r route, configured bool, push []string) error {
	switch {
	case !r.write:
		return nil
	case !configured:
		return errNoCreds
	case !matchAny(push, r.repo):
		return errNotMatch
	}

	return nil
}

// matchAny says if repo matches one glob. "*" matches any characters, "/"
// included; every other character matches itself.
func matchAny(globs []string, repo string) bool {
	if !repoName.MatchString(repo) {
		return false
	}

	for _, g := range globs {
		if match(g, repo) {
			return true
		}
	}

	return false
}

func match(glob, s string) bool {
	parts := strings.Split(glob, "*")
	if len(parts) == 1 {
		return glob == s
	}

	if !strings.HasPrefix(s, parts[0]) {
		return false
	}

	s = s[len(parts[0]):]

	last := parts[len(parts)-1]
	for _, p := range parts[1 : len(parts)-1] {
		i := strings.Index(s, p)
		if i < 0 {
			return false
		}

		s = s[i+len(p):]
	}

	return strings.HasSuffix(s, last)
}

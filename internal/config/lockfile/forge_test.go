package lockfile

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/cuecontext"
	"golang.org/x/crypto/ssh"
)

// serve sets *url to a test server that answers body, until the end of the test.
func serve(t *testing.T, url *string, body []byte) {
	t.Helper()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Write(body)
	}))
	t.Cleanup(srv.Close)

	old := *url
	*url = srv.URL

	t.Cleanup(func() { *url = old })
}

func testdata(t *testing.T, name string) []byte {
	t.Helper()

	b, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}

	return b
}

func fingerprints(keys []Key) []string {
	var f []string
	for _, k := range keys {
		f = append(f, k.Fingerprint)
	}

	slices.Sort(f)

	return f
}

// Each forge reads its keys from a recorded answer of its real source. The
// fingerprints come from "ssh-keygen -lf" on the same answer.
func TestForges(t *testing.T) {
	cases := []struct {
		domain string
		url    *string
		file   string
		want   []string
	}{
		{"github.com", &githubMeta, "github-meta.json", []string{
			"SHA256:+DiY3wvvV6TuJJhbpZisF/zLDA0zPMSvHdkr4UvCOqU",
			"SHA256:p2QAMXNIC1TJYWeIOttrVc98/R1BUFWu3/LiyKgUfQM",
			"SHA256:uNiVztksCsDhcc0u9e8BujQXVUpKZIDTMczCvj3tD2s",
		}},
		// The ML-DSA key of the page is skipped: the ssh package cannot read it.
		{"gitlab.com", &gitlabDocs, "gitlab-docs.html", []string{
			"SHA256:HbW3g8zUjNSksFbqTiUWPWg2Bq1x8xdGUrliXFzSnUw",
			"SHA256:ROQFvPThGrW4RuWLoL9tq9I9zJ42fK4XywyRtbOz/EQ",
			"SHA256:eUXGGm1YGsMAS7vkcx6JOJdOGHPem5gQp4taiCfCLB8",
		}},
		// The lines of ssh.bitbucket.org are skipped.
		{"bitbucket.org", &bitbucketSSH, "bitbucket-ssh.txt", []string{
			"SHA256:46OSHA1Rmj8E8ERTC6xkNcmGOw9oFxYr0WF6zWW8l1E",
			"SHA256:FC73VB6C4OQLSCrjEayhMp9UMxS97caD/Yyi2bhW/J0",
			"SHA256:ybgmFkzwOSotHTHLJgHO0QN8L0xErw6vd0VhFA9m3SM",
		}},
		{"git.sr.ht", &sourcehutDocs, "sourcehut-docs.html", []string{
			"SHA256:1nUUjsHH0qwfjI3dYFWlXTjPUP/Un1oo6wfu9YL8tCQ",
			"SHA256:WXXNZu0YyoE3KBl5qh4GsnF1vR0NeEPYJAiPME+P09g",
			"SHA256:rvz/I0S1T/9If9+/CU0HDTF8AV4MPu5Gkkxsb7vUTH4",
		}},
	}

	for _, c := range cases {
		t.Run(c.domain, func(t *testing.T) {
			serve(t, c.url, testdata(t, c.file))

			l := &Lock{KnownHosts: map[string][]Key{}}

			warning, err := l.Resolve(context.Background(), c.domain)
			if err != nil {
				t.Fatal(err)
			}

			if warning != "" {
				t.Errorf("warning = %q, want none: the source answered", warning)
			}

			if got := fingerprints(l.KnownHosts[c.domain]); !slices.Equal(got, c.want) {
				t.Errorf("fingerprints = %v, want %v", got, c.want)
			}
		})
	}
}

// A page with no key of the host is an error, not an empty list.
func TestForgeNoKey(t *testing.T) {
	serve(t, &gitlabDocs, []byte("<html>no key</html>"))

	if _, err := gitlabKeys(context.Background()); err == nil {
		t.Fatal("no error")
	}
}

// The recorded Codeberg page shows the fingerprints of its real keys.
func TestVerifiedCodebergPage(t *testing.T) {
	page := testdata(t, "codeberg-docs.html")
	ed := Key{Type: ssh.KeyAlgoED25519, Fingerprint: "SHA256:mIlxA9k46MmM6qdJOdMnAQpzGxF4WIVVL+fj+wZbw0g"}
	other := Key{Type: ssh.KeyAlgoED25519, Fingerprint: "SHA256:WXXNZu0YyoE3KBl5qh4GsnF1vR0NeEPYJAiPME+P09g"}

	got, err := verified([]Key{ed, other}, page)
	if err != nil || len(got) != 1 || got[0] != ed {
		t.Errorf("verified = %v, %v", got, err)
	}

	if _, err := verified([]Key{other}, page); err == nil {
		t.Error("a key that the page does not show is kept")
	}
}

// Codeberg: the scanned key is kept only when the page shows its fingerprint.
func TestCodeberg(t *testing.T) {
	sg := hostKey(t)
	fp := ssh.FingerprintSHA256(sg.PublicKey())

	old := codebergSSH
	codebergSSH = sshServer(t, sg)

	t.Cleanup(func() { codebergSSH = old })

	serve(t, &codebergDocs, fmt.Appendf(nil, "<code>%s codeberg.org (ED25519)</code>", fp))

	keys, err := codebergKeys(context.Background())
	if err != nil || len(keys) != 1 || keys[0].Fingerprint != fp {
		t.Fatalf("keys = %v, %v", keys, err)
	}

	serve(t, &codebergDocs, testdata(t, "codeberg-docs.html"))

	if _, err := codebergKeys(context.Background()); err == nil {
		t.Error("a key that the page does not show is kept")
	}
}

func TestForgeRegistry(t *testing.T) {
	for domain, f := range forges {
		if domain == "" || f.source == nil || *f.source == "" || f.keys == nil {
			t.Errorf("forge %q: empty domain, no source or no function", domain)
		}
	}

	want := []Key{{Type: ssh.KeyAlgoED25519, Key: "AAAA", Fingerprint: "SHA256:x"}}
	source := "https://forge.example.com/keys"
	forges["forge.example.com"] = forge{&source, func(context.Context) ([]Key, error) { return want, nil }}

	t.Cleanup(func() { delete(forges, "forge.example.com") })

	l := &Lock{KnownHosts: map[string][]Key{}}
	if _, err := l.Resolve(context.Background(), "forge.example.com"); err != nil {
		t.Fatal(err)
	}

	if got := l.KnownHosts["forge.example.com"]; !slices.Equal(got, want) {
		t.Errorf("keys = %v, want the keys of the registered function", got)
	}
}

// hostsRef is a read of the hosts package in a product of scm.
var hostsRef = regexp.MustCompile(`hosts\.scm\.\w+\.(https|ssh)`)

// TestForgeLibrary checks that the knownHosts of the products of the boiste
// library and the forges map name the same domains: "auto" on a domain
// without a source falls back to a scan of its SSH server.
func TestForgeLibrary(t *testing.T) {
	ctx := cuecontext.New()
	pkg := ctx.CompileString("")

	files, err := filepath.Glob(filepath.Join("..", "boiste", "mise", "scm", "*.cue"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no file in ../boiste/mise/scm: %v", err)
	}

	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}

		// The file stands alone here: its import of the hosts package and the
		// sets that it reads are not needed for knownHosts.
		b = hostsRef.ReplaceAll(b, []byte("{}"))
		b = bytes.Replace(b, []byte(`import "la-boiste.dev/boiste/mise/hosts"`), nil, 1)

		pkg = pkg.Unify(ctx.CompileBytes(b, cue.Filename(f)))
	}

	products, err := pkg.Fields()
	if err != nil {
		t.Fatal(err)
	}

	helpers := map[string]string{} // domain -> product

	for products.Next() {
		hosts, err := products.Value().LookupPath(cue.ParsePath("knownHosts")).Fields()
		if err != nil {
			continue // no knownHosts in this product
		}

		for hosts.Next() {
			helpers[hosts.Selector().Unquoted()] = products.Selector().String()
		}
	}

	for domain := range forges {
		if _, ok := helpers[domain]; !ok {
			t.Errorf("forge %q: no boiste.<product>.knownHosts with this domain", domain)
		}
	}

	for domain, product := range helpers {
		if _, ok := forges[domain]; !ok {
			t.Errorf("boiste.%s.knownHosts: %q is not in the forges map", product, domain)
		}
	}
}

// When the source of a forge fails or has changed its format, Resolve scans
// the SSH server and says so. A key that the source contradicts is an error.
// The forge is gitlab.com, moved to 127.0.0.1 and to a test SSH server.
func TestResolveFallback(t *testing.T) {
	sg := hostKey(t)
	fp := ssh.FingerprintSHA256(sg.PublicKey())

	_, port, _ := net.SplitHostPort(sshServer(t, sg))

	old := sshPort
	sshPort = port

	t.Cleanup(func() { sshPort = old })

	forges["127.0.0.1"] = forges["gitlab.com"]

	t.Cleanup(func() { delete(forges, "127.0.0.1") })

	tests := []struct {
		name    string
		status  int
		body    string
		warning string // a part of the warning, or "" for none
	}{
		{name: "source fails", status: http.StatusInternalServerError, warning: "500 Internal Server Error"},
		{name: "page has changed", status: http.StatusOK, body: "<html>no key</html>", warning: "no key of gitlab.com in the answer"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(tt.status)
				w.Write([]byte(tt.body))
			}))
			t.Cleanup(srv.Close)

			oldURL := gitlabDocs
			gitlabDocs = srv.URL

			t.Cleanup(func() { gitlabDocs = oldURL })

			l := &Lock{KnownHosts: map[string][]Key{}}

			warning, err := l.Resolve(context.Background(), "127.0.0.1")
			if err != nil {
				t.Fatal(err)
			}

			for _, want := range []string{"could not read the keys of 127.0.0.1 from " + srv.URL, tt.warning, "trust on first use"} {
				if !strings.Contains(warning, want) {
					t.Errorf("warning = %q, want it to hold %q", warning, want)
				}
			}

			if got := l.KnownHosts["127.0.0.1"]; len(got) != 1 || got[0].Fingerprint != fp {
				t.Errorf("keys = %v, want the scanned key %s", got, fp)
			}
		})
	}

	// The page shows fingerprints, and the key of the server has none of them.
	forges["127.0.0.1"] = forges["codeberg.org"]
	oldSSH := codebergSSH
	codebergSSH = net.JoinHostPort("127.0.0.1", port)

	t.Cleanup(func() { codebergSSH = oldSSH })

	serve(t, &codebergDocs, testdata(t, "codeberg-docs.html"))

	l := &Lock{KnownHosts: map[string][]Key{}}
	if _, err := l.Resolve(context.Background(), "127.0.0.1"); !errors.Is(err, errMismatch) {
		t.Errorf("err = %v, want errMismatch and no scan", err)
	}
}

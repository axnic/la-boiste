package lockfile

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"testing"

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
			if err := l.Resolve(context.Background(), c.domain); err != nil {
				t.Fatal(err)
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
	for domain, fetch := range forges {
		if domain == "" || fetch == nil {
			t.Errorf("forge %q: empty domain or no function", domain)
		}
	}

	want := []Key{{Type: ssh.KeyAlgoED25519, Key: "AAAA", Fingerprint: "SHA256:x"}}
	forges["forge.example.com"] = func(context.Context) ([]Key, error) { return want, nil }

	t.Cleanup(func() { delete(forges, "forge.example.com") })

	l := &Lock{KnownHosts: map[string][]Key{}}
	if err := l.Resolve(context.Background(), "forge.example.com"); err != nil {
		t.Fatal(err)
	}

	if got := l.KnownHosts["forge.example.com"]; !slices.Equal(got, want) {
		t.Errorf("keys = %v, want the keys of the registered function", got)
	}
}

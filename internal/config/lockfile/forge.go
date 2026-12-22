package lockfile

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"

	"golang.org/x/crypto/ssh"
)

// fetchKeys reads the host keys of one forge from a source that the forge
// gives over HTTPS. Thus the keys are not trust on first use.
type fetchKeys func(ctx context.Context) ([]Key, error)

// forge is the source of the keys of one forge: its URL, for the messages,
// and the function that reads it. source points to the variable of the URL,
// which the tests change.
type forge struct {
	source *string
	keys   fetchKeys
}

// forges maps a domain to the source of its keys. Resolve scans the SSH
// server of a domain that is not in this map. Each forge has its file:
// forge_<name>.go.
var forges = map[string]forge{
	"github.com":    {&githubMeta, githubKeys},
	"gitlab.com":    {&gitlabDocs, gitlabKeys},
	"bitbucket.org": {&bitbucketSSH, bitbucketKeys},
	"git.sr.ht":     {&sourcehutDocs, sourcehutKeys},
	"codeberg.org":  {&codebergDocs, codebergKeys},
}

// maxBody is the largest answer that get reads.
const maxBody = 4 << 20

// get reads the body of an HTTPS answer. An answer that is not 200 is an error.
func get(ctx context.Context, url string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}

	defer func() { _ = resp.Body.Close() }() // a read body has nothing left to lose

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s: %s", url, resp.Status)
	}

	return io.ReadAll(io.LimitReader(resp.Body, maxBody))
}

// parse reads one "type key" line, as in authorized_keys.
func parse(line string) (Key, error) {
	pub, _, _, _, err := ssh.ParseAuthorizedKey([]byte(line))
	if err != nil {
		return Key{}, err
	}

	f := strings.Fields(line)

	return Key{Type: pub.Type(), Key: f[1], Fingerprint: ssh.FingerprintSHA256(pub)}, nil
}

// knownHostsKeys reads the known_hosts lines "<host> <type> <key>" of a text,
// also inside an HTML page. It keeps only the key types that it can parse.
func knownHostsKeys(body []byte, host string) ([]Key, error) {
	re := regexp.MustCompile(`(?m)(?:^|>)` + regexp.QuoteMeta(host) +
		` ((?:ssh-ed25519|ecdsa-sha2-nistp256|ssh-rsa) AAAA[A-Za-z0-9+/]+=*)`)

	var keys []Key

	for _, m := range re.FindAllSubmatch(body, -1) {
		k, err := parse(string(m[1]))
		if err != nil {
			return nil, err
		}

		keys = append(keys, k)
	}

	if len(keys) == 0 {
		return nil, fmt.Errorf("no key of %s in the answer", host)
	}

	return keys, nil
}

// errMismatch tells that the page shows fingerprints, and that no key of the
// SSH server has one of them. Resolve does not replace these keys with a scan:
// the server can be an impostor.
var errMismatch = errors.New("no key of the SSH server has a fingerprint that the forge gives")

// verified keeps the scanned keys whose fingerprint the page shows. It is for
// a forge that gives only the fingerprints over HTTPS. A page with no
// fingerprint at all has changed its format: that is not errMismatch.
func verified(scanned []Key, page []byte) ([]Key, error) {
	var keys []Key

	for _, k := range scanned {
		if strings.Contains(string(page), k.Fingerprint) {
			keys = append(keys, k)
		}
	}

	if len(keys) == 0 && !strings.Contains(string(page), "SHA256:") {
		return nil, errors.New("no fingerprint in the page")
	}

	if len(keys) == 0 {
		return nil, errMismatch
	}

	return keys, nil
}

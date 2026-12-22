// Package lockfile reads and writes Boistefile.lock: the host keys that the "auto"
// values of knownHosts resolved to. The file is JSON, next to Boistefile.cue.
package lockfile

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
	"time"

	"golang.org/x/crypto/ssh"
)

// Key is one host key and its fingerprint.
type Key struct {
	Type        string `json:"type"`
	Key         string `json:"key"` // base64, as in known_hosts
	Fingerprint string `json:"fingerprint"`
}

// Lock maps a domain to its host keys.
type Lock struct {
	KnownHosts map[string][]Key `json:"knownHosts"`
}

// Path is the lock file of a configuration file: Boistefile.lock in its folder.
func Path(configFile string) string {
	return filepath.Join(filepath.Dir(configFile), "Boistefile.lock")
}

// Load reads the lock file. A missing file is an empty lock.
func Load(path string) (*Lock, error) {
	l := &Lock{KnownHosts: map[string][]Key{}}

	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return l, nil
	}

	if err != nil {
		return nil, err
	}

	if err := json.Unmarshal(b, l); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}

	if l.KnownHosts == nil {
		l.KnownHosts = map[string][]Key{}
	}

	return l, nil
}

// Save writes the lock file (domains sorted, by encoding/json).
func (l *Lock) Save(path string) error {
	b, err := json.MarshalIndent(l, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(path, append(b, '\n'), 0o644)
}

// Key returns the key that the image records for a domain, as "type key":
// the ed25519 key, or else the first one.
func (l *Lock) Key(domain string) (string, bool) {
	ks := l.KnownHosts[domain]
	if len(ks) == 0 {
		return "", false
	}

	k := ks[0]
	for _, c := range ks {
		if c.Type == ssh.KeyAlgoED25519 {
			k = c
		}
	}

	return k.Type + " " + k.Key, true
}

// Resolve reads the host keys of a domain and records them. A forge of the
// forges map: its function reads the keys from a source that the forge gives
// over HTTPS. Another domain: the keys that its SSH server presents (trust on
// first use). The user checks the fingerprints.
func (l *Lock) Resolve(ctx context.Context, domain string) error {
	fetch, ok := forges[domain]
	if !ok {
		fetch = func(ctx context.Context) ([]Key, error) { return scan(ctx, domain+":22") }
	}

	keys, err := fetch(ctx)
	if err != nil {
		return fmt.Errorf("host keys of %s: %w", domain, err)
	}

	l.KnownHosts[domain] = keys

	return nil
}

// scan reads the host keys of an SSH server: one handshake per key algorithm,
// stopped as soon as the server shows its key. Nothing is authenticated.
func scan(ctx context.Context, addr string) ([]Key, error) {
	var (
		keys []Key
		last error
	)

	for _, alg := range []string{ssh.KeyAlgoED25519, ssh.KeyAlgoECDSA256, ssh.KeyAlgoRSASHA512} {
		var got ssh.PublicKey

		conn, err := (&net.Dialer{Timeout: 10 * time.Second}).DialContext(ctx, "tcp", addr)
		if err != nil {
			return nil, err
		}

		conn.SetDeadline(time.Now().Add(15 * time.Second)) //nolint:errcheck // best effort
		_, _, _, err = ssh.NewClientConn(conn, addr, &ssh.ClientConfig{
			User:              "la-boiste",
			HostKeyAlgorithms: []string{alg},
			HostKeyCallback: func(_ string, _ net.Addr, k ssh.PublicKey) error {
				got = k

				return errors.New("key read")
			},
		})
		_ = conn.Close() // the key is read, or the handshake failed: the connection is done

		if got == nil {
			last = err

			continue
		}

		keys = append(keys, Key{Type: got.Type(), Key: strings.Fields(string(ssh.MarshalAuthorizedKey(got)))[1], Fingerprint: ssh.FingerprintSHA256(got)})
	}

	if len(keys) == 0 {
		return nil, last
	}

	return keys, nil
}

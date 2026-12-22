package lockfile

import "context"

// Codeberg gives only the fingerprints of its host keys, on a documentation
// page. The CLI scans the SSH server, and keeps the keys that the page shows.
var (
	codebergDocs = "https://docs.codeberg.org/security/ssh-fingerprint/"
	codebergSSH  = "codeberg.org:22"
)

func codebergKeys(ctx context.Context) ([]Key, error) {
	page, err := get(ctx, codebergDocs)
	if err != nil {
		return nil, err
	}

	scanned, err := scan(ctx, codebergSSH)
	if err != nil {
		return nil, err
	}

	return verified(scanned, page)
}

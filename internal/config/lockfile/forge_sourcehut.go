package lockfile

import "context"

// sourcehutDocs is the SourceHut documentation page that gives the
// known_hosts lines of git.sr.ht. SourceHut has no API for them.
var sourcehutDocs = "https://man.sr.ht/git.sr.ht/"

func sourcehutKeys(ctx context.Context) ([]Key, error) {
	body, err := get(ctx, sourcehutDocs)
	if err != nil {
		return nil, err
	}

	return knownHostsKeys(body, "git.sr.ht")
}

package lockfile

import (
	"context"
	"encoding/json"
	"errors"
)

// githubMeta is the GitHub API endpoint that gives the host keys.
// Source: https://docs.github.com/en/rest/meta/meta
var githubMeta = "https://api.github.com/meta"

func githubKeys(ctx context.Context) ([]Key, error) {
	body, err := get(ctx, githubMeta)
	if err != nil {
		return nil, err
	}

	var meta struct {
		SSHKeys []string `json:"ssh_keys"`
	}
	if err := json.Unmarshal(body, &meta); err != nil {
		return nil, err
	}

	var keys []Key

	for _, line := range meta.SSHKeys {
		k, err := parse(line)
		if err != nil {
			return nil, err
		}

		keys = append(keys, k)
	}

	if len(keys) == 0 {
		return nil, errors.New("no ssh_keys in the answer")
	}

	return keys, nil
}

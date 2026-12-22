package lockfile

import "context"

// bitbucketSSH is the Bitbucket Cloud endpoint that gives the known_hosts
// lines of bitbucket.org, as plain text.
// Source: https://support.atlassian.com/bitbucket-cloud/docs/configure-ssh-and-two-step-verification/
var bitbucketSSH = "https://bitbucket.org/site/ssh"

func bitbucketKeys(ctx context.Context) ([]Key, error) {
	body, err := get(ctx, bitbucketSSH)
	if err != nil {
		return nil, err
	}

	return knownHostsKeys(body, "bitbucket.org")
}

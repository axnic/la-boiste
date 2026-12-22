package lockfile

import "context"

// gitlabDocs is the GitLab.com documentation page that gives the known_hosts
// lines of gitlab.com. GitLab has no API for them.
var gitlabDocs = "https://docs.gitlab.com/user/gitlab_com/"

func gitlabKeys(ctx context.Context) ([]Key, error) {
	body, err := get(ctx, gitlabDocs)
	if err != nil {
		return nil, err
	}

	return knownHostsKeys(body, "gitlab.com")
}

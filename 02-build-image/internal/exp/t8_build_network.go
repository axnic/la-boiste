package exp

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"

	"la-boiste/experimentations/buildimage/internal/builder"
	experiment "la-boiste/experimentations/sdk"
)

// BuildNetwork is experimentation T8: a build network policy.
type BuildNetwork struct{ base }

var _ = experiment.Register(&BuildNetwork{base{Info: experiment.Info{
	ID: "T8", Name: "build-network", Domain: "network",
	Description: "With an allow-list, a RUN reaches the Alpine CDN but not example.com.",
}}})

var _ experiment.Setuper = (*BuildNetwork)(nil)
var _ experiment.Teardowner = (*BuildNetwork)(nil)

// allowHosts is the policy of T8: the image registries and the Alpine CDN.
var allowHosts = []string{
	"registry-1.docker.io", "auth.docker.io", "production.cloudflare.docker.com",
	"production.cloudfront.docker.com", "dl-cdn.alpinelinux.org", "cdn.alpinelinux.org",
}

const (
	allowedDockerfile = "FROM alpine:3.21\nRUN apk add --no-cache curl\n"
	blockedDockerfile = "FROM alpine:3.21\nRUN wget -q -T 10 -O /dev/null https://example.com\n"
)

func (x *BuildNetwork) Teardown(e *experiment.E) {
	cleanArtifacts()
	x.base.Teardown(e)
}

// Run builds an allowed RUN, then a RUN that must be blocked.
func (x *BuildNetwork) Run(e *experiment.E) {
	b := builder.Current()
	if !b.Caps().NetworkPolicy {
		if b.Caps().Run {
			e.Partial("policy", "the approach has no per-build network policy: a RUN step has the network of its engine")
		} else {
			e.Skip("policy", "the approach cannot execute RUN steps: no build network at all")
		}
		return
	}
	// The blocked step means nothing if the allowed step failed: stop there.
	if e.Step("allowed-host-reachable", func() error {
		dir, err := x.contextWith(allowedDockerfile)
		if err != nil {
			return err
		}
		res, err := x.build(e, builder.Request{ContextDir: dir, Tag: "lb-b-t8-ok:latest", NoCache: true, AllowHosts: allowHosts})
		if err != nil {
			return err
		}
		return expectFile(res.Tar, "usr/bin/curl", nil) // apk reached dl-cdn.alpinelinux.org
	}) != nil {
		return
	}
	e.Step("other-host-blocked", func() error {
		dir, err := x.contextWith(blockedDockerfile)
		if err != nil {
			return err
		}
		res, err := x.build(e, builder.Request{ContextDir: dir, Tag: "lb-b-t8-ko:latest", NoCache: true, AllowHosts: allowHosts})
		if err == nil {
			return errAllowedByPolicy(res.Tar)
		}
		if !blockSignature.MatchString(err.Error()) {
			return fmt.Errorf("the build failed, but not with a network block signature: %w", err)
		}
		e.Log("build blocked as expected: %v", err)
		return nil
	})
}

// blockSignature matches what a blocked connection looks like in a build
// error: reset or refused connection, TLS failure, DNS failure, 403 from a
// proxy, timeout.
var blockSignature = regexp.MustCompile(`(?i)connection (reset|refused)|\btls\b|certificate|could not resolve|bad address|name resolution|\b403\b|forbidden|timed? ?out|timeout|network is unreachable`)

type errAllowedByPolicy string

func (e errAllowedByPolicy) Error() string {
	return "the RUN step reached example.com although the policy allows only the registries and the Alpine CDN (image " + string(e) + ")"
}

// contextWith creates a build context whose Dockerfile is the given text.
func (x *BuildNetwork) contextWith(dockerfile string) (string, error) {
	dir, err := x.mkdir()
	if err != nil {
		return "", err
	}
	return dir, os.WriteFile(filepath.Join(dir, "Dockerfile"), []byte(dockerfile), 0o644)
}

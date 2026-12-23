package mise

// The data of the managed image: the pinned mise release, the harnesses and
// the container engines. A new harness or a new release is a change here.

// The Host injects the architecture of the guest (the one of the Host): the
// CLI gives the tag "arch" when it loads the library.
#host: arch: "arm64" | "amd64" @tag(arch,var=arch)

// Base image (multi-architecture). Wolfi has no mise apk.
#base: "cgr.dev/chainguard/wolfi-base:latest"

// The pinned mise release (glibc) by guest architecture: URL and SHA-256.
#release: {
	arm64: {
		url:    "https://github.com/jdx/mise/releases/download/v2026.12.6/mise-v2026.12.6-linux-arm64"
		sha256: "1ce80ad2b79f13e322c33ae25ecb221b1951fc25c85d5c52a19d05d5d6772395"
	}
	amd64: {
		url:    "https://github.com/jdx/mise/releases/download/v2026.12.6/mise-v2026.12.6-linux-x64"
		sha256: "78c52668fc94bc7e4b82a902f9a192f80296edd7a04990c4ff4da47d174ccdef"
	}
}

#home:    "/home/agent"
#miseDir: #home + "/.config/mise"

// The harnesses. Each goes where its own install method puts it: "npm" are the
// packages of the npm global prefix (/usr/local on Wolfi, root owned), "cmds"
// are other shell commands, run after npm.
#catalog: [string]: {npm: *[] | [...string], cmds: *[] | [...string]}
#catalog: {
	auggie: npm:   ["@augmentcode/auggie"]
	claude: npm:   ["@anthropic-ai/claude-code"]
	codex: npm:    ["@openai/codex"]
	copilot: npm:  ["@github/copilot"]
	gemini: npm:   ["@google/gemini-cli"]
	opencode: npm: ["opencode-ai"]
	qwen: npm:     ["@qwen-code/qwen-code"]

	// The release binary of goose from GitHub (glibc), in ~/.local/bin of the
	// agent: uname -m gives aarch64 or x86_64, the words of the release names.
	goose: cmds: [
		"mkdir -p \(#home)/.local/bin && curl -fsSL https://github.com/block/goose/releases/latest/download/goose-$(uname -m)-unknown-linux-gnu.tar.bz2 | tar -xj -C \(#home)/.local/bin && chown -R agent:agent \(#home)/.local",
	]
}

// A system-wide mise activation for the login shell, so that a shell rc file
// from the dotfiles does not remove it.
#activation: {
	bash: #"mkdir -p /etc/profile.d /etc/bash && echo 'eval "$(mise activate bash)"' | tee /etc/profile.d/mise.sh | tee /etc/bash.bashrc >> /etc/bash/bashrc"#
	fish: "mkdir -p /etc/fish/conf.d && echo 'mise activate fish | source' > /etc/fish/conf.d/mise.fish"
	zsh:  #"mkdir -p /etc/zsh && echo 'eval "$(mise activate zsh)"' | tee -a /etc/zsh/zshrc >> /etc/zshrc"#
}

// The container engines. The image holds no proxy URL, no token and no CA: the
// runtime writes them in each instance.
#engine: {
	docker: pkgs: "docker-29 mount"
	podman: {
		pkgs:         "podman buildah fuse-overlayfs aardvark-dns mount"
		rootlessPkgs: "slirp4netns just-newuidmap-newgidmap"

		// Unqualified names resolve on Docker Hub only.
		registries: #"unqualified-search-registries = ["docker.io"]"#

		// The wrappers add --http-proxy=false to the build commands of the tool,
		// then run the real binary. podman 6 and buildah 1.43 do not apply
		// [containers] http_proxy = false of containers.conf to builds.
		// Only the first argument is read; a global flag before the subcommand
		// (podman --log-level x build) skips the wrapper, and an explicit
		// --http-proxy=true after it wins. The wrapper protects the build steps,
		// not against the agent, which can read the token anyway.
		wrappers: {
			for t in ["podman", "buildah"] {
				(t): #"""
					#!/bin/sh
					# la-boiste: keep the proxy token out of RUN steps. podman 6 and buildah 1.43
					# do not apply [containers] http_proxy = false of containers.conf to builds.
					real=/usr/bin/\#(t)
					case "$1" in
					build|bud|build-using-dockerfile)
						sub=$1; shift; exec "$real" "$sub" --http-proxy=false "$@" ;;
					image)
						if [ "$2" = build ]; then shift 2; exec "$real" image build --http-proxy=false "$@"; fi ;;
					esac
					exec "$real" "$@"
					"""#
			}
		}
	}
}

// The hosts of the build, for "build.allowOutbound". The builder adds the
// Alpine mirrors itself: they are not in a list.
_buildHosts: {
	// Every managed image: the Wolfi base image and packages, and the mise
	// release from GitHub.
	base: {
		"cgr.dev:443":     true
		"apk.cgr.dev:443": true
		// cgr.dev and apk.cgr.dev redirect the layers and the apk files to the
		// R2 bucket of Chainguard. Not "*.r2.cloudflarestorage.com": any R2
		// account matches it, so a build step could send data to an R2 bucket
		// of an attacker.
		"9236a389bd48b984df91adc1bc924620.r2.cloudflarestorage.com:443": true
		"github.com:443":                                                true
		"release-assets.githubusercontent.com:443":                      true
	}

	// The tools that mise installs ("tools", or a mise configuration in the
	// dotfiles): the version lists, Node, and the trust root of the GitHub
	// attestations. A tool from another source needs its own hosts.
	tools: {
		"mise-versions.jdx.dev:443":     true
		"nodejs.org:443":                true
		"tuf-repo-cdn.sigstore.dev:443": true
	}

	// The harnesses from npm. The native binaries of Claude Code and OpenCode
	// are npm packages too.
	npm: {"registry.npmjs.org:443": true}
}

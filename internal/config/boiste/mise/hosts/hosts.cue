// Package hosts is the one place of the outbound hosts of the products:
// agentic (the service of a harness), lang (the registries at run time and the
// hosts of the build of the tools) and scm (the forges). A product reads its
// hosts from here; "#use" opens them as "*true | bool | null", so that
// "host:443": null in "allowOutbound" removes one (false denies it). The build hosts that every
// managed image needs are in the "mise" package ("#buildHosts").
//
// The hosts and the paths come from the documentation of each product (the
// links are in the file of the product).
package hosts

// The harnesses. The set of a harness that has no known host is empty.
agentic: {
	auggie: {}
	claude: {"api.anthropic.com:443": true, "claude.ai:443": true, "platform.claude.com:443": true}
	// The API, the sign-in with ChatGPT, and the model stream of a ChatGPT plan
	// (wss://chatgpt.com).
	codex: {"api.openai.com:443": true, "auth.openai.com:443": true, "chatgpt.com:443": true}
	// The Copilot API and the GitHub sign-in.
	copilot: {"*.githubcopilot.com:443": true, "github.com:443": true, "api.github.com:443": true}
	// The Gemini API (API key), Gemini Code Assist (sign-in with Google) and the
	// Google token endpoint.
	gemini: {"generativelanguage.googleapis.com:443": true, "cloudcode-pa.googleapis.com:443": true, "oauth2.googleapis.com:443": true}
	// goose uses the provider that you select: add the hosts of that provider.
	goose: {}
	// The OpenCode Console endpoints.
	opencode: {"opencode.ai:443": true}
	// The Qwen sign-in and the DashScope API. The API host of the Qwen OAuth plan
	// is not in the documentation: it is not listed.
	qwen: {"chat.qwen.ai:443": true, "dashscope.aliyuncs.com:443": true}
}

// The languages, tested with a closed network on a MicroVM (msb 0.8.5). "run":
// the hosts of the package manager at run time. "build": the hosts of the build
// of an image that installs the tool with mise.
lang: {
	node: {
		run:   {"registry.npmjs.org:443": true}
		build: {"nodejs.org:443": true}
	}
	pnpm: {run: node.run}
	// The default registry of Yarn is registry.yarnpkg.com.
	yarn: {
		run:   node.run & {"registry.yarnpkg.com:443": true}
		build: node.build & {"repo.yarnpkg.com:443": true}
	}
	bun: {
		run:   node.run
		build: {"mise-versions.jdx.dev:443": true}
	}

	// The builds of Python come from GitHub, which the base hosts of the "mise"
	// package hold.
	python: {
		run:   {"pypi.org:443": true, "files.pythonhosted.org:443": true}
		build: {"mise-versions.jdx.dev:443": true, "tuf-repo-cdn.sigstore.dev:443": true}
	}
	uv: python
	poetry: {
		run:   python.run
		build: python.build & {"install.python-poetry.org:443": true}
	}

	go: {
		run:   {"proxy.golang.org:443": true, "sum.golang.org:443": true}
		build: {"dl.google.com:443": true}
	}
	rust: {
		run:   {"index.crates.io:443": true, "static.crates.io:443": true}
		build: {"static.rust-lang.org:443": true, "sh.rustup.rs:443": true, "mise-versions.jdx.dev:443": true}
	}

	java: build: {"mise-versions.jdx.dev:443": true, "mise-java.jdx.dev:443": true}
	// Maven is downloaded from archive.apache.org.
	maven: {
		run:   {"repo.maven.apache.org:443": true}
		build: java.build & {"archive.apache.org:443": true}
	}
	// Maven Central, the plugin portal and its artifacts.
	// services.gradle.org (the wrapper distributions) was not tested.
	gradle: {
		run:   {"repo.maven.apache.org:443": true, "plugins.gradle.org:443": true, "plugins-artifacts.gradle.org:443": true, "services.gradle.org:443": true}
		build: java.build
	}
}

// The forges. "https": git over HTTPS and the API, opened by "#use". "ssh": git
// over SSH, opened by "#ssh: true" (a rule on port 22 turns the strict mode of
// the network filter off for the whole machine).
scm: {
	github: {
		https: {"github.com:443": true, "api.github.com:443": true}
		ssh: {"github.com:22": true}
	}
	gitlab: {
		https: {"gitlab.com:443": true}
		ssh: {"gitlab.com:22": true}
	}
	bitbucket: {
		https: {"bitbucket.org:443": true, "api.bitbucket.org:443": true}
		ssh: {"bitbucket.org:22": true}
	}
	codeberg: {
		https: {"codeberg.org:443": true}
		ssh: {"codeberg.org:22": true}
	}
	azuredevops: {
		https: {"dev.azure.com:443": true}
		ssh: {"ssh.dev.azure.com:22": true}
	}
	sourcehut: {
		https: {"git.sr.ht:443": true}
		ssh: {"git.sr.ht:22": true}
	}
}

// One registry per auth type. No CLI runs: the file is only parsed.
// The key is a free name; the client host comes from url.
registry: {
	hub: {url: "https://index.docker.io", auth: {username: "ci", password: from: env: "LB_T1_UNSET_TOKEN"}}
	ghcr: {url: "https://ghcr.io", auth: ghcr: {}, push: ["*"]}
	gcp: {url: "https://europe-docker.pkg.dev", auth: gcr: {}}
	vault: {url: "https://vault.example.com:5000", auth: {username: "u", password: from: fnox: {config: "fnox.toml", profile: "base,ci", key: "TOKEN"}}, push: ["toto/*", "toto/sticky"]}
	lit: {url: "https://lit.example.com", auth: {username: "u", password: "lbliteral-s3cret"}}
}

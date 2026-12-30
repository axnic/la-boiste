// fnox, gh and gcloud are fakes of the experiment. The test points the urls to
// fake Bearer registries in Go: nothing goes to ghcr.io or to Google.
registry: {
	cli: {
		url: "https://cli.example.com"
		auth: {username: "ci", password: from: fnox: {config: "fnox.toml", profile: "base,ci", key: "REGISTRY_TOKEN"}}
		push: ["team/*"]
	}
	ghcr: {url: "https://ghcr.io", auth: ghcr: {}, push: ["team/*"]}
	gcp: {url: "https://europe-docker.pkg.dev", auth: gcr: {}}
}

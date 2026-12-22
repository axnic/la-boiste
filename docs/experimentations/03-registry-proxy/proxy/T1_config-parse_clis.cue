// The three command sources. fnox, gh and gcloud are fakes of the experiment.
registry: {
	cli: {url: "https://cli.example.com", auth: {username: "ci", password: from: fnox: {config: "fnox.toml", profile: "base,ci", key: "REGISTRY_TOKEN"}}}
	ghcr: {url: "https://ghcr.io", auth: ghcr: {}}
	gcp: {url: "https://europe-docker.pkg.dev", auth: gcr: {}}
}

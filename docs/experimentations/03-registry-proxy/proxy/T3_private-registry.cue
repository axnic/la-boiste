// A private registry: one credential set. The url is the real name that the VM
// uses; the test points the proxy to a local registry in Go (never here).
registry: private: {
	url: "https://registry.example.com"
	auth: {username: "ci", password: from: env: "LB_T3_PASSWORD"}
}

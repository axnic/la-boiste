// Three configured registries with one credential set each. The urls are the
// names that the VM uses; the test points them to fake registries in Go.
_cred: {username: "ci", password: from: env: "LB_T4_PASSWORD"}
registry: {
	push: {url: "https://push.example.com", auth: _cred, push: ["team/*", "x/sticky"]}
	all: {url: "https://all.example.com", auth: _cred, push: ["*"]}
	ro: {url: "https://ro.example.com", auth: _cred} // no push glob: push refused
}

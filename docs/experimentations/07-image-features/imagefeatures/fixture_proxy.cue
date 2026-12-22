// Registry template of the proxy of every engine sandbox (experiment 03
// format). The url is the name that the VM uses; the program points it to a
// fake registry in Go on the host, with a fake credential that stays on the
// host. Push is allowed only to team/*. Docker Hub is anonymous (not listed).
registry: push: {
	url:  "https://push.example.com"
	auth: {username: "ci", password: from: env: "LB_IF_PASSWORD"}
	push: ["team/*"]
}

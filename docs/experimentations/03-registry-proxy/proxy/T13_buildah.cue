// One configured registry for buildah. The url is the name that the VM uses;
// the test points it to a fake registry in Go.
registry: push: {
	url:  "https://push.example.com"
	auth: {username: "ci", password: from: env: "LB_T13_PASSWORD"}
	push: ["team/*"]
}

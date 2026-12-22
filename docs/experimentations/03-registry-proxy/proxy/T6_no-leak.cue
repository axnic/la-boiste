// good: the right credential (Bearer token flow). bad: a wrong credential, so
// that the errors are scanned too. The test points both urls to fake registries.
registry: {
	good: {url: "https://good.example.com", auth: {username: "ci", password: from: env: "LB_T6_GOOD"}, push: ["team/*"]}
	bad: {url: "https://bad.example.com", auth: {username: "ci", password: from: env: "LB_T6_WRONG"}, push: ["team/*"]}
}

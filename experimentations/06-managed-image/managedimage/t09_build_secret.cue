// Spec of T9: a build secret from a host variable.
image: managed: {
	tools: jq: "1.7.1"
	build: {
		network: allow: "example.com": true
		secrets: LB_TOKEN: from: env: "LB_MI_T9_TOKEN"
	}
}

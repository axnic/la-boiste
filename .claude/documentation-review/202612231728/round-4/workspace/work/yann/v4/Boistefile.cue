package lb
name: "p80"
sandbox: {
	image: from: "alpine:3.21"
	allowOutbound: ["example.org:443", "example.org:80"]
}

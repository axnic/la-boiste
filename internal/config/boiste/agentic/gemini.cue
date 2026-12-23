package agentic

// Gemini CLI (gemini).
gemini: {
	// The Gemini API (API key), Gemini Code Assist (sign-in with Google) and
	// the Google token endpoint. The Google sign-in page opens in the browser
	// of the Host.
	// https://aistudio.google.com/api-reference
	// https://developers.google.com/gemini-code-assist/docs/network-access
	outbounds: {"generativelanguage.googleapis.com:443": true, "cloudcode-pa.googleapis.com:443": true, "oauth2.googleapis.com:443": true}

	// settings.json, the Google sign-in and the history in ~/.gemini.
	// https://geminicli.com/docs/reference/configuration
	#state: _ // a volume for this harness only; do not share it with another harness

	// false: do not add this harness to the managed image (the "mise" package).
	#install: *true | bool

	// The result to unify into "sandbox": the state of the harness, its hosts (open;
	// set one to false to close it) and its part of the managed image.
	#use: {
		mounts: {
			"/home/agent/.gemini": #state
			...
		}
		allowOutbound: {for h, _ in outbounds {(h): *true | bool}, ...}
		if #install {#mise: {harness: {gemini: true, ...}, ...}}
		...
	}
}

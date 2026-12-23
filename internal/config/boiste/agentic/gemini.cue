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
	#use: {
		#state:   _
		#install: *true | bool // false: do not add this harness to the "mise" image
		#mise:    {if #install {harness: {gemini: true, ...}}, ...} // the inputs of the "mise" image
		out: {
			mounts: {"/home/agent/.gemini": #state, ...}
			...
		}
	}
}

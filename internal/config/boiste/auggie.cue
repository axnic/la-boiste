package boiste

// Auggie (auggie). No outbounds: the API host of Augment is not in its
// documentation (one host per tenant). Add the host of your tenant.
auggie: {
	// settings.json and the user rules in ~/.augment. The documentation does
	// not give the file of the sign-in; a report of a third party gives
	// ~/.augment/session.json.
	// https://docs.augmentcode.com/llms-full.txt
	#use: {
		#state: _
		out: {
			mounts: {"/home/agent/.augment": #state, ...}
			...
		}
	}
}

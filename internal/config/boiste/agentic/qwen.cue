package agentic

// Qwen Code (qwen).
qwen: {
	// The Qwen sign-in and the DashScope API. The API host of the Qwen OAuth
	// plan is not in the documentation: it is not listed.
	// https://qwenlm.github.io/qwen-code-docs/en/users/configuration/auth/
	outbounds: {"chat.qwen.ai:443": true, "dashscope.aliyuncs.com:443": true}

	// settings.json and the session backups in ~/.qwen. The documentation
	// does not give the file of the sign-in.
	// https://qwenlm.github.io/qwen-code-docs/en/users/configuration/settings/
	#use: {
		#state:   _
		#install: *true | bool // false: an image that is not "mise"
		out: {
			mounts: {"/home/agent/.qwen": #state, ...}
			if #install {image: from: mise: harness: qwen: true}
			...
		}
	}
}

package lang

// TypeScript: Node.js with "tsc" and "tsx". The hosts are the ones of "node".
typescript: #Product & _nodeCA & {
	outbounds: node.outbounds

	// The build installs "tsc" and "tsx" from the npm registry.
	buildOutbounds: node.buildOutbounds & node.outbounds & {"mise-versions.jdx.dev:443": true}

	// #version: a version of Node.js. #typescript, #tsx: versions.
	#version:    *"lts" | string
	#typescript: *"latest" | string
	#tsx:        *"latest" | string
	#tools: {node: #version, "npm:typescript": #typescript, "npm:tsx": #tsx}
	#registryTool: node.#registryTool
	#pkgEnv:       node.#pkgEnv
}

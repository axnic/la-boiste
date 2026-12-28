package preset

import "la-boiste.dev/boiste/mise/lang"

// What the files "devops_<category>.cue" share: each one adds its presets to
// the "devops" struct.

// The hosts of the run time that are yours (your clusters, your chart
// repositories, your servers, your cloud region) are not opened: add them to
// "allowOutbound". A preset opens only the fixed public service of its tool.
// The build hosts of a tool that is not on GitHub are in "buildOutbounds".

// Python and uv, for the tools that mise installs from PyPI (Ansible, Azure CLI)
// and the tools that need a Python (gcloud).
_python: #Preset & {
	buildOutbounds: lang.python.buildOutbounds & lang.python.outbounds
	#tools: {
		python: lang.python.#version
		uv:     *"latest" | string
	}
}

package lang

import "la-boiste.dev/boiste"

// Python with pip, and the other tools of Python. The hosts come from the
// documentation of each tool, not from a build of this helper.
python: {
	// Hosts of "pip install": the public index.
	outbounds: {"pypi.org:443": true, "files.pythonhosted.org:443": true}

	// Hosts of the build of an image that installs Python with mise: the
	// builds of Python come from GitHub, which "boiste.mise.base" holds.
	buildOutbounds: boiste.mise.tools

	// Python and pip. #version: a version of Python ("3.13"...).
	#use: #Use & {
		#version:     *"3.13" | string
		#tools:       {python: #version}
		#registryEnv: ["PIP_INDEX_URL"]
	}

	// uv.
	uv: {
		// Hosts of "uv": the same index as pip.
		outbounds: python.outbounds

		#use: #Use & {
			#version:     *"3.13" | string
			#uv:          *"latest" | string
			#tools:       {python: #version, uv: #uv}
			#registryEnv: ["UV_DEFAULT_INDEX"]
		}
	}

	// Poetry. No registry parameter: Poetry reads its repositories from the
	// pyproject.toml of the project.
	poetry: {
		outbounds: python.outbounds

		#use: #Use & {
			#version:     *"3.13" | string
			#poetry:      *"latest" | string
			#tools:       {python: #version, poetry: #poetry}
			#registryEnv: []
		}
	}
}

package lang

// Python with pip, and the other tools of Python. The hosts were tested with a
// closed network on a MicroVM (msb 0.8.5); the build hosts are in the image (the "mise" package).
// Run time: pip with the path of the interpreter needs only "outbounds". The
// "python" of the PATH is a mise shim: it needs github.com,
// mise-versions.jdx.dev, release-assets.githubusercontent.com and
// tuf-repo-cdn.sigstore.dev too, as "uv" with no --python (it downloads a
// CPython from GitHub) and Poetry do. Add them only if you need that.
python: {
	// Hosts of "pip install": the public index.
	outbounds: {"pypi.org:443": true, "files.pythonhosted.org:443": true}

	// Hosts of the build of an image that installs Python with mise: the
	// builds of Python come from GitHub, which the base hosts of the "mise" package hold.
	buildOutbounds: {"mise-versions.jdx.dev:443": true, "tuf-repo-cdn.sigstore.dev:443": true}

	// Python and pip. #version: a version of Python ("3.13"...).
	#use: #Use & {
		#buildOutbounds: buildOutbounds
		#version:     *"3.13" | string
		#tools:       {python: #version}
		#registryEnv: ["PIP_INDEX_URL"]
		#tokenError:    "the credentials go in the URL as basic auth, and msb does not replace a placeholder inside a base64 header"
	}

	// uv.
	uv: {
		// Hosts of "uv": the same index as pip.
		outbounds:      python.outbounds
		buildOutbounds: python.buildOutbounds

		#use: #Use & {
			#buildOutbounds: buildOutbounds
			#version:     *"3.13" | string
			#uv:          *"latest" | string
			#tools:       {python: #version, uv: #uv}
			#registryEnv: ["UV_DEFAULT_INDEX"]
			#caEnv:       {SSL_CERT_FILE: "/etc/ssl/certs/ca-certificates.crt"}
			#tokenError:    "the credentials go in the URL as basic auth, and msb does not replace a placeholder inside a base64 header"
		}
	}

	// Poetry. No registry parameter: Poetry reads its repositories from the
	// pyproject.toml of the project.
	poetry: {
		outbounds:      python.outbounds
		buildOutbounds: python.buildOutbounds & {"install.python-poetry.org:443": true}

		#use: #Use & {
			#buildOutbounds: buildOutbounds
			#version:     *"3.13" | string
			#poetry:      *"latest" | string
			#tools:       {python: #version, poetry: #poetry}
			#registryEnv: []
		}
	}
}

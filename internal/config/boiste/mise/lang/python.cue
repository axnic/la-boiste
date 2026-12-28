package lang

import (
	"strings"
)

// Python with pip, and the other tools of Python. The hosts were tested with a
// closed network on a MicroVM (msb 0.8.5); the build hosts are in the image (the "mise" package).
// Run time: pip with the path of the interpreter needs only "outbounds". The
// "python" of the PATH is a mise shim: it needs github.com,
// mise-versions.jdx.dev, release-assets.githubusercontent.com and
// tuf-repo-cdn.sigstore.dev too, as "uv" with no --python (it downloads a
// CPython from GitHub) and Poetry do. Add them only if you need that.
python: #Product & {
	// Hosts of "pip install": the public index.
	outbounds: {"pypi.org:443": true, "files.pythonhosted.org:443": true}

	// Hosts of the build of an image that installs Python with mise: the
	// builds of Python come from GitHub, which the base hosts of the "mise" package hold.
	buildOutbounds: {"mise-versions.jdx.dev:443": true, "tuf-repo-cdn.sigstore.dev:443": true}

	// Python and pip. #version: a version of Python ("3.13"...).
	#version:      *"3.13" | string
	#tools:        {python: #version}
	#registryTool: {name: "pip", scoped: false, token: false, tokenPre: "REGISTRY_", tokenSuf: "_TOKEN", render: #pipEnv}
	#pkgEnv:       PIP_CACHE_DIR: "\(#pkgMount)/pip"

	// uv.
	uv: #Product & {
		// Hosts of "uv": the same index as pip.
		outbounds:      python.outbounds
		buildOutbounds: python.buildOutbounds

		#version:      *"3.13" | string
		#uv:           *"latest" | string
		#tools:        {python: #version, uv: #uv}
		#registryTool: {name: "uv", scoped: false, token: false, tokenPre: "REGISTRY_", tokenSuf: "_TOKEN", render: #uvEnv}
		#pkgEnv:       UV_CACHE_DIR: "\(#pkgMount)/uv"
		#caEnv:        {SSL_CERT_FILE: "/etc/ssl/certs/ca-certificates.crt"}
	}

	// Poetry. No "#registries" (an error): Poetry reads its repositories from the
	// pyproject.toml of the project.
	poetry: #Product & {
		outbounds:      python.outbounds
		buildOutbounds: python.buildOutbounds & {"install.python-poetry.org:443": true}

		#version: *"3.13" | string
		#poetry:  *"latest" | string
		#tools:   {python: #version, poetry: #poetry}
		// The virtualenvs stay out of the volume: they point to the interpreter
		// of the image.
		#pkgEnv: {
			POETRY_CACHE_DIR:        "\(#pkgMount)/poetry"
			POETRY_VIRTUALENVS_PATH: "/home/agent/.cache/pypoetry/virtualenvs"
		}
	}
}

// pip and uv read variables, not a file.
#pipEnv: {
	in: #RegistryIn
	out: {
		if len(in.default) > 0 {PIP_INDEX_URL: in.default[0].url}
		if len(in.others) > 0 {PIP_EXTRA_INDEX_URL: strings.Join([for e in in.others {e.url}], " ")}
	}
}

#uvEnv: {
	in: #RegistryIn
	out: {
		if len(in.default) > 0 {UV_DEFAULT_INDEX: in.default[0].url}
		if len(in.others) > 0 {UV_INDEX: strings.Join([for e in in.others {e.url}], " ")}
	}
}

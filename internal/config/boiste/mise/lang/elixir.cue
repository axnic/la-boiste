package lang

// Elixir with Mix and Hex. Erlang/OTP comes from the apk packages of Wolfi (see
// erlang.cue), Elixir from mise (the precompiled builds of Hex).
elixir: #Product & {
	// Hosts of "mix local.hex", "mix local.rebar" and "mix deps.get".
	outbounds: {"repo.hex.pm:443": true, "builds.hex.pm:443": true}

	// Hosts of the build of an image that installs Elixir with mise.
	buildOutbounds: {"builds.hex.pm:443": true, "mise-versions.jdx.dev:443": true}

	// #version: a version of Elixir. #otp: the major version of Erlang/OTP.
	#version:  *"latest" | string
	#otp:      *"29" | string
	#tools:    {elixir: #version}
	#packages: {"erlang-\(#otp)": true, "erlang-\(#otp)-dev": true}
	// Hex has its own CA list: without this, the CA of the msb filter is unknown.
	#caEnv: HEX_CACERTS_PATH: "/etc/ssl/certs/ca-certificates.crt"
	#pkgEnv: {
		MIX_HOME: "\(#pkgMount)/mix"
		HEX_HOME: "\(#pkgMount)/hex"
	}
}

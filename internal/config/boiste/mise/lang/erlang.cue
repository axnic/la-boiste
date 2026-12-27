package lang

// Erlang/OTP with rebar3, both from the apk packages of Wolfi.
erlang: #Product & {
	// Hosts of "rebar3 compile" with packages of Hex.
	outbounds: {"repo.hex.pm:443": true}

	// #version: the major version of Erlang/OTP.
	#version:  *"29" | string
	#packages: {"erlang-\(#version)": true, "erlang-\(#version)-dev": true, "erl\(#version)-rebar3": true}
	#pkgEnv:   REBAR_CACHE_DIR: "\(#pkgMount)/rebar3"
}

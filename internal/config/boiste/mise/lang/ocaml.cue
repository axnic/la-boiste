package lang

// OCaml with opam, both from the apk packages of Wolfi.
ocaml: #Product & {
	// Hosts of "opam init" and "opam update". The sources of a package are on
	// the host of its project.
	outbounds: {"opam.ocaml.org:443": true}

	#packages: {ocaml: true, opam: true, gcc: true, "glibc-dev": true, make: true, patch: true, unzip: true, bubblewrap: true, rsync: true}
	#pkgEnv:   OPAMROOT: "\(#pkgMount)/opam"
}

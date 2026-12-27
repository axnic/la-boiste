package lang

// Racket, the Lisp of this library (mise has no tool for Common Lisp). The
// minimal distribution: "raco pkg install --catalog https://pkgs.racket-lang.org"
// adds the rest. Without "--catalog", a default catalog redirects to plain HTTP,
// which stays closed.
racket: #Product & {
	// Hosts of "raco pkg install": the catalogs and the packages.
	outbounds: {"pkgs.racket-lang.org:443": true, "download.racket-lang.org:443": true, "github.com:443": true, "codeload.github.com:443": true}

	// Hosts of the build of an image that installs Racket with mise.
	buildOutbounds: {"download.racket-lang.org:443": true, "mirror.racket-lang.org:443": true, "mise-versions.jdx.dev:443": true}

	// Racket loads libssl and libcrypto 3 at run time ("raco pkg install").
	#packages: {libcrypto3: true, libssl3: true}

	// Racket. #version: a version of Racket ("8"...).
	#version: *"latest" | string
	#tools:   {racket: #version}

	// The folder of the packages that agent installs.
	#pkgEnv: PLTADDONDIR: "\(#pkgMount)/racket"
}

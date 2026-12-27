package lang

import "strings"

// Perl (a relocatable build) with cpanm, and cpan.
perl: #Product & {
	// Hosts of "cpanm": the index and the archives of CPAN.
	outbounds: {"cpanmetadb.plackperl.org:443": true, "www.cpan.org:443": true, "cpan.org:443": true}

	buildOutbounds: {"mise-versions.jdx.dev:443": true}

	#version: *"latest" | string
	#tools:   {perl: #version}
	// make and the compiler: most distributions of CPAN need them.
	#packages: {"build-base": true}

	// The modules that cpanm installs, and its work folder.
	#pkgEnv: {
		PERL_CPANM_HOME: "\(#pkgMount)/cpanm"
		PERL5LIB:        "\(#pkgMount)/perl5/lib/perl5"
	}

	// cpanm uses http by default, and the sandbox opens port 443 only.
	#runtime: _
	#use: env: PERL_CPANM_OPT: strings.Join([
		"--mirror https://www.cpan.org --cpanmetadb https://cpanmetadb.plackperl.org/v1.0/",
		if #runtime != null {"--local-lib=\(#pkgMount)/perl5"},
	], " ")
}

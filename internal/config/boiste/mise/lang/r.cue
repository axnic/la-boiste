package lang

// R with CRAN, from the apk package of Wolfi.
r: #Product & {
	// Hosts of "install.packages": the CDN of CRAN.
	outbounds: {"cloud.r-project.org:443": true}

	#packages: {R: true, "R-dev": true}

	// R ignores a library folder that does not exist.
	#runtime: _
	if #runtime != null {
		#provision: "r-library": {
			optional: true
			run:      "install -d -o agent -g agent \(#pkgMount)/r"
		}
	}
	#pkgEnv: R_LIBS_USER: "\(#pkgMount)/r"
}

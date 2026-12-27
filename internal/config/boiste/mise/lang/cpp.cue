package lang

// C and C++: gcc and clang from apk, CMake and Ninja with mise. The product
// does not install vcpkg; it moves the caches of a vcpkg that you install.
cpp: #Product & {
	// apk and mise bring the tools: nothing to reach at run time.
	outbounds: {}

	// Hosts of the build of an image that installs CMake and Ninja with mise.
	buildOutbounds: {"mise-versions.jdx.dev:443": true, "tuf-repo-cdn.sigstore.dev:443": true}

	#packages: {"build-base": true, clang: true}

	// #cmake, #ninja: versions.
	#cmake: *"latest" | string
	#ninja: *"latest" | string
	#tools: {cmake: #cmake, ninja: #ninja}

	#pkgEnv: {
		VCPKG_DOWNLOADS:            "\(#pkgMount)/vcpkg/downloads"
		VCPKG_DEFAULT_BINARY_CACHE: "\(#pkgMount)/vcpkg/archives"
	}

	// vcpkg refuses a cache folder that does not exist.
	#runtime: _
	if #runtime != null {
		#provision: "vcpkg-cache": {
			optional: true
			run:      "mkdir -p \(#pkgMount)/vcpkg/downloads \(#pkgMount)/vcpkg/archives && chown -R agent:agent \(#pkgMount)/vcpkg"
		}
	}

	// Conan.
	conan: #Product & {
		// Hosts of "conan install": Conan Center.
		outbounds: {"center2.conan.io:443": true}
		buildOutbounds: cpp.buildOutbounds & {"pypi.org:443": true, "files.pythonhosted.org:443": true}

		#cmake: *"latest" | string
		#ninja: *"latest" | string
		#conan: *"latest" | string
		#tools: {cmake: #cmake, ninja: #ninja, python: "3.13", uv: "latest", conan: #conan}
		#packages: {"build-base": true, clang: true}

		// The home of Conan holds the profiles and the package cache.
		#pkgEnv: CONAN_HOME: "\(#pkgMount)/conan"
	}
}

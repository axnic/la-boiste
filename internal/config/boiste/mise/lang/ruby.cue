package lang

// Ruby with Bundler and RubyGems.
ruby: #Product & {
	// Hosts of "bundle install" and "gem install": RubyGems.
	outbounds: {"rubygems.org:443": true, "index.rubygems.org:443": true}

	buildOutbounds: {"mise-versions.jdx.dev:443": true, "tuf-repo-cdn.sigstore.dev:443": true}

	// The compiler and make, for the gems with a native extension.
	#packages: {"build-base": true}

	// #version: a version of Ruby ("3.4"...).
	#version: *"3.4" | string
	#tools:   {ruby: #version}
	// The gems that Bundler installs. "gem install" writes in the install of Ruby.
	#pkgEnv: BUNDLE_PATH: "\(#pkgMount)/bundle"
}

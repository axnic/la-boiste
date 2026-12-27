package lang

// Dart with pub.
dart: #Product & {
	// Hosts of "dart pub get": the public repository.
	outbounds: {"pub.dev:443": true}

	// Hosts of the build of an image that installs Dart with mise (the SDK).
	buildOutbounds: {"storage.googleapis.com:443": true, "mise-versions.jdx.dev:443": true}

	// Dart. #version: a version of Dart ("3.9"...).
	#version: *"latest" | string
	#tools:   {dart: #version}
	#pkgEnv:  PUB_CACHE: "\(#pkgMount)/pub"
}

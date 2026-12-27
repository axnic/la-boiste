package lang

// Groovy, with Grape (@Grab).
groovy: #Product & {
	// Hosts of Grape: Maven Central.
	outbounds: {"repo1.maven.org:443": true}

	buildOutbounds: java.buildOutbounds & {"archive.apache.org:443": true}

	#version:   *"latest" | string
	#java:      *"21" | string
	#tools:     {java: #java, groovy: #version}
	#provision: java.provision
	#pkgEnv:    JAVA_OPTS: "-Dgrape.root=\(#pkgMount)/grape"
}

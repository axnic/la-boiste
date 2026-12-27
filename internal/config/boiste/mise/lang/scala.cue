package lang

// Scala with sbt.
scala: #Product & {
	// Hosts of "sbt": Maven Central.
	outbounds: {"repo1.maven.org:443": true}

	buildOutbounds: java.buildOutbounds

	#version:   *"latest" | string
	#sbt:       *"latest" | string
	#java:      *"21" | string
	#tools:     {java: #java, scala: #version, sbt: #sbt}
	#provision: java.provision
	#pkgEnv: {
		COURSIER_CACHE: "\(#pkgMount)/coursier"
		SBT_OPTS:       "-Dsbt.global.base=\(#pkgMount)/sbt -Dsbt.boot.directory=\(#pkgMount)/sbt/boot -Dsbt.ivy.home=\(#pkgMount)/ivy2"
	}
}

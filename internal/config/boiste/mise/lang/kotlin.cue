package lang

// Kotlin: the JDK and the compiler. A project gets its packages with Gradle or
// Maven: unify "lang.java.gradle" or "lang.java.maven" too, with the same #java.
kotlin: #Product & {
	// Kotlin has no package registry of its own.
	outbounds: {}

	buildOutbounds: java.buildOutbounds

	#version:   *"latest" | string
	#java:      *"21" | string
	#tools:     {java: #java, kotlin: #version}
	#provision: java.provision
}

package lang

// Java with Maven or Gradle. The hosts come from the documentation of each
// tool, not from a build of this helper. No registry parameter: Maven and
// Gradle read their repositories from settings files.
java: {
	// Hosts of the build of an image that installs Java with mise.
	buildOutbounds: {"github.com:443": true, "api.adoptium.net:443": true}

	// Maven.
	maven: {
		// Hosts of "mvn": Maven Central.
		outbounds: {"repo.maven.apache.org:443": true}

		#use: #Use & {
			#version:     *"21" | string
			#maven:       *"latest" | string
			#tools:       {java: #version, maven: #maven}
			#registryEnv: []
		}
	}

	// Gradle.
	gradle: {
		// Hosts of "gradle": Maven Central, the plugin portal and the
		// distributions.
		outbounds: {"repo.maven.apache.org:443": true, "plugins.gradle.org:443": true, "services.gradle.org:443": true}

		#use: #Use & {
			#version:     *"21" | string
			#gradle:      *"latest" | string
			#tools:       {java: #version, gradle: #gradle}
			#registryEnv: []
		}
	}
}

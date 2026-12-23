package lang

// Java with Maven or Gradle. The hosts were tested with a closed network on a
// MicroVM (msb 0.8.5); join boiste.mise.base for the build. No registry
// parameter: Maven and Gradle read their repositories from settings files.
// Maven and Gradle do not trust the CA of the msb network filter, so HTTPS
// fails with "PKIX path building failed" until a trust store that holds
// /.msb/tls/ca.pem is set (MAVEN_OPTS, GRADLE_OPTS): see the reference.
java: {
	// Hosts of the build of an image that installs Java with mise.
	buildOutbounds: {"mise-versions.jdx.dev:443": true, "mise-java.jdx.dev:443": true}

	// Maven.
	maven: {
		// Hosts of "mvn": Maven Central.
		outbounds: {"repo.maven.apache.org:443": true}

		// Maven is downloaded from archive.apache.org.
		buildOutbounds: java.buildOutbounds & {"archive.apache.org:443": true}

		#use: #Use & {
			#version:     *"21" | string
			#maven:       *"latest" | string
			#tools:       {java: #version, maven: #maven}
			#registryEnv: []
		}
	}

	// Gradle.
	gradle: {
		// Hosts of "gradle": Maven Central, the plugin portal and its artifacts.
		// services.gradle.org (the wrapper distributions) was not tested.
		outbounds: {"repo.maven.apache.org:443": true, "plugins.gradle.org:443": true, "plugins-artifacts.gradle.org:443": true, "services.gradle.org:443": true}

		buildOutbounds: java.buildOutbounds

		#use: #Use & {
			#version:     *"21" | string
			#gradle:      *"latest" | string
			#tools:       {java: #version, gradle: #gradle}
			#registryEnv: []
		}
	}
}

package lang

import "la-boiste.dev/boiste/mise/hosts"

// Java with Maven or Gradle. The hosts were tested with a closed network on a
// MicroVM (msb 0.8.5); the build hosts are in the image (the "mise" package). "#registries" is an
// error (not supported yet): Maven and Gradle read their repositories from settings files.
// The JVM trusts the CA of the msb network filter because a "provision" step
// imports it into the JDK trust store at each start of the MicroVM: no variable
// can do this (see the reference).
java: {
	// The JVM reads no PEM file and no variable for this (only a JKS or PKCS12
	// file), and msb writes its CA when the MicroVM boots, so no image step knows
	// it. This step imports the CA into the trust store of each JDK that mise
	// installed for agent. Without a CA file (open network), it does nothing. The
	// alias is replaced, so a restart does not pile up CAs. A failed import
	// leaves Maven and Gradle without the CA: not worth a MicroVM that does not
	// come up, so it is a warning.
	provision: "java-ca": {
		optional: true
		run: #"""
			[ -f \#(#msbCA) ] || exit 0
			for k in /home/agent/.local/share/mise/installs/java/*/lib/security/cacerts; do
			  [ -f "$k" ] || continue
			  kt=${k%/lib/security/cacerts}/bin/keytool
			  "$kt" -delete -alias lb-msb -keystore "$k" -storepass changeit >/dev/null 2>&1
			  "$kt" -importcert -noprompt -alias lb-msb -file \#(#msbCA) -keystore "$k" -storepass changeit >/dev/null || exit 1
			done
			"""#
	}

	// Hosts of the build of an image that installs Java with mise.
	buildOutbounds: hosts.lang.java.build

	// Maven.
	maven: #Product & {
		// Hosts of "mvn": Maven Central.
		outbounds: hosts.lang.maven.run

		// Maven is downloaded from archive.apache.org.
		buildOutbounds: hosts.lang.maven.build

		#version:   *"21" | string
		#maven:     *"latest" | string
		#tools:     {java: #version, maven: #maven}
		#provision: java.provision
	}

	// Gradle.
	gradle: #Product & {
		// Hosts of "gradle": Maven Central, the plugin portal and its artifacts.
		// services.gradle.org (the wrapper distributions) was not tested.
		outbounds: hosts.lang.gradle.run

		buildOutbounds: hosts.lang.gradle.build

		#version:   *"21" | string
		#gradle:    *"latest" | string
		#tools:     {java: #version, gradle: #gradle}
		#provision: java.provision
	}
}

package lang

// The local Maven repository (~/.m2/repository) has no variable: this step
// links it into the "#runtime" volume.
_m2Link: {
	optional: true
	run: #"""
		d=/home/agent/.m2/repository s=\#(#pkgMount)/maven
		[ -L $d ] && exit 0
		mkdir -p $s /home/agent/.m2 && chown agent:agent $s /home/agent/.m2
		[ -d $d ] && cp -a $d/. $s/ && rm -rf $d
		ln -s $s $d
		"""#
}

// Clojure with deps.edn (the "clojure" command), and Leiningen.
clojure: #Product & {
	// Hosts of the dependencies: Maven Central and Clojars.
	outbounds: {"repo1.maven.org:443": true, "repo.clojars.org:443": true}

	buildOutbounds: java.buildOutbounds & {"download.clojure.org:443": true}

	#version:   *"latest" | string
	#java:      *"21" | string
	#tools:     {java: #java, clojure: #version}
	#runtime:   _
	#provision: java.provision & {
		if #runtime != null {"m2-cache": _m2Link}
	}
	// The git libraries of deps.edn.
	#pkgEnv: GITLIBS: "\(#pkgMount)/gitlibs"

	// Leiningen. It is not in mise: a step of each start downloads its script,
	// and the script downloads its jar at the first run.
	lein: #Product & {
		// The script comes from Codeberg, the jar from the GitHub releases.
		outbounds: clojure.outbounds & {
			"codeberg.org:443":                         true
			"github.com:443":                           true
			"release-assets.githubusercontent.com:443": true
		}

		buildOutbounds: java.buildOutbounds

		#version: *"2.12.0" | =~"^[0-9][A-Za-z0-9.-]*$"
		#java:    *"21" | string
		#tools:   {java: #java}
		#runtime: _
		#provision: java.provision & {
			lein: run: #"""
				[ -x /usr/local/bin/lein ] && exit 0
				curl -fsSL https://codeberg.org/leiningen/leiningen/raw/tag/\#(#version)/bin/lein -o /usr/local/bin/lein.tmp &&
				chmod 755 /usr/local/bin/lein.tmp && mv /usr/local/bin/lein.tmp /usr/local/bin/lein
				"""#
			if #runtime != null {"m2-cache": _m2Link}
		}
	}
}

package preset

import "la-boiste.dev/boiste/mise/lang"

// Development presets. A preset with a language unifies the "#use" of the "lang"
// product into its own "#use": the product opens its hosts, its variables and
// its provision steps. "#requires" of such a preset does not bring the language:
// it carries presets only. A runtime host that is not in a "lang" product is in
// "outbounds" here.
dev: {
	// Node.js, npm and pnpm, with the system libraries of the browsers of
	// Playwright: Chromium of Wolfi brings them. https://playwright.dev
	web: #Preset & {
		#packages: {chromium: true, "font-liberation": true}

		// The hosts of "playwright install chromium".
		outbounds: {"cdn.playwright.dev:443": true, "storage.googleapis.com:443": true}

		#install: _
		let install = #install
		#use: (lang.node.pnpm & {#install: install}).#use
	}

	// Python with uv, ruff and DuckDB. https://docs.astral.sh/ruff,
	// https://duckdb.org
	"python-data": #Preset & {
		#tools: {
			ruff:   *"latest" | string
			duckdb: *"latest" | string
		}

		#install: _
		let install = #install
		#use: (lang.python.uv & {#install: install}).#use
	}

	// Go and golangci-lint. https://golangci-lint.run
	"backend-go": #Preset & {
		#tools: "golangci-lint": *"latest" | string

		#install: _
		let install = #install
		#use: (lang.go & {#install: install}).#use
	}

	// Rust, cargo-nextest and the C toolchain for the native dependencies.
	// https://nexte.st
	"rust-systems": #Preset & {
		#tools: "cargo-nextest": *"latest" | string
		#packages: {"build-base": true, clang: true, cmake: true, pkgconf: true, "openssl-dev": true}

		#install: _
		let install = #install
		#use: (lang.rust & {#install: install}).#use
	}

	// Java with Maven and Gradle, for Spring projects.
	"java-spring": #Preset & {
		#install: _
		let install = #install
		#use: (lang.java.maven & {#install: install}).#use & (lang.java.gradle & {#install: install}).#use
	}

	// Dart and Kotlin, with Java and Gradle. No Flutter: it has no archive for
	// Linux arm64. https://dart.dev, https://kotlinlang.org
	mobile: #Preset & {
		// Hosts of "dart pub get".
		outbounds: {"pub.dev:443": true}

		// The archive of Dart is on Google Cloud Storage.
		buildOutbounds: {"storage.googleapis.com:443": true}

		#tools: {
			dart:   *"latest" | string
			kotlin: *"latest" | string
		}

		#install: _
		let install = #install
		#use: (lang.java.gradle & {#install: install}).#use
	}

	// .NET SDK. https://learn.microsoft.com/dotnet/core/tools
	dotnet: #Preset & {
		// Hosts of "dotnet restore": NuGet.
		outbounds: {"api.nuget.org:443": true}

		// The hosts of the install script and of the SDK archive.
		buildOutbounds: {"dot.net:443": true, "builds.dotnet.microsoft.com:443": true}

		#tools:    dotnet: *"latest" | string
		#packages: icu:    true
	}

	// Database clients: psql, mysql, sqlite3, valkey-cli (the Redis protocol)
	// and usql. The servers are yours. https://github.com/xo/usql
	database: #Preset & {
		#tools: usql: *"latest" | string
		#packages: {"postgresql-18-client": true, "mysql-9.7-client": true, sqlite: true, "valkey-cli": true}
	}

	// API clients: curl (in every managed image), HTTPie, grpcurl, jq, yq and
	// mkcert. https://httpie.io, https://github.com/FiloSottile/mkcert
	api: #Preset & {
		#tools: {
			grpcurl: *"latest" | string
			jq:      *"latest" | string
			yq:      *"latest" | string
			mkcert:  *"latest" | string
		}
		#packages: httpie: true
	}
}

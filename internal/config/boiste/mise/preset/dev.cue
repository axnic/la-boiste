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

	// Rust, cargo-nextest and the C toolchain for the native dependencies.
	// https://nexte.st
	"rust-native": #Preset & {
		#tools: "cargo-nextest": *"latest" | string
		#packages: {"build-base": true, clang: true, cmake: true, pkgconf: true, "openssl-dev": true}

		#install: _
		let install = #install
		#use: (lang.rust & {#install: install}).#use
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

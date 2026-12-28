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

	// Database clients. Only "usql", the universal client, is in by default:
	// each database is a field that you set to true or to its options. A
	// database entry installs the client tools; "server: true" also installs the
	// server. Nothing starts a server. "version" is the version of what the
	// entry installs; without it, the newest one of Wolfi or of mise. The hosts
	// of your database servers are yours. https://github.com/xo/usql
	database: {
		#Preset
		#free: _

		#tools: usql: *"latest" | string

		// Each entry is a regular field, false by default: with an optional field,
		// "if x != _|_" is false for a struct once the schema is unified (seen with
		// CUE 0.18.0).
		postgresql: *false | bool | close({version?: string, server: *false | bool})
		mysql:      *false | bool | close({version?: string, server: *false | bool})
		mariadb:    *false | bool | close({version?: string, server: *false | bool})
		// "free: true": Valkey. Redis itself is the conda package of mise, which
		// holds the server too.
		redis:       *false | bool | close({free: *#free | bool, version?: string, server: *false | bool})
		sqlite:      *false | bool
		mongodb:     *false | bool | close({version?: string})
		duckdb:      *false | bool | close({version?: string})
		cockroachdb: *false | bool | close({version?: string})
		clickhouse:  *false | bool | close({version?: string})
		// The apk packages of Cassandra and Neo4j hold the server too.
		cassandra: *false | bool | close({version?: string})
		neo4j:     *false | bool | close({version?: string})

		#packages: (_apk & {in: postgresql, base: "postgresql", client: "-client"}).out
		#packages: (_apk & {in: mysql, base: "mysql", client: "-client"}).out
		#packages: (_apk & {in: mariadb, base: "mariadb", client: "-client"}).out
		#packages: (_apk & {in: clickhouse, base: "clickhouse"}).out
		#packages: (_apk & {in: cassandra, base: "cassandra-5.0", versioned: "cassandra"}).out
		#packages: (_apk & {in: neo4j, base: "neo4j-2026.07", versioned: "neo4j"}).out
		#packages: (_apk & {in: sqlite, base: "sqlite"}).out

		_redis:  _entry & {in: redis}
		_valkey: [if _redis.opts.free != _|_ {_redis.opts.free}, #free][0]
		if _redis.on && _valkey {#packages: (_apk & {in: redis, base: "valkey", client: "-cli"}).out}
		if _redis.on && !_valkey {
			#tools: redis:                            [if _redis.opts.version != _|_ {_redis.opts.version}, "latest"][0]
			buildOutbounds: "conda.anaconda.org:443": true
		}

		#tools: (_mise & {in: mongodb, tool: "mongosh"}).out
		#tools: (_mise & {in: duckdb, tool: "duckdb"}).out
		#tools: (_mise & {in: cockroachdb, tool: "cockroach"}).out
		if (_entry & {in: cockroachdb}).on {buildOutbounds: "binaries.cockroachdb.com:443": true}
	}

	// API development and operations: HTTP (curl, in every managed image,
	// HTTPie, hurl), gRPC (grpcurl, evans), schemas (buf, protoc, spectral),
	// load (k6, oha), certificates (mkcert, step), WebSocket (websocat), tunnels
	// (cloudflared), jq and yq.
	api: #Preset & {
		#tools: {
			for t in ["jq", "yq", "grpcurl", "evans", "buf", "protoc", "hurl", "k6", "oha", "spectral", "mkcert", "step", "websocat", "cloudflared"] {
				(t): *"latest" | string
			}
		}

		// libxml2-2.13-2: hurl needs "libxml2.so.2".
		#packages: {httpie: true, "libxml2-2.13-2": true}

		// Spectral is a Node.js program with its own root certificates.
		#caEnv: NODE_EXTRA_CA_CERTS: lang.#msbCA
	}
}

// An entry of "database": on, and its options ({} for true).
_entry: {
	in:   _
	on:   (in & false) == _|_
	opts: [if (in & {...}) != _|_ {in}, {}][0]
}

// The apk packages of a database entry. "client": the suffix of the client
// package. The server package has no suffix.
_apk: {
	in:        _
	base:      string
	client:    *"" | string
	versioned: *base | string
	_e:        _entry & {"in": in}
	_name:     [if _e.opts.version != _|_ {"\(versioned)-\(_e.opts.version)"}, base][0]
	out: {
		if _e.on {("\(_name)\(client)"): true}
		if _e.on && _e.opts.server != _|_ if _e.opts.server {(_name): true}
	}
}

// The mise tool of a database entry.
_mise: {
	in:   _
	tool: string
	_e:   _entry & {"in": in}
	out: {
		if _e.on {(tool): [if _e.opts.version != _|_ {_e.opts.version}, "latest"][0]}
	}
}

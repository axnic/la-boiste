// Observability: a plain image for a CI job, with OpenTelemetry. No agent.

package lb

import (
	"la-boiste.dev/boiste/mise/lang"
	"la-boiste.dev/boiste/mise"
)

name: "otel-ci"

// --- Volumes -----------------------------------------------------------------

volumes: work: kind: "dir"

// --- Sandbox -----------------------------------------------------------------

// No harness: the managed image holds the tools of the job only.
sandbox: mise.#Sandbox & (lang.go & {#version: "1.26"}).#use & {
	#mise: packages: {jq: true}

	mounts: "/home/agent/work": volumes.work

	// The OpenTelemetry variables of the job. The endpoint is not a secret.
	env: {
		OTEL_SERVICE_NAME:           "ci-job"
		OTEL_EXPORTER_OTLP_ENDPOINT: "https://otel.example.com"
		OTEL_EXPORTER_OTLP_PROTOCOL: "http/protobuf"
	}

	// The token goes to the collector only: the job holds a placeholder.
	secrets: OTEL_TOKEN: {
		from: env: "OTEL_TOKEN"
		sendTo: "otel.example.com": true
	}

	// A file that the CLI writes at each start. "{{team}}" is read on the Host.
	files: "/home/agent/.config/ci/otel.env": {
		content: "OTEL_RESOURCE_ATTRIBUTES=team={{team}},ci=true\n"
		values: team: from: env: "CI_TEAM"
		mode: "0600"
	}

	// Commands as root at each start, in the order of their names.
	provision: "10-otel-dir": run: "mkdir -p /var/log/otel && chown agent /var/log/otel"

	allowOutbound: "otel.example.com:443": true
}

module la-boiste/experimentations/hostchannel

go 1.27.5

replace la-boiste/experimentations/sdk => ../00-experimentations-sdk

require (
	github.com/google/go-containerregistry v0.22.1
	github.com/superradcompany/microsandbox/sdk/go v0.8.5
	golang.org/x/crypto v0.60.0
	golang.org/x/sys v0.50.0
	la-boiste/experimentations/sdk v0.0.0-00010101000000-000000000000
)

require (
	github.com/docker/cli v29.7.2+incompatible // indirect
	github.com/docker/docker-credential-helpers v0.9.3 // indirect
	github.com/klauspost/compress v1.20.2 // indirect
	github.com/opencontainers/go-digest v1.0.0 // indirect
	github.com/opencontainers/image-spec v1.1.1 // indirect
	github.com/sirupsen/logrus v1.9.4 // indirect
	github.com/superradcompany/microsandbox/sdk/go/core v0.8.5 // indirect
	golang.org/x/sync v0.22.0 // indirect
	gotest.tools/v3 v3.5.2 // indirect
)

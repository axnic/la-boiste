module la-boiste/experimentations/sbxsecrets

go 1.27.5

replace la-boiste/experimentations/sdk => ../00-experimentations-sdk

require (
	github.com/superradcompany/microsandbox/sdk/go v0.8.5
	la-boiste/experimentations/sdk v0.0.0-00010101000000-000000000000
)

require github.com/superradcompany/microsandbox/sdk/go/core v0.8.5 // indirect

module la-boiste/experimentations

go 1.27.5

require (
	github.com/smol-machines/smolvm-sdk/smolvm-go v0.0.0-20260722020427-a93b098883b2
	github.com/superradcompany/microsandbox/sdk/go v0.8.5
	la-boiste/experimentations/sdk v0.0.0
)

require github.com/superradcompany/microsandbox/sdk/go/core v0.8.5 // indirect

replace la-boiste/experimentations/sdk => ../00-experimentations-sdk

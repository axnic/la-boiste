// Package builder is the contract every image build approach implements.
// Experiments call Current() and adapt to Caps.
package builder

import (
	"errors"
	"time"

	experiment "la-boiste/experimentations/sdk"
)

// Caps says what an approach can do. Experiments Skip or Partial when a
// capability is missing.
type Caps struct {
	Run           bool // executes RUN steps
	MultiStage    bool // COPY --from
	NetworkPolicy bool // per-build network allow-list (Request.AllowHosts)
	NeedsDaemon   bool // a long-running daemon (host or in a micro-VM) must be up
}

// Request describes one build.
type Request struct {
	ContextDir string // directory holding the Dockerfile and files
	Dockerfile string // relative to ContextDir; default "Dockerfile"
	Tag        string
	// NoCache means "start from an empty state": no build cache AND no locally
	// stored base image (the base image is pulled again). Each approach
	// implements it in its Build.
	NoCache    bool
	AllowHosts []string // hosts a RUN step may reach; nil = unrestricted. Only if Caps.NetworkPolicy
}

// Result is the outcome of one build.
type Result struct {
	Tar         string // OCI (or docker) archive on the host
	Digest      string // image digest or ID
	Duration    time.Duration
	CachedSteps int    // -1 if unknown
	Log         string // tail of the build output
}

// Reproducible is optionally implemented by a Builder to say how it was
// configured for reproducible builds (for example SOURCE_DATE_EPOCH, rewrite
// of timestamps). T6 logs the note: the setting is part of the approach
// configuration.
type Reproducible interface{ ReproducibleNote() string }

// Builder is one approach (docker, buildkit, buildah, registry).
type Builder interface {
	Name() string
	Caps() Caps
	// Start checks or starts the daemon or micro-VM. Idempotent.
	Start(e *experiment.E) error
	Build(e *experiment.E, r Request) (Result, error)
	// Stop removes what Start created (VMs are named lb-b-*).
	Stop(e *experiment.E)
}

var current Builder

// Use sets the builder; each cmd main calls it before experiment.Main.
func Use(b Builder) { current = b }

// Current returns the builder set by Use, or nil.
func Current() Builder { return current }

// DockerfilePath returns the Dockerfile path of r, applying the default.
func (r Request) DockerfilePath() string {
	if r.Dockerfile == "" {
		return r.ContextDir + "/Dockerfile"
	}
	return r.ContextDir + "/" + r.Dockerfile
}

// ErrUnsupported is matched with errors.Is by any error that says an approach
// cannot handle a Dockerfile instruction.
var ErrUnsupported = errors.New("unsupported instruction")

// UnsupportedError names the instruction an approach cannot handle.
type UnsupportedError struct{ Instruction, Reason string }

func (u *UnsupportedError) Error() string {
	return "unsupported instruction " + u.Instruction + ": " + u.Reason
}

// Is makes errors.Is(err, ErrUnsupported) true.
func (u *UnsupportedError) Is(target error) bool { return target == ErrUnsupported }

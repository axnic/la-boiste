package stack

import (
	"errors"
	"fmt"
	"github.com/axnic/la-boiste/internal/i18n"
	"os"
	"path/filepath"
	"strings"

	"github.com/axnic/la-boiste/internal/exec"
)

// ValidateVMCP checks the vmcp.yaml text with `thv vmcp validate` in a throwaway container of image.
// The text goes into a temporary directory mounted read-only; the container has no network and publishes nothing.
// A refusal returns the output of thv.
func ValidateVMCP(bin, image string, yaml []byte) error {
	dir, err := os.MkdirTemp("", "boiste-validate-") // mode 0700
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(dir) }()

	if err := os.WriteFile(filepath.Join(dir, "vmcp.yaml"), yaml, 0o644); err != nil {
		return err
	}

	res, err := exec.Run(validateCmd(bin, image, dir))
	if err != nil {
		return err
	}

	if res.Code != 0 {
		out := strings.TrimSpace(res.Stderr + "\n" + res.Stdout)
		// --pull never: a missing image is reported, not pulled. install and up build it.
		if strings.Contains(out, "Unable to find image") {
			return errors.New(i18n.Sprintf("image %s missing: run mise run image:build", image))
		}

		return fmt.Errorf("docker run: thv vmcp validate: code %d: %s", res.Code, out)
	}

	return nil
}

// validateCmd is the docker run of the check, with the 60 s ceiling of runTimeout.
func validateCmd(bin, image, dir string) exec.Cmd {
	return exec.Cmd{Name: bin, Args: validateArgv(image, dir), Timeout: runTimeout}
}

// validateArgv is `run --rm --network none --read-only -v <dir>:/cfg:ro --entrypoint thv <image> vmcp validate -c
// /cfg/vmcp.yaml`. Not a compose call.
func validateArgv(image, dir string) []string {
	return []string{
		"run", "--rm", "--pull", "never", "--network", "none", "--read-only",
		"-v", dir + ":/cfg:ro",
		"--entrypoint", "thv", image,
		"vmcp", "validate", "-c", "/cfg/vmcp.yaml",
	}
}

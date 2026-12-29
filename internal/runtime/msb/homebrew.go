package msb

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
)

// init points the SDK to the msb of Homebrew. The SDK looks for the runtime in
// the folder of msb and in MSB_PATH, never in the PATH.
func init() {
	home := os.Getenv("MSB_HOME")
	if home == "" {
		user, err := os.UserHomeDir()
		if err != nil {
			return
		}

		home = filepath.Join(user, ".microsandbox")
	}

	if os.Getenv("MSB_PATH") != "" || os.Getenv("MSB_LIBKRUNFW_PATH") != "" || exists(filepath.Join(home, "bin", "msb")) {
		return
	}

	path, err := exec.LookPath("msb")
	if err != nil {
		return
	}

	if bin, lib, ok := homebrewRuntime(path, runtime.GOOS); ok {
		os.Setenv("MSB_PATH", bin)           //nolint:errcheck // without it, the SDK says what is missing
		os.Setenv("MSB_LIBKRUNFW_PATH", lib) //nolint:errcheck // same
	}
}

// homebrewRuntime gives msb and libkrunfw of the Homebrew formula that has path
// in its bin folder. path is a link to a wrapper script; both files are in
// libexec.
func homebrewRuntime(path, goos string) (bin, lib string, ok bool) {
	path, err := filepath.EvalSymlinks(path)
	if err != nil {
		return "", "", false
	}

	dir := filepath.Join(filepath.Dir(filepath.Dir(path)), "libexec")
	bin, lib = filepath.Join(dir, "msb"), filepath.Join(dir, "libkrunfw.so")

	if goos == "darwin" {
		lib = filepath.Join(dir, "libkrunfw.5.dylib")
	}

	return bin, lib, exists(bin) && exists(lib)
}

func exists(path string) bool {
	_, err := os.Stat(path)

	return err == nil
}

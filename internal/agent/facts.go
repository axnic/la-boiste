package agent

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/axnic/la-boiste/internal/exec"
)

// Facts are the local reads of the banner that are not checks: the work volume, the repositories under it, the load.
type Facts struct {
	Disk     *Disk  // the volume holding ~/work, nil when it cannot be read
	Repos    int    // .git entries up to repoDepth levels under ~/work
	Load     string // first three fields of /proc/loadavg, empty where it does not exist (macOS)
	GitUser  string // user.name of the agent's git config, empty when not set
	GitEmail string // user.email of the agent's git config, empty when not set
}

// Disk is a volume in KiB, as df -Pk reports it.
type Disk struct{ UsedKiB, AvailKiB, SizeKiB int64 }

// repoDepth is how many levels under ~/work the repositories are counted in.
const repoDepth = 3

// ReadFacts reads the facts of the agent-sandbox whose home is home. It never fails: a missing value is an empty one.
func ReadFacts(home string) Facts {
	f := Facts{Load: loadAvg()}

	if home != "" {
		work := filepath.Join(home, "work")

		f.Disk = disk(work)
		if f.Disk != nil {
			f.Repos = countRepos(work)
		}

		f.GitUser = gitValue(home, "user.name")
		f.GitEmail = gitValue(home, "user.email")
	}

	return f
}

// gitValue reads one value of the git config of the home, as git reads it for the agent (its XDG config, ~/.config/git).
// It is empty when the value is not set, or git cannot run.
func gitValue(home, key string) string {
	res, err := exec.Run(exec.Cmd{
		Name:    "git",
		Args:    []string{"config", "--get", key},
		Env:     []string{"HOME=" + home, "XDG_CONFIG_HOME=" + filepath.Join(home, ".config")},
		Timeout: 5 * time.Second,
	})
	if err != nil {
		return ""
	}

	return strings.TrimSpace(res.Stdout)
}

// disk reads the volume holding path, the figures of `df -Pk`. It is nil when path cannot be read.
func disk(path string) *Disk {
	var st syscall.Statfs_t
	if err := syscall.Statfs(path, &st); err != nil {
		return nil
	}

	bsize := int64(st.Bsize)

	return &Disk{
		UsedKiB:  blocksKiB(st.Blocks-st.Bfree, bsize),
		AvailKiB: blocksKiB(st.Bavail, bsize),
		SizeKiB:  blocksKiB(st.Blocks, bsize),
	}
}

// blocksKiB converts a count of blocks of bsize bytes to KiB. A filesystem's counts stay far below the int64 range.
func blocksKiB(blocks uint64, bsize int64) int64 {
	return int64(blocks) * bsize / 1024 //nolint:gosec // G115: the bound above
}

// countRepos counts the .git entries up to repoDepth levels under root, as `find -maxdepth 3 -name .git` does.
// Symlinks are not followed.
func countRepos(root string) int {
	n := 0
	_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil //nolint:nilerr // an unreadable entry is skipped and the count goes on
		}

		rel, _ := filepath.Rel(root, p)
		if rel == "." {
			return nil
		}

		depth := strings.Count(rel, string(filepath.Separator)) + 1
		if depth > repoDepth {
			if d.IsDir() {
				return fs.SkipDir
			}

			return nil
		}

		if d.Name() == ".git" {
			n++
		}

		return nil
	})

	return n
}

// loadAvg is the first three fields of /proc/loadavg, empty where it does not exist.
func loadAvg() string {
	raw, err := os.ReadFile("/proc/loadavg")
	if err != nil {
		return ""
	}

	fields := strings.Fields(string(raw))
	if len(fields) > 3 {
		fields = fields[:3]
	}

	return strings.Join(fields, " ")
}

package onboarding

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"la-boiste/internal/config/scaffold"
)

var folderStep = onboardStep{
	key: "folder", ask: "In which folder do I write Boistefile.cue? The name of the folder becomes the name of the sandbox. This is not the folder of your code: the code is cloned in the sandbox.",
	suggest: currentFolder,
	options: []string{"~/sandbox: a new folder"},
	hint:    "the path of a folder, new or not",
	set:     setFolder,
}

// currentFolder is the folder of the command. The home folder is not a good
// place for a Boistefile.
func currentFolder(context.Context, *onboarding) []string {
	dir, err := os.Getwd()
	if home, _ := os.UserHomeDir(); err != nil || dir == home {
		return nil
	}

	return []string{"'" + dir + "': the current folder"}
}

func setFolder(o *onboarding, v string) error {
	path, err := homePath(v)
	if err != nil {
		return err
	}

	o.folder, o.Name = path, scaffold.Name(filepath.Base(path))

	if o.host.Free(path) != nil {
		return fmt.Errorf("it has a Boistefile already. Give another folder, or run " + Command + " in this one to change the file")
	}

	return nil
}

// homePath is the absolute path of v. A shell does not expand the "~" of
// folder=~/x.
func homePath(v string) (string, error) {
	if v == "" {
		return "", fmt.Errorf("give a folder")
	}

	if rest, ok := strings.CutPrefix(v, "~/"); ok {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("find the home folder: %w", err)
		}

		v = filepath.Join(home, rest)
	}

	return filepath.Abs(v)
}

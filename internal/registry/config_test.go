package registry

import (
	"errors"
	"github.com/axnic/boiste/internal/i18n"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

// TestLoadWithoutFileIsEmpty: without config.json there are no registries, and Load writes nothing: the first Save does.
func TestLoadWithoutFileIsEmpty(t *testing.T) {
	conf := filepath.Join(t.TempDir(), "config.json")

	cfg, err := Load(i18n.Default(), conf)
	if err != nil {
		t.Fatal(err)
	}

	if len(cfg.Registries) != 0 {
		t.Fatalf("registries without config.json: %+v", cfg.Registries)
	}

	if _, err := os.Stat(conf); !errors.Is(err, fs.ErrNotExist) {
		t.Fatal("Load wrote config.json")
	}
}

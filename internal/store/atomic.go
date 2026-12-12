// Package store does the file I/O of the state directory: atomic writes, modes, JSON reads.
package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

// WriteAtomic replaces path with data at the given mode. The previous content, if any, is kept in path+".bak"
// (same mode). The parent directory must exist (see EnsureDir). On failure path keeps its old content.
func WriteAtomic(path string, data []byte, mode fs.FileMode) error {
	old, err := os.ReadFile(path)
	switch {
	case err == nil:
		if err := writeFile(path+".bak", old, mode); err != nil {
			return err
		}
	case !errors.Is(err, fs.ErrNotExist):
		return err
	}

	return writeFile(path, data, mode)
}

// WriteAtomicNoBak is WriteAtomic without the .bak copy. Use it for files that hold secrets: an old copy must not
// outlive the new content (a removed token would stay on disk).
func WriteAtomicNoBak(path string, data []byte, mode fs.FileMode) error {
	return writeFile(path, data, mode)
}

// EnsureDir creates path (and its parents) and sets its mode exactly, whatever the umask or an earlier mode.
func EnsureDir(path string, mode fs.FileMode) error {
	if err := os.MkdirAll(path, mode); err != nil {
		return err
	}

	return os.Chmod(path, mode)
}

// ReadJSON decodes the file at path into v. When the file is absent it returns found=false and leaves v
// untouched, so the caller pre-fills v with its fallback.
func ReadJSON(path string, v any) (found bool, err error) {
	b, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}

	if err != nil {
		return false, err
	}

	if err := json.Unmarshal(b, v); err != nil {
		return true, fmt.Errorf("%s: %w", path, err)
	}

	return true, nil
}

// writeFile writes data to a temp file beside path, fsyncs it, sets its mode, then renames it over path.
// The temp file is removed on any failure.
func writeFile(path string, data []byte, mode fs.FileMode) (err error) {
	f, err := os.CreateTemp(filepath.Dir(path), filepath.Base(path)+".*.tmp")
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			// Best effort: the write already failed, and the temp file must not outlive it.
			_ = f.Close()
			_ = os.Remove(f.Name())
		}
	}()

	if _, err = f.Write(data); err != nil {
		return err
	}

	if err = f.Chmod(mode); err != nil {
		return err
	}

	if err = f.Sync(); err != nil {
		return err
	}

	if err = f.Close(); err != nil {
		return err
	}

	return os.Rename(f.Name(), path)
}

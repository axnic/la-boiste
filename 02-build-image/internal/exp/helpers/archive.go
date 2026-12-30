// Package helpers holds what the experiments (and the approach packages'
// tests) share: reading an image archive and loading it into a micro-VM tool.
package helpers

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"strings"
)

// maxFile is the largest file whose content is kept in memory; bigger files
// are listed with nil content.
const maxFile = 4 << 20

// ImageConfig is the part of the image config the experiments check.
type ImageConfig struct {
	Cmd        []string `json:"Cmd"`
	Entrypoint []string `json:"Entrypoint"`
	Env        []string `json:"Env"`
	WorkingDir string   `json:"WorkingDir"`
}

// Layer is one filesystem layer, bottom first in Image.Layers.
type Layer struct {
	Name   string // path or blob name inside the archive
	DiffID string // hex sha256 of the uncompressed layer tar
	files  map[string][]byte
	wh     map[string]bool // paths deleted by this layer
}

// Paths returns the paths of the layer, without leading "./" or "/".
func (l Layer) Paths() []string {
	out := make([]string, 0, len(l.files))
	for p := range l.files {
		out = append(out, p)
	}
	return out
}

// Image is a docker or OCI archive read into memory.
type Image struct {
	Format string // "docker" or "oci"
	Layers []Layer
	Config ImageConfig
	// RawConfig is the image config JSON as stored in the archive.
	RawConfig []byte
}

// ReadArchive reads a docker-save or OCI-layout tar. The first image is read;
// for an index, the arm64 manifest when present, else the first. Layers may
// be plain or gzip (zstd is not supported). Memory use is the archive size,
// which is fine for the small images of these experiments.
func ReadArchive(file string) (*Image, error) {
	f, err := os.Open(file)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	entries := map[string][]byte{}
	tr := tar.NewReader(f)
	for {
		h, err := tr.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("read archive %s: %w", file, err)
		}
		if h.Typeflag != tar.TypeReg {
			continue
		}
		b, err := io.ReadAll(tr)
		if err != nil {
			return nil, err
		}
		entries[clean(h.Name)] = b
	}
	if m, ok := entries["manifest.json"]; ok {
		return readDocker(entries, m)
	}
	if idx, ok := entries["index.json"]; ok {
		return readOCI(entries, idx)
	}
	return nil, fmt.Errorf("%s: neither manifest.json (docker) nor index.json (OCI) found", file)
}

func clean(p string) string { return strings.TrimPrefix(path.Clean("/"+p), "/") }

func readDocker(entries map[string][]byte, manifest []byte) (*Image, error) {
	var ms []struct {
		Config string
		Layers []string
	}
	if err := json.Unmarshal(manifest, &ms); err != nil || len(ms) == 0 {
		return nil, fmt.Errorf("invalid manifest.json: %v", err)
	}
	img := &Image{Format: "docker"}
	img.RawConfig = entries[clean(ms[0].Config)]
	if err := readConfig(img.RawConfig, &img.Config); err != nil {
		return nil, err
	}
	for _, name := range ms[0].Layers {
		l, err := readLayer(name, entries[clean(name)])
		if err != nil {
			return nil, err
		}
		img.Layers = append(img.Layers, l)
	}
	return img, nil
}

type descriptor struct {
	MediaType string `json:"mediaType"`
	Digest    string `json:"digest"`
	Platform  *struct {
		Architecture string `json:"architecture"`
	} `json:"platform"`
}

func blob(entries map[string][]byte, digest string) []byte {
	return entries["blobs/"+strings.Replace(digest, ":", "/", 1)]
}

func readOCI(entries map[string][]byte, index []byte) (*Image, error) {
	cur := index
	for range 3 { // index -> (index ->) manifest
		var doc struct {
			Manifests []descriptor `json:"manifests"`
			Config    descriptor   `json:"config"`
			Layers    []descriptor `json:"layers"`
		}
		if err := json.Unmarshal(cur, &doc); err != nil {
			return nil, fmt.Errorf("invalid OCI json: %w", err)
		}
		if len(doc.Manifests) > 0 {
			pick := doc.Manifests[0]
			for _, m := range doc.Manifests {
				if m.Platform != nil && m.Platform.Architecture == "arm64" {
					pick = m
					break
				}
			}
			if cur = blob(entries, pick.Digest); cur == nil {
				return nil, fmt.Errorf("blob %s missing", pick.Digest)
			}
			continue
		}
		img := &Image{Format: "oci"}
		img.RawConfig = blob(entries, doc.Config.Digest)
		if err := readConfig(img.RawConfig, &img.Config); err != nil {
			return nil, err
		}
		for _, d := range doc.Layers {
			b := blob(entries, d.Digest)
			if b == nil {
				return nil, fmt.Errorf("layer blob %s missing", d.Digest)
			}
			l, err := readLayer(d.Digest, b)
			if err != nil {
				return nil, err
			}
			img.Layers = append(img.Layers, l)
		}
		return img, nil
	}
	return nil, errors.New("OCI index nested too deep")
}

func readConfig(b []byte, c *ImageConfig) error {
	if b == nil {
		return errors.New("image config missing in archive")
	}
	var doc struct {
		Config ImageConfig `json:"config"`
	}
	if err := json.Unmarshal(b, &doc); err != nil {
		return fmt.Errorf("invalid image config: %w", err)
	}
	*c = doc.Config
	return nil
}

func readLayer(name string, b []byte) (Layer, error) {
	if b == nil {
		return Layer{}, fmt.Errorf("layer %s missing in archive", name)
	}
	if len(b) > 2 && b[0] == 0x1f && b[1] == 0x8b {
		zr, err := gzip.NewReader(bytes.NewReader(b))
		if err != nil {
			return Layer{}, err
		}
		if b, err = io.ReadAll(zr); err != nil {
			return Layer{}, err
		}
	}
	sum := sha256.Sum256(b)
	l := Layer{Name: name, DiffID: hex.EncodeToString(sum[:]), files: map[string][]byte{}, wh: map[string]bool{}}
	tr := tar.NewReader(bytes.NewReader(b))
	for {
		h, err := tr.Next()
		if errors.Is(err, io.EOF) {
			return l, nil
		}
		if err != nil {
			return Layer{}, fmt.Errorf("layer %s: %w", name, err)
		}
		p := clean(h.Name)
		if base := path.Base(p); strings.HasPrefix(base, ".wh.") {
			l.wh[path.Join(path.Dir(p), strings.TrimPrefix(base, ".wh."))] = true
			continue
		}
		if h.Typeflag != tar.TypeReg {
			l.files[p] = nil
			continue
		}
		if h.Size > maxFile {
			l.files[p] = nil
			continue
		}
		if l.files[p], err = io.ReadAll(tr); err != nil {
			return Layer{}, err
		}
	}
}

// Find looks for name (with or without a leading "/") in the layers, top
// layer first, honoring whiteouts. It returns the index of the layer that
// holds the file and its content (nil for directories and large files).
func (i *Image) Find(name string) (layer int, data []byte, ok bool) {
	name = clean(name)
	for n := len(i.Layers) - 1; n >= 0; n-- {
		l := i.Layers[n]
		if d, found := l.files[name]; found {
			return n, d, true
		}
		for p := name; p != "." && p != "/"; p = path.Dir(p) {
			if l.wh[p] {
				return 0, nil, false
			}
		}
	}
	return 0, nil, false
}

// DiffIDs returns the layer diff IDs, bottom first. Equal lists mean equal
// filesystem content.
func (i *Image) DiffIDs() []string {
	out := make([]string, len(i.Layers))
	for n, l := range i.Layers {
		out[n] = l.DiffID
	}
	return out
}

// Package spec loads the image block of a CUE template: schema embedded,
// unify, validate concrete, decode.
package spec

import (
	_ "embed"
	"encoding/json"
	"fmt"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/cuecontext"
	"cuelang.org/go/cue/errors"
)

//go:embed schema.cue
var schema string

// Image is one of the two forms.
type Image struct {
	Dockerfile *Dockerfile `json:"dockerfile"`
	Managed    *Managed    `json:"-"`
}

type Dockerfile struct {
	Path string            `json:"path"`
	File string            `json:"file"`
	Args map[string]string `json:"args"`
}

// Spec is what can be installed and configured.
type Spec struct {
	Runtimes map[string]string  `json:"runtimes"`
	Tools    map[string]string  `json:"tools"`
	Packages map[string]string  `json:"packages"`
	Alias    map[string]string  `json:"alias"`
	Dotfiles map[string]Dotfile `json:"dotfiles"`
	Shell    string             `json:"shell"`
	Env      map[string]string  `json:"env"`
	Tasks    map[string]Task    `json:"tasks"`
	SSH      *struct {
		KnownHosts []string `json:"knownHosts"`
	} `json:"ssh"`
	Features map[string]any    `json:"features"`
	Harness  map[string]string `json:"harness"`
}

type Dotfile struct {
	Source string `json:"source"`
	Mode   string `json:"mode"`
}

type Task struct {
	Run         string `json:"run"`
	Description string `json:"description"`
}

type Secret struct {
	From struct {
		Env     string   `json:"env"`
		Command []string `json:"command"`
		Store   string   `json:"store"`
	} `json:"from"`
}

type Build struct {
	Network *struct {
		Allow map[string]bool `json:"allow"`
	} `json:"network"`
	Secrets map[string]Secret `json:"secrets"`
}

type Repo struct {
	URL string `json:"url"`
	Ref string `json:"ref"`
}

// Managed is the decoded managed form. Repo is nil when the spec is inline;
// then Spec is the whole image. With a repo, Spec is the override.
type Managed struct {
	Repo  *Repo
	Spec  Spec
	Build Build
}

// Parse compiles the schema with the sources (CUE text), validates and decodes.
func Parse(srcs ...string) (*Image, error) {
	ctx := cuecontext.New()
	v := ctx.CompileString(schema, cue.Filename("schema.cue"))
	for i, s := range srcs {
		v = v.Unify(ctx.CompileString(s, cue.Filename(fmt.Sprintf("src%d.cue", i))))
	}
	if err := v.Err(); err != nil {
		return nil, fmt.Errorf("cue: %s", errors.Details(err, nil))
	}
	img := v.LookupPath(cue.ParsePath("image"))
	if err := img.Validate(cue.Concrete(true)); err != nil {
		return nil, fmt.Errorf("cue: %s", errors.Details(err, nil))
	}
	var out Image
	if df := img.LookupPath(cue.ParsePath("dockerfile")); df.Exists() {
		if err := df.Decode(&out.Dockerfile); err != nil {
			return nil, err
		}
		return &out, nil
	}
	m := img.LookupPath(cue.ParsePath("managed"))
	raw, err := m.MarshalJSON()
	if err != nil {
		return nil, err
	}
	out.Managed, err = decodeManaged(raw)
	return &out, err
}

func decodeManaged(raw []byte) (*Managed, error) {
	var s string
	if json.Unmarshal(raw, &s) == nil {
		return &Managed{Repo: &Repo{URL: s}}, nil
	}
	var probe struct {
		URL      *string         `json:"url"`
		Repo     json.RawMessage `json:"repo"`
		Override *Spec           `json:"override"`
		Build    Build           `json:"build"`
	}
	if err := json.Unmarshal(raw, &probe); err != nil {
		return nil, err
	}
	m := &Managed{Build: probe.Build}
	switch {
	case probe.URL != nil: // {url, ref} short form
		m.Repo = &Repo{}
		return m, json.Unmarshal(raw, m.Repo)
	case probe.Repo != nil:
		m.Repo = &Repo{}
		if json.Unmarshal(probe.Repo, &m.Repo.URL) != nil {
			if err := json.Unmarshal(probe.Repo, m.Repo); err != nil {
				return nil, err
			}
		}
		if probe.Override != nil {
			m.Spec = *probe.Override
		}
		return m, nil
	}
	return m, json.Unmarshal(raw, &m.Spec)
}

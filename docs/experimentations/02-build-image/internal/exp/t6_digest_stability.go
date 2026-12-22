package exp

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"la-boiste/experimentations/buildimage/internal/builder"
	"la-boiste/experimentations/buildimage/internal/exp/helpers"
	experiment "la-boiste/experimentations/sdk"
)

// DigestStability is experimentation T6: two clean builds, same digest?
type DigestStability struct{ base }

var _ = experiment.Register(&DigestStability{base{Info: experiment.Info{
	ID: "T6", Name: "digest-stability", Domain: "build",
	Description: "Two clean builds of the same input give the same image digest.",
}}})

var _ experiment.Setuper = (*DigestStability)(nil)
var _ experiment.Teardowner = (*DigestStability)(nil)

// Run builds testdata/simple twice with NoCache, then compares the digests
// and, when they differ, the image configs field by field.
//
// PASS: same digest. PARTIAL: digests differ, the layers (diff_ids) are
// identical and only config fields differ (named in the reason). FAIL: the
// layers differ (non-reproducible layers).
func (x *DigestStability) Run(e *experiment.E) {
	if n, ok := builder.Current().(builder.Reproducible); ok {
		e.Log("reproducibility setting: %s", n.ReproducibleNote())
	}
	var r [2]builder.Result
	for i := range r {
		if e.Step(fmt.Sprintf("build-%d", i+1), func() (err error) {
			r[i], err = x.build(e, builder.Request{ContextDir: fixture("simple"), Tag: "lb-b-t6:latest", NoCache: true})
			return err
		}) != nil {
			return
		}
	}
	e.Log("digest1=%s digest2=%s", r[0].Digest, r[1].Digest)
	if r[0].Digest == r[1].Digest {
		e.Step("same-digest", func() error { return nil })
		return
	}
	layersDiffer, fields, err := diffImages(r[0].Tar, r[1].Tar)
	switch {
	case err != nil:
		e.Step("same-digest", func() error { return err })
	case layersDiffer:
		e.Step("same-digest", func() error {
			return fmt.Errorf("non-reproducible layers: digests %s vs %s, differing fields: %s", r[0].Digest, r[1].Digest, strings.Join(fields, ", "))
		})
	case len(fields) == 0:
		e.Partial("same-digest", fmt.Sprintf("digests differ (%s vs %s) but layers and config are identical: only the manifest or the archive differs", r[0].Digest, r[1].Digest))
	default:
		e.Partial("same-digest", fmt.Sprintf("digests differ (%s vs %s), layers identical; differing config fields: %s", r[0].Digest, r[1].Digest, strings.Join(fields, ", ")))
	}
}

// diffImages compares two archives. layersDiffer is true when the diff_ids
// differ; fields lists the config fields (flattened JSON paths such as
// "created" or "history[0].created") whose values differ.
func diffImages(a, b string) (layersDiffer bool, fields []string, err error) {
	ia, err := helpers.ReadArchive(a)
	if err != nil {
		return false, nil, err
	}
	ib, err := helpers.ReadArchive(b)
	if err != nil {
		return false, nil, err
	}
	layersDiffer = !slices.Equal(ia.DiffIDs(), ib.DiffIDs())
	fields, err = diffJSON(ia.RawConfig, ib.RawConfig)
	return layersDiffer, fields, err
}

// diffJSON returns the sorted flattened paths whose value differs.
func diffJSON(a, b []byte) ([]string, error) {
	fa, fb := map[string]string{}, map[string]string{}
	for _, c := range []struct {
		raw []byte
		out map[string]string
	}{{a, fa}, {b, fb}} {
		var v any
		if err := json.Unmarshal(c.raw, &v); err != nil {
			return nil, fmt.Errorf("invalid image config: %w", err)
		}
		flatten("", v, c.out)
	}
	var out []string
	for k, va := range fa {
		if vb, ok := fb[k]; !ok || va != vb {
			out = append(out, k)
		}
	}
	for k := range fb {
		if _, ok := fa[k]; !ok {
			out = append(out, k)
		}
	}
	slices.Sort(out)
	return out, nil
}

func flatten(prefix string, v any, out map[string]string) {
	switch t := v.(type) {
	case map[string]any:
		for k, x := range t {
			flatten(join(prefix, k), x, out)
		}
	case []any:
		for i, x := range t {
			flatten(fmt.Sprintf("%s[%d]", prefix, i), x, out)
		}
	default:
		out[prefix] = fmt.Sprint(t)
	}
}

func join(prefix, k string) string {
	if prefix == "" {
		return k
	}
	return prefix + "." + k
}

package gen

import (
	"strings"
	"testing"

	"la-boiste/experimentations/managedimage/internal/spec"
)

func TestGenerate(t *testing.T) {
	img, err := spec.Parse(`image: managed: {repo: "http://h/dots.git", override: {tools: jq: "1.6", packages: tree: "latest", env: A: "b"}, build: secrets: T: from: env: "X"}`)
	if err != nil {
		t.Fatal(err)
	}
	c, err := Generate(img.Managed, ".")
	if err != nil {
		t.Fatal(err)
	}
	df, lb := string(c["Dockerfile"]), string(c["lb.toml"])
	for _, w := range []string{"ADD --chown=agent:agent http://h/dots.git#main", "--mount=type=secret,id=T,env=T", "COPY --chown=agent:agent lb.toml"} {
		if !strings.Contains(df, w) {
			t.Errorf("Dockerfile lacks %q:\n%s", w, df)
		}
	}
	for _, w := range []string{"[tools]\n\"jq\" = \"1.6\"", "\"apk:tree\" = \"latest\"", "[env]\n\"A\" = \"b\""} {
		if !strings.Contains(lb, w) {
			t.Errorf("lb.toml lacks %q:\n%s", w, lb)
		}
	}
	if _, err := spec.Parse(`image: managed: {repo: "u", tools: jq: "1"}`); err == nil {
		t.Error("spec next to repo accepted")
	}
}

func TestHarness(t *testing.T) {
	img, err := spec.Parse(`image: managed: harness: {claude: "1.0.0", goose: "latest"}`)
	if err != nil {
		t.Fatal(err)
	}
	c, err := Generate(img.Managed, ".")
	if err != nil {
		t.Fatal(err)
	}
	df := string(c["Dockerfile"])
	t.Log(df)
	for _, w := range []string{"@anthropic-ai/claude-code@1.0.0", "releases/latest/download/goose-"} {
		if !strings.Contains(df, w) {
			t.Errorf("Dockerfile lacks %q", w)
		}
	}
	if strings.Contains(string(c["lb.toml"]), "claude") {
		t.Error("harness written to mise config")
	}
	if _, err := spec.Parse(`image: managed: harness: cursor: "latest"`); err == nil {
		t.Error("harness outside the catalog accepted")
	}
}

// TestInjection: a value with a line break or a space would add a Dockerfile
// instruction. The schema refuses it, and the generator refuses it again when
// the schema is bypassed.
func TestInjection(t *testing.T) {
	bad := "1.0\nRUN --mount=type=secret,id=T cat /run/secrets/T"
	for _, src := range []string{
		`image: managed: harness: claude: "1.0\nRUN id"`,
		`image: managed: harness: claude: "1.0 && id"`,
		`image: managed: "https://h/d.git\nRUN id"`,
		`image: managed: {url: "https://h/d.git", ref: "main id"}`,
		`image: managed: {tools: jq: "1", build: secrets: "A,env=B": from: env: "X"}`,
		`image: managed: ssh: knownHosts: ["h k\nRUN id"]`,
	} {
		if _, err := spec.Parse(src); err == nil {
			t.Errorf("schema accepted %q", src)
		}
	}
	// Control: the good forms load.
	for _, src := range []string{
		`image: managed: harness: {claude: "latest", goose: "v1.64.0", codex: "0.179.0-alpha.1"}`,
		`image: managed: {url: "https://h/d.git", ref: "v1.2/x"}`,
		`image: managed: {tools: jq: "1", build: secrets: GITHUB_TOKEN: from: env: "X"}`,
	} {
		if _, err := spec.Parse(src); err != nil {
			t.Errorf("schema refused %q: %v", src, err)
		}
	}
	for name, m := range map[string]*spec.Managed{
		"harness": {Spec: spec.Spec{Harness: map[string]string{"claude": bad}}},
		"repo":    {Repo: &spec.Repo{URL: "https://h/d.git\nRUN id"}},
		"ref":     {Repo: &spec.Repo{URL: "https://h/d.git", Ref: "main\nRUN id"}},
		"secret":  {Build: spec.Build{Secrets: map[string]spec.Secret{"A,env=B": {}}}},
	} {
		c, err := Generate(m, ".")
		if err == nil {
			t.Errorf("%s: generator accepted the value:\n%s", name, c["Dockerfile"])
		}
	}
	m := &spec.Managed{}
	m.Spec.SSH = &struct {
		KnownHosts []string `json:"knownHosts"`
	}{KnownHosts: []string{"h k\nRUN id"}}
	if _, err := Generate(m, "."); err == nil {
		t.Error("known host: generator accepted a line break")
	}
}

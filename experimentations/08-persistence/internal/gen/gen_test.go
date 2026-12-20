package gen

import (
	"strings"
	"testing"

	"la-boiste/experimentations/persistence/internal/spec"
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

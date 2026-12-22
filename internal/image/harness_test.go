package image

import (
	"fmt"
	"maps"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// TestHarnessCatalogMatchesSchema reads the #Harness enum of the schema.
func TestHarnessCatalogMatchesSchema(t *testing.T) {
	src, err := os.ReadFile("../config/schema.cue")
	if err != nil {
		t.Fatal(err)
	}

	line := regexp.MustCompile(`(?m)^#Harness:(.*)$`).FindSubmatch(src)
	if line == nil {
		t.Fatal("schema.cue: no #Harness line")
	}

	var schema []string
	for _, m := range regexp.MustCompile(`"([^"]+)"`).FindAllSubmatch(line[1], -1) {
		schema = append(schema, string(m[1]))
	}

	slices.Sort(schema)

	if got := slices.Sorted(maps.Keys(harnesses)); !slices.Equal(got, schema) {
		t.Errorf("catalog %v, schema %v", got, schema)
	}
}

func TestHarnessStepsGolden(t *testing.T) {
	var b strings.Builder

	harnessSteps(func(f string, a ...any) { fmt.Fprintf(&b, f+"\n", a...) }, slices.Collect(maps.Keys(harnesses)))

	const want = "RUN apk add --no-cache curl bzip2 nodejs-24 npm" +
		" && npm install -g --no-fund --no-audit --cache /tmp/lb-npm" +
		" --allow-scripts=@augmentcode/auggie,@anthropic-ai/claude-code,@openai/codex,@github/copilot,@google/gemini-cli,opencode-ai,@qwen-code/qwen-code" +
		" @augmentcode/auggie @anthropic-ai/claude-code @openai/codex @github/copilot @google/gemini-cli opencode-ai @qwen-code/qwen-code" +
		" && rm -rf /tmp/lb-npm" +
		" && mkdir -p /home/agent/.local/bin" +
		" && curl -fsSL https://github.com/block/goose/releases/latest/download/goose-aarch64-unknown-linux-gnu.tar.bz2" +
		" | tar -xj -C /home/agent/.local/bin && chown -R agent:agent /home/agent/.local\n"
	if got := b.String(); got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestHarnessStepsGooseOnly(t *testing.T) {
	var b strings.Builder

	harnessSteps(func(f string, a ...any) { fmt.Fprintf(&b, f+"\n", a...) }, []string{"goose"})

	if got := b.String(); strings.Contains(got, "npm") || !strings.HasPrefix(got, "RUN apk add --no-cache curl bzip2 && mkdir") {
		t.Errorf("got:\n%s", got)
	}
}

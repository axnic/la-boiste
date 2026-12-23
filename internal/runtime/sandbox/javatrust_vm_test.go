//go:build vm

package sandbox

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"la-boiste/internal/runtime/msb"
)

// TestVMJavaTrust checks that the "java-ca" provision step of the library lets Maven download from a
// closed network with the CA of msb, with no other step. LB_JAVA_IMAGE is a
// managed image with java and maven (lang.java.maven.#use); it is the only
// input, and the test is skipped without it.
//
//	LB_JAVA_IMAGE=lb-x-sandbox:hash go test -tags vm -run VMJavaTrust ./internal/runtime/sandbox
func TestVMJavaTrust(t *testing.T) {
	img := os.Getenv("LB_JAVA_IMAGE")
	if img == "" {
		t.Skip("LB_JAVA_IMAGE is not set")
	}

	ctx := context.Background()
	name := "vmtest-javatrust"
	msb.Remove(ctx, name) //nolint:errcheck // no sandbox is fine

	vm, err := msb.Create(ctx, name, msb.Config{
		Image: img, Replace: true,
		Network: &msb.Network{Allow: []string{"repo.maven.apache.org:443"}, TLS: &msb.TLS{}},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer msb.Remove(ctx, name) //nolint:errcheck // cleanup

	g := &Guest{VM: vm}
	script := "cd /tmp\nmvn -B -q -U dependency:get -Dartifact=junit:junit:4.13.2 -Dmaven.repo.local=/tmp/m2 >/tmp/mvn.log 2>&1\nls /tmp/m2/junit/junit\n"
	if err := g.WriteFile(ctx, "/tmp/mvn.sh", []byte(script)); err != nil {
		t.Fatal(err)
	}

	mvn := "su agent -c 'zsh -l /tmp/mvn.sh'"

	r, err := g.Exec(ctx, mvn, 10*time.Minute)
	if err != nil || strings.Contains(r.Out(), "4.13.2") {
		t.Fatalf("before the step, Maven must fail: %v %s", err, r.Out())
	}

	for range 2 { // twice: the step is idempotent
		if err := g.Sh(ctx, javaCAScript(t)); err != nil {
			t.Fatal(err)
		}
	}

	r, err = g.Exec(ctx, mvn, 10*time.Minute)
	if err != nil || !strings.Contains(r.Out(), "4.13.2") {
		t.Fatalf("after the step: %v %s", err, r.Out())
	}

	r, _ = g.Exec(ctx, `ls -l /home/agent/.local/share/mise/installs/java/*/lib/security/cacerts; keytool -list -cacerts -storepass changeit | grep -c lb-msb`, time.Minute)
	t.Log(r.Out())
}

// javaCAScript reads the script of the "java-ca" step in lang/java.cue.
func javaCAScript(t *testing.T) string {
	t.Helper()

	b, err := os.ReadFile("../../config/boiste/mise/lang/java.cue")
	if err != nil {
		t.Fatal(err)
	}

	_, rest, _ := strings.Cut(string(b), `run: #"""`)
	script, _, _ := strings.Cut(rest, `"""#`)

	return strings.ReplaceAll(script, "\n\t\t\t", "\n")
}

//go:build integration

package stack

import (
	"github.com/axnic/boiste/internal/i18n"
	"github.com/axnic/boiste/internal/mcp"
	"strings"
	"testing"

	"github.com/axnic/boiste/internal/exec"
)

// Build tag integration: the real thv in the real image. The throwaway image is used; the test skips when it is
// not local.
const validateTestImage = "boiste-spike-vmcp-p230"

func TestValidateRealContainer(t *testing.T) {
	bin, err := Locate()
	if err != nil {
		t.Skipf("docker absent : %v", err)
	}

	res, err := exec.Run(exec.Cmd{Name: bin, Args: []string{"image", "inspect", validateTestImage}, Timeout: probeTimeout})
	if err != nil || res.Code != 0 {
		t.Skipf("image %s absente localement (ou daemon docker injoignable) : test sauté", validateTestImage)
	}

	good, _, err := mcp.GenerateVMCP([]mcp.Entry{{Name: "time", URL: "http://host.docker.internal:18766/mcp", Type: "http"}})
	if err != nil {
		t.Fatal(err)
	}

	if err := ValidateVMCP(i18n.Default(), bin, validateTestImage, []byte(good)); err != nil {
		t.Fatalf("valid config refused: %v", err)
	}

	broken := strings.Replace(good, "groupRef: boiste", "", 1)

	err = ValidateVMCP(i18n.Default(), bin, validateTestImage, []byte(broken))
	if err == nil {
		t.Fatal("broken config accepted")
	}

	t.Logf("thv said: %v", err)

	if !strings.Contains(err.Error(), "group reference is required") {
		t.Errorf("err = %v, want the thv message about the missing groupRef", err)
	}
}

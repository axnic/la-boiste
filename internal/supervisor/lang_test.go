package supervisor_test

import (
	"os"
	"testing"

	"github.com/axnic/boiste/internal/i18n"
	"github.com/axnic/boiste/internal/i18n/i18ntest"
)

func TestMain(m *testing.M) {
	i18n.Init(i18ntest.Env)
	os.Exit(m.Run())
}

// Package i18ntest is the language of the tests: French, the language their expectations are written in. A test
// package sets it once in its TestMain, with i18n.Init(i18ntest.Env).
package i18ntest

// Env is the environment of the French tests: BOISTE_LANG=fr, nothing else.
func Env(name string) string {
	if name == "BOISTE_LANG" {
		return "fr"
	}

	return ""
}

//go:build !windows

package i18n

import (
	"os"
	"strings"
)

// systemLanguages is the language of $LANG, like "nl_NL.UTF-8".
func systemLanguages() []string {
	return []string{strings.ReplaceAll(os.Getenv("LANG"), "_", "-")}
}

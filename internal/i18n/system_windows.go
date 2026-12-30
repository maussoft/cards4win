package i18n

import "golang.org/x/sys/windows"

// systemLanguages are the display languages of the user, the first first.
func systemLanguages() []string {
	l, _ := windows.GetUserPreferredUILanguages(windows.MUI_LANGUAGE_NAME)
	return l
}

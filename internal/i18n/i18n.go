// Package i18n has the texts of cards4win in the language of the player.
// The English text is the key: T("&New Game") gives the text in the chosen
// language, or the English text when there is no translation. The
// translations are in lang/<code>.json, the same languages as on
// acecardgames.com. lang/en.json lists every text there is to translate:
// go test ./internal/i18n -update writes it from the code.
package i18n

import (
	"embed"
	"encoding/json"
	"fmt"
	"strings"
)

// Language is a language of the program, with its own name.
type Language struct {
	Code string // like "nl"
	Name string // like "Nederlands"
}

// Languages are the languages, in the order of the menu.
var Languages = []Language{
	{"en", "English"}, {"nl", "Nederlands"}, {"de", "Deutsch"}, {"fr", "Français"},
	{"es", "Español"}, {"it", "Italiano"}, {"pt", "Português"}, {"pl", "Polski"},
}

// File is what a lang/<code>.json holds.
type File struct {
	// Strings are the texts by their English text.
	Strings map[string]string `json:"strings"`
	// Dates are the names of the months as they are in a date, where
	// they differ from the names on their own (in Polish).
	Dates map[string]string `json:"dates,omitempty"`
	// Rules are the rules of the games by the name of the game, like
	// "klondike-3".
	Rules map[string]string `json:"rules"`
}

//go:embed lang/*.json
var files embed.FS

var (
	lang    = "en"
	current File
)

// Load reads the translations of a language.
func Load(code string) (File, error) {
	var f File
	data, err := files.ReadFile("lang/" + code + ".json")
	if err == nil {
		err = json.Unmarshal(data, &f)
	}
	return f, err
}

func known(code string) bool {
	for _, l := range Languages {
		if l.Code == code {
			return true
		}
	}
	return false
}

// Use sets the language: the one chosen, or with none chosen ("") the
// first language of Windows that the program has, or English.
func Use(choice string) {
	code := "en"
	if known(choice) {
		code = choice
	} else {
		for _, l := range systemLanguages() { // like "nl-NL"
			if c := strings.ToLower(strings.SplitN(l, "-", 2)[0]); known(c) {
				code = c
				break
			}
		}
	}
	lang, current = code, File{}
	if code != "en" {
		current, _ = Load(code)
	}
}

// Lang is the code of the language that is used.
func Lang() string { return lang }

// T gives a text in the language that is used. With values the text is a
// format of fmt, in which a translation can change the order of the
// values with %[2]s and the like.
func T(text string, values ...any) string {
	if s := current.Strings[text]; s != "" {
		text = s
	}
	if len(values) > 0 {
		return fmt.Sprintf(text, values...)
	}
	return text
}

// DateMonth gives the name of a month, in English like "January", as it
// is in a date.
func DateMonth(month string) string {
	if s := current.Dates[month]; s != "" {
		return s
	}
	return T(month)
}

// Rules gives the rules of a game by its name, or the English rules when
// they are not translated.
func Rules(name, english string) string {
	if s := current.Rules[name]; s != "" {
		return s
	}
	return english
}

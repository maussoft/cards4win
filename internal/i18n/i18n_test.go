package i18n

import (
	"encoding/json"
	"flag"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/maussoft/cards4win/internal/solitaire"
)

var update = flag.Bool("update", false, "write lang/en.json from the code")

// texts are the texts to translate: the first argument of every call of
// i18n.T (also as t) in the user interface, the games and their families,
// and what the games say when a click does nothing.
func texts(t *testing.T) []string {
	var list []string
	add := func(s string) {
		if !slices.Contains(list, s) {
			list = append(list, s)
		}
	}
	files, _ := filepath.Glob("../ui/*.go")
	fset := token.NewFileSet()
	for _, name := range files {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, name, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(f, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok || len(call.Args) == 0 {
				return true
			}
			switch fn := call.Fun.(type) {
			case *ast.SelectorExpr:
				if x, ok := fn.X.(*ast.Ident); !ok || x.Name != "i18n" || fn.Sel.Name != "T" {
					return true
				}
			case *ast.Ident:
				if fn.Name != "t" {
					return true
				}
			default:
				return true
			}
			// A text, or one of a list of texts: T([]string{...}[i]).
			ast.Inspect(call.Args[0], func(n ast.Node) bool {
				if _, ok := n.(*ast.CallExpr); ok {
					return false
				}
				if lit, ok := n.(*ast.BasicLit); ok && lit.Kind == token.STRING {
					if s, err := strconv.Unquote(lit.Value); err == nil {
						add(s)
					}
				}
				return true
			})
			return true
		})
	}
	for _, v := range solitaire.Variants {
		add(v.Title)
	}
	for _, g := range solitaire.Groups {
		add(g)
	}
	for _, d := range solitaire.Difficulties {
		add(d)
	}
	sources, _ := filepath.Glob("../solitaire/*.go")
	refused := regexp.MustCompile(`refused: func[^}]*?return "([^"]+)"`)
	for _, name := range sources {
		if data, err := os.ReadFile(name); err == nil && !strings.HasSuffix(name, "_test.go") {
			for _, m := range refused.FindAllStringSubmatch(string(data), -1) {
				add(m[1])
			}
		}
	}
	return list
}

func english(t *testing.T) File {
	f := File{Strings: map[string]string{}, Rules: map[string]string{}}
	for _, s := range texts(t) {
		f.Strings[s] = s
	}
	for _, v := range solitaire.Variants {
		f.Rules[v.Name] = v.Rules
	}
	return f
}

// TestEnglish checks that lang/en.json lists every text of the code.
func TestEnglish(t *testing.T) {
	want := english(t)
	if *update {
		data, _ := json.MarshalIndent(want, "", "  ")
		if err := os.WriteFile("lang/en.json", append(data, '\n'), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	got, err := Load("en")
	if err != nil {
		t.Fatal(err)
	}
	for s := range want.Strings {
		if _, ok := got.Strings[s]; !ok {
			t.Errorf("lang/en.json misses %q: run go test ./internal/i18n -update", s)
		}
	}
	for s := range got.Strings {
		if _, ok := want.Strings[s]; !ok {
			t.Errorf("lang/en.json has %q, which the code does not use: run go test ./internal/i18n -update", s)
		}
	}
}

var verb = regexp.MustCompile(`%(\[\d\])?[a-z]`)

// verbs are the values that a format uses, in the order of the values.
func verbs(s string) []string {
	var out []string
	next := 1
	for _, m := range verb.FindAllStringSubmatch(strings.ReplaceAll(s, "%%", ""), -1) {
		n := next
		if m[1] != "" {
			n, _ = strconv.Atoi(m[1][1 : len(m[1])-1])
		}
		out = append(out, strconv.Itoa(n)+m[0][len(m[0])-1:])
		next = n + 1
	}
	slices.Sort(out)
	return out
}

// TestTranslations checks that every language translates every text and
// every game, with the same values in a format.
func TestTranslations(t *testing.T) {
	en := english(t)
	for _, l := range Languages[1:] {
		f, err := Load(l.Code)
		if err != nil {
			t.Errorf("%s: %v", l.Code, err)
			continue
		}
		for s := range en.Strings {
			tr := f.Strings[s]
			switch {
			case tr == "":
				t.Errorf("%s: no translation of %q", l.Code, s)
			case strings.Contains(s, "%") && !slices.Equal(verbs(s), verbs(tr)):
				t.Errorf("%s: %q has other values than %q", l.Code, tr, s)
			case strings.Contains(s, "&") != strings.Contains(tr, "&") && !strings.HasPrefix(s, "©"):
				t.Errorf("%s: %q and %q differ in the key of the menu (&)", l.Code, tr, s)
			}
		}
		for s := range f.Strings {
			if _, ok := en.Strings[s]; !ok {
				t.Errorf("%s: %q is not used", l.Code, s)
			}
		}
		for name := range en.Rules {
			if f.Rules[name] == "" {
				t.Errorf("%s: no rules of %s", l.Code, name)
			}
		}
	}
}

func TestUse(t *testing.T) {
	defer Use("en")
	Use("nl")
	if Lang() != "nl" || T("&New Game") == "&New Game" {
		t.Errorf("Dutch is not used: %s, %q", Lang(), T("&New Game"))
	}
	Use("xx")
	if Lang() == "xx" {
		t.Error("an unknown language is used")
	}
	Use("en")
	if got := T("Game %d", 7); got != "Game 7" {
		t.Errorf("T = %q", got)
	}
}

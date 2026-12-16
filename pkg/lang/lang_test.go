package lang_test

import (
	"strings"
	"testing"

	"github.com/Olian04/webui/pkg/lang"
)

func TestByNameFindsEveryLanguageByItsCanonicalNameInAnyCase(t *testing.T) {
	t.Parallel()

	for l := lang.Language(0); l.Valid(); l++ {
		for _, name := range []string{l.String(), strings.ToUpper(l.String())} {
			got, ok := lang.ByName(name)
			if !ok || got != l {
				t.Errorf("ByName(%q) = %v, %v; want %v, true", name, got, ok, l)
			}
		}
	}
}

func TestByNameFindsTheNamesPeopleWrite(t *testing.T) {
	t.Parallel()

	for name, want := range map[string]lang.Language{
		"go": lang.Go, "Golang": lang.Go, "js": lang.JavaScript, "JS": lang.JavaScript, "yml": lang.YAML, "sh": lang.Shell, "ts": lang.TypeScript,
		"toml": lang.TOML, "diff": lang.Diff, "makefile": lang.Makefile, "c#": lang.CSharp, "c++": lang.CPP, "text": lang.PlainText, "hcl": lang.HCL,
	} {
		if got, ok := lang.ByName(name); !ok || got != want {
			t.Errorf("ByName(%q) = %v, %v; want %v", name, got, ok, want)
		}
	}
}

func TestByNameFindsNothingForANameThatIsNoLanguage(t *testing.T) {
	t.Parallel()

	for _, name := range []string{"", "klingon", "go ", "language(3)"} {
		if got, ok := lang.ByName(name); ok || got != lang.PlainText {
			t.Errorf("ByName(%q) = %v, %v; want plain text and false", name, got, ok)
		}
	}
}

func TestALanguageThatIsNotOneHasANameThatSaysSo(t *testing.T) {
	t.Parallel()

	if lang.Language(9999).Valid() || lang.Language(9999).String() != "Language(9999)" {
		t.Errorf("Language(9999) is %q, valid %v", lang.Language(9999), lang.Language(9999).Valid())
	}
	if lang.PlainText != 0 || lang.PlainText.String() != "plaintext" {
		t.Errorf("the zero language is %q", lang.PlainText)
	}
}

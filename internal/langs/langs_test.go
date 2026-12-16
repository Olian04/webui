package langs_test

import (
	"testing"

	"github.com/Olian04/webui/internal/langs"
	"github.com/Olian04/webui/pkg/lang"
)

func TestEveryLanguageIsKnownToAtLeastOneHighlighter(t *testing.T) {
	t.Parallel()

	var both, editorOnly, serverOnly int
	for l := lang.Language(0); l.Valid(); l++ {
		_, editor := langs.MonacoID(l)
		_, server := langs.ChromaName(l)
		switch {
		case editor && server:
			both++
		case editor:
			editorOnly++
		case server:
			serverOnly++
		default:
			t.Errorf("%v is known to neither highlighter", l)
		}
	}
	if both < 50 || editorOnly == 0 || serverOnly < 100 {
		t.Errorf("both %d, editor only %d, server only %d: the join of the two is not what it was", both, editorOnly, serverOnly)
	}
}

func TestPlainTextIsInBothAndAnInvalidNumberIsInNeither(t *testing.T) {
	t.Parallel()

	if id, ok := langs.MonacoID(lang.PlainText); !ok || id != "plaintext" {
		t.Errorf("the editor's plain text is %q, %v", id, ok)
	}
	if _, ok := langs.ChromaName(lang.PlainText); !ok {
		t.Error("the server has no plain text")
	}
	if _, ok := langs.MonacoID(lang.Language(9999)); ok {
		t.Error("the editor knows language 9999")
	}
	if _, ok := langs.ChromaName(lang.Language(9999)); ok {
		t.Error("the server knows language 9999")
	}
	if id, _ := langs.MonacoID(lang.Awk); id != "" {
		t.Errorf("the editor has an id for awk, %q", id)
	}
	if name, _ := langs.ChromaName(lang.Less); name != "" {
		t.Errorf("the server has a lexer for less, %q", name)
	}
}

func TestTheGrammarsOfOurOwnAreJoinedToChromasLexers(t *testing.T) {
	t.Parallel()

	for l, want := range map[lang.Language][2]string{
		lang.TOML:     {"toml", "TOML"},
		lang.Diff:     {"diff", "Diff"},
		lang.Makefile: {"makefile", "Makefile"},
		lang.Nginx:    {"nginx", "Nginx configuration file"},
		lang.HTTP:     {"http", "HTTP"},
		lang.TeX:      {"tex", "TeX"},
		lang.Haskell:  {"haskell", "Haskell"},
	} {
		id, _ := langs.MonacoID(l)
		name, _ := langs.ChromaName(l)
		if id != want[0] || name != want[1] {
			t.Errorf("%v is %q in the editor and %q on the server, want %q and %q", l, id, name, want[0], want[1])
		}
		if langs.Approximated(l) {
			t.Errorf("%v has a grammar of its own and is called an approximation", l)
		}
	}
}

func TestAnApproximationIsHighlightedWithItsRelativesGrammarAndSaysSo(t *testing.T) {
	t.Parallel()

	for l, want := range map[lang.Language]string{
		lang.Terraform: "hcl", lang.Python2: "python", lang.SYSTEMD: "ini", lang.Properties: "ini",
		lang.Vue: "html", lang.BashSession: "shell",
	} {
		if id, ok := langs.MonacoID(l); !ok || id != want {
			t.Errorf("%v is edited as %q, %v, want %q", l, id, ok, want)
		}
		if !langs.Approximated(l) {
			t.Errorf("%v is not called an approximation", l)
		}
	}
	for _, l := range []lang.Language{lang.Go, lang.HCL, lang.Awk, lang.PlainText, lang.Language(9999)} {
		if langs.Approximated(l) {
			t.Errorf("%v is called an approximation", l)
		}
	}
}

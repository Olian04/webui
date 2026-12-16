package langs_test

import (
	"os"
	"strings"
	"testing"

	"github.com/Olian04/webui/internal/langs"
	"github.com/Olian04/webui/pkg/lang"
)

func TestEveryLanguageIsKnownToAtLeastOneHighlighterAndTheGapIsWhatWasDecided(t *testing.T) {
	t.Parallel()

	var total, both, editorApprox, serverApprox, editorOnly, serverOnly int
	for l := lang.Language(0); l.Valid(); l++ {
		total++
		_, editor := langs.MonacoID(l)
		_, server := langs.ChromaName(l)
		ea, sa := langs.ApproximatedInEditor(l), langs.ApproximatedOnServer(l)
		switch {
		case ea && sa:
			t.Errorf("%v is approximated on both sides", l)
		case ea:
			editorApprox++
		case sa:
			serverApprox++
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
	// 66 languages have a grammar and a lexer of their own; 71 chroma-only ones are edited as a relative, and 18 Monaco-only ones are coloured as one; 8 and 94 are refused by the
	// highlighter that lacks them. The 66 chroma lexers that have no constant are not here.
	for name, got := range map[string][2]int{"both": {both, 66}, "editor approximated": {editorApprox, 71}, "server approximated": {serverApprox, 18}, "editor only": {editorOnly, 8}, "server only": {serverOnly, 94}, "total": {total, 257}} {
		if got[0] != got[1] {
			t.Errorf("%s: %d languages, want %d: the gap is not what was decided (see the design decisions)", name, got[0], got[1])
		}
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
	if name, _ := langs.ChromaName(lang.Redis); name != "" {
		t.Errorf("the server has a lexer for redis, %q", name)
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
		if langs.ApproximatedInEditor(l) {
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
		if !langs.ApproximatedInEditor(l) {
			t.Errorf("%v is not called an approximation", l)
		}
	}
	for _, l := range []lang.Language{lang.Go, lang.HCL, lang.Awk, lang.PlainText, lang.Language(9999)} {
		if langs.ApproximatedInEditor(l) {
			t.Errorf("%v is called an approximation", l)
		}
	}
}

func TestAMonacoOnlyLanguageIsColouredByTheServerAsItsRelativeAndSaysSo(t *testing.T) {
	t.Parallel()

	for l, want := range map[lang.Language]string{lang.Less: "CSS", lang.QSharp: "C#", lang.MDX: "markdown", lang.Razor: "HTML"} {
		if name, ok := langs.ChromaName(l); !ok || name != want {
			t.Errorf("%v is coloured as %q, %v, want %q", l, name, ok, want)
		}
		if !langs.ApproximatedOnServer(l) {
			t.Errorf("%v is not called an approximation on the server", l)
		}
		if id, ok := langs.MonacoID(l); !ok || langs.ApproximatedInEditor(l) {
			t.Errorf("%v is the editor's own language %q, %v", l, id, ok)
		}
	}
	for _, l := range []lang.Language{lang.Aes, lang.CSP, lang.Cypher, lang.ECL, lang.Flow9, lang.Lexon, lang.PLA, lang.Redis} {
		if _, ok := langs.ChromaName(l); ok {
			t.Errorf("%v is coloured by the server, and has no honest relative", l)
		}
	}
}

func TestMoreApproximationsAreHighlightedAsTheirRelatives(t *testing.T) {
	t.Parallel()

	for l, want := range map[lang.Language]string{lang.Elm: "haskell", lang.ERB: "html", lang.Sass: "scss", lang.OCaml: "fsharp", lang.Fish: "shell", lang.Thrift: "proto", lang.Caddyfile: "nginx"} {
		if id, ok := langs.MonacoID(l); !ok || id != want || !langs.ApproximatedInEditor(l) {
			t.Errorf("%v is edited as %q, %v, want %q as an approximation", l, id, ok, want)
		}
	}
}

func TestEveryApproximationIsNotedWhereItIsDeclared(t *testing.T) {
	t.Parallel()

	for _, c := range []struct {
		file, mark string
		want       int
	}{
		{"../../pkg/lang/lang_gen.go", "// the editor highlights it as ", 71},
		{"../../pkg/lang/lang_gen.go", "// the server colours it as ", 18},
		{"langs_gen.go", " is edited as ", 71},
		{"langs_gen.go", " is coloured as ", 18},
	} {
		src, err := os.ReadFile(c.file)
		if err != nil {
			t.Fatal(err)
		}
		if n := strings.Count(string(src), c.mark); n != c.want {
			t.Errorf("%s has %d notes %q, want %d, one for each approximation", c.file, n, c.mark, c.want)
		}
	}
}

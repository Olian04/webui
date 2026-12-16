package highlight_test

import (
	"html"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/Olian04/webui/internal/highlight"
	"github.com/Olian04/webui/internal/langs"
	"github.com/Olian04/webui/pkg/lang"
)

var tags = regexp.MustCompile(`<[^>]*>`)

func text(s string) string { return html.UnescapeString(tags.ReplaceAllString(s, "")) }

func TestColouredCodeReadsAsTheCodeItWas(t *testing.T) {
	t.Parallel()

	for l, code := range map[lang.Language]string{
		lang.Go:   "package main\n\nfunc main() {\n\tprintln(\"a < b && c\") // <script>\n}\n",
		lang.JSON: "{\n  \"a\": [1, 2.5, true, null],\n  \"b\": \"x\"\n}\n",
		lang.SQL:  "SELECT a, count(*) FROM t WHERE b = 'x' GROUP BY a;",
	} {
		out, ok := highlight.Colour(highlight.ForLanguage(l), code)
		if !ok {
			t.Fatalf("%v is not coloured", l)
		}
		if got := text(out); got != code {
			t.Errorf("%v: the coloured code reads\n%q\nwant\n%q", l, got, code)
		}
		if !strings.Contains(out, "<span class=") {
			t.Errorf("%v has no element", l)
		}
	}
}

func TestMarkupInTheCodeIsText(t *testing.T) {
	t.Parallel()

	out, _ := highlight.Colour(highlight.ForLanguage(lang.JavaScript), `const a = "<img src=x onerror=alert(1)>"; // <script>`)
	if strings.Contains(out, "<img") || strings.Contains(out, "<script") {
		t.Errorf("markup got through: %s", out)
	}
}

func TestATokenThatHasNoColourIsNotAnElementAndTheTextAroundItIsOneRun(t *testing.T) {
	t.Parallel()

	out, _ := highlight.Colour(highlight.ForLanguage(lang.Go), "a := f(b, c)")
	if strings.Contains(out, `class="p"`) || strings.Contains(out, `class="n"`) || strings.Contains(out, `class="o"`) || strings.Contains(out, `class="w"`) {
		t.Errorf("an element for a token with no colour: %s", out)
	}
}

func TestEveryLexerTheTablesNameIsChromas(t *testing.T) {
	t.Parallel()

	for l := lang.Language(0); l.Valid(); l++ {
		if name, ok := langs.ChromaName(l); ok && highlight.ForLanguage(l) == nil {
			t.Errorf("%v has the lexer %q, which chroma does not have", l, name)
		}
	}
}

func TestNoLexerAndAnUnknownNameAreNotColoured(t *testing.T) {
	t.Parallel()

	if _, ok := highlight.Colour(nil, "x"); ok {
		t.Error("coloured with no lexer")
	}
	if highlight.ForName("nosuchlanguage") != nil || highlight.ForLanguage(lang.Redis) != nil {
		t.Error("a lexer for what has none")
	}
	if highlight.ForName("brainfuck") == nil || highlight.ForName("golang") == nil {
		t.Error("no lexer for a name chroma or package lang has")
	}
}

// The classes that are written are the classes that the stylesheet has a rule for, and the other way round: a class here that has no rule is a colour that is not drawn, and a rule
// of a class that is never written is a rule that is dead.
func TestTheClassesThatAreWrittenAreTheClassesTheStylesheetColours(t *testing.T) {
	t.Parallel()

	css, err := os.ReadFile("../render/assets/css/app.css")
	if err != nil {
		t.Fatal(err)
	}
	have := map[string]bool{}
	for _, m := range regexp.MustCompile(`(?m)^:is\(\.md-code pre, \.hl\) ([^{]*)\{`).FindAllStringSubmatch(string(css), -1) {
		for _, c := range regexp.MustCompile(`\.([a-z0-9]+)`).FindAllStringSubmatch(m[1], -1) {
			have[c[1]] = true
		}
	}
	want := map[string]bool{}
	for _, c := range highlight.Ruled() {
		want[c] = true
	}
	for c := range want {
		if !have[c] {
			t.Errorf("class %q is written and the stylesheet has no rule for it", c)
		}
	}
	for c := range have {
		if !want[c] {
			t.Errorf("the stylesheet has a rule for class %q, which is never written", c)
		}
	}
}

func BenchmarkThreeHundredCells(b *testing.B) {
	cells := map[string]string{
		"bash": "systemctl restart collector --now && journalctl -u collector -n 50",
		"json": "{\"kind\": \"timeout\", \"age\": 12, \"detail\": [\"a\", \"b\"], \"ok\": true}",
		"sql":  "SELECT device, count(*) FROM events WHERE kind = 'timeout' GROUP BY device ORDER BY 2 DESC",
	}
	langs := map[string]lang.Language{"bash": lang.Shell, "json": lang.JSON, "sql": lang.SQL}
	for name, code := range cells {
		lexer := highlight.ForLanguage(langs[name])
		b.Run(name, func(b *testing.B) {
			size := 0
			for range b.N {
				size = 0
				for range 300 {
					out, _ := highlight.Colour(lexer, code)
					size += len(out)
				}
			}
			b.ReportMetric(float64(size), "html-bytes/300")
		})
	}
}

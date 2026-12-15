package markdown

import (
	"strings"
	"sync"

	"github.com/alecthomas/chroma/v2"
	chtml "github.com/alecthomas/chroma/v2/formatters/html"
	"github.com/alecthomas/chroma/v2/lexers"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/util"
)

// lexerByName finds a lexer by its name or an alias, ignoring case, and by nothing else. Chroma's own Get falls back, for a name it does not know, to matching the name as
// a file name against every lexer, which took 8 ms for each such fence; this is a map lookup.
var lexerByName = sync.OnceValue(func() map[string]chroma.Lexer {
	m := map[string]chroma.Lexer{}
	for _, l := range lexers.GlobalLexerRegistry.Lexers {
		c := l.Config()
		for _, name := range append([]string{c.Name}, c.Aliases...) {
			if _, taken := m[strings.ToLower(name)]; !taken {
				m[strings.ToLower(name)] = l
			}
		}
	}
	return m
})

// tokenClasses writes only the class of each token: the colours are the stylesheet's, so that a theme change needs no markup, and so no chroma style is linked.
var (
	tokenClasses = chtml.New(chtml.WithClasses(true), chtml.PreventSurroundingPre(true))
	noStyle      = chroma.MustNewStyle("webui", chroma.StyleEntries{})
)

// codeRenderer draws a fenced code block that names a language chroma knows with an element for each token, on the server, so that the colour is in the first paint and needs no
// script. Any other block is drawn as goldmark draws it, as plain text.
type codeRenderer struct{}

func (codeRenderer) RegisterFuncs(reg renderer.NodeRendererFuncRegisterer) {
	reg.Register(ast.KindFencedCodeBlock, drawFence)
}

func drawFence(w util.BufWriter, src []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
	if !entering {
		return ast.WalkContinue, nil
	}
	block := n.(*ast.FencedCodeBlock)
	var code strings.Builder
	for i := range block.Lines().Len() {
		line := block.Lines().At(i)
		code.Write(line.Value(src))
	}
	lang := string(block.Language(src))
	_, _ = w.WriteString("<pre><code")
	if lang != "" {
		_, _ = w.WriteString(` class="language-`)
		_, _ = w.Write(util.EscapeHTML([]byte(lang)))
		_, _ = w.WriteString(`"`)
	}
	_, _ = w.WriteString(">")
	if !colour(w, lang, code.String()) {
		_, _ = w.Write(util.EscapeHTML([]byte(code.String())))
	}
	_, _ = w.WriteString("</code></pre>\n")
	return ast.WalkSkipChildren, nil
}

// colour writes code as the elements of its tokens, and says whether it did: it does not for a language chroma has no lexer for, and for a text it cannot read.
func colour(w util.BufWriter, lang, code string) bool {
	lexer := lexerByName()[strings.ToLower(lang)]
	if lexer == nil {
		return false
	}
	it, err := lexer.Tokenise(nil, code)
	if err != nil {
		return false
	}
	var out strings.Builder
	if err := tokenClasses.Format(&out, noStyle, plainSpace(it)); err != nil {
		return false
	}
	_, _ = w.WriteString(out.String())
	return true
}

// plainSpace gives whitespace no element of its own, which chroma gives it, and which made a block two and a half times its size.
func plainSpace(it chroma.Iterator) chroma.Iterator {
	return func() chroma.Token {
		t := it()
		if t.Type == chroma.TextWhitespace {
			t.Type = chroma.Text
		}
		return t
	}
}

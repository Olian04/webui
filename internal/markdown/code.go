package markdown

import (
	"strings"
	"sync"

	"github.com/Olian04/webui/internal/langs"
	"github.com/Olian04/webui/pkg/lang"
	"github.com/alecthomas/chroma/v2"
	chtml "github.com/alecthomas/chroma/v2/formatters/html"
	"github.com/alecthomas/chroma/v2/lexers"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/util"
)

// lexerNamed finds chroma's lexer by the name chroma gives it, and by nothing else: chroma's own Get falls back, for a name it does not know, to matching the name as a file name
// against every lexer, which took 8 ms for each such fence. What a fence calls its language is found by lang.ByName, which does not.
var lexerNamed = sync.OnceValue(func() map[string]chroma.Lexer {
	m := map[string]chroma.Lexer{}
	for _, l := range lexers.GlobalLexerRegistry.Lexers {
		m[l.Config().Name] = l
	}
	return m
})

// lexerCalled finds chroma's lexer by any of the names and aliases that chroma gives it, in lower case, and by nothing else (never by file name, as above). It is for the languages that
// have no constant in package lang, which are not worth one (Brainfuck, HolyC, Z80 assembly...) and are still coloured when a fence names them.
var lexerCalled = sync.OnceValue(func() map[string]chroma.Lexer {
	m := map[string]chroma.Lexer{}
	for _, l := range lexers.GlobalLexerRegistry.Lexers {
		c := l.Config()
		for _, n := range append([]string{c.Name}, c.Aliases...) {
			if _, taken := m[strings.ToLower(n)]; !taken {
				m[strings.ToLower(n)] = l
			}
		}
	}
	return m
})

// lexerOf is the lexer for what a fence calls its language, or nil when the language is not one the server colours, or is not one at all.
func lexerOf(name string) chroma.Lexer {
	l, ok := lang.ByName(name)
	if !ok {
		return lexerCalled()[strings.ToLower(name)]
	}
	chromaName, ok := langs.ChromaName(l)
	if !ok {
		return nil
	}
	return lexerNamed()[chromaName]
}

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
	name := string(block.Language(src))
	_, _ = w.WriteString("<pre><code")
	if name != "" {
		_, _ = w.WriteString(` class="language-`)
		_, _ = w.Write(util.EscapeHTML([]byte(name)))
		_, _ = w.WriteString(`"`)
	}
	_, _ = w.WriteString(">")
	if !colour(w, name, code.String()) {
		_, _ = w.Write(util.EscapeHTML([]byte(code.String())))
	}
	_, _ = w.WriteString("</code></pre>\n")
	return ast.WalkSkipChildren, nil
}

// colour writes code as the elements of its tokens, and says whether it did: it does not for a language chroma has no lexer for, and for a text it cannot read.
func colour(w util.BufWriter, name, code string) bool {
	lexer := lexerOf(name)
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

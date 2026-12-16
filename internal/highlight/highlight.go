// Package highlight colours code on the server, as the elements of its tokens, for a Markdown code block and for a Code accessor. It is the one place that knows chroma: which lexer a
// language or a name has, and what is written for a token.
//
// Only the class of each token is written (the colours are the stylesheet's, so a theme change needs no markup), and only for a token whose class the stylesheet has a colour for: the
// rest is plain text, and the plain text around a coloured token is one run, so a cell is not a span for every bracket and space. That is most of what a coloured block weighs.
package highlight

import (
	"strings"
	"sync"

	"github.com/Olian04/webui/internal/langs"
	"github.com/Olian04/webui/pkg/lang"
	"github.com/alecthomas/chroma/v2"
	chtml "github.com/alecthomas/chroma/v2/formatters/html"
	"github.com/alecthomas/chroma/v2/lexers"
)

// ruled are the classes that the stylesheet colours (internal/render/assets/css/app.css, the token rules under .hl and .md-code pre); a test fails when they differ. A token of any other
// class is written as text.
var ruled = map[string]bool{}

func init() {
	for _, c := range strings.Fields("k kc kd kn kp kr nb bp ow kt nc nn ne no nf fm nt na s sa sb sc dl sd s2 se sh si sx s1 ss gd sr m mb mf mh mi il mo gi c ch cm c1 cs cp cpf gh gu gs ge") {
		ruled[c] = true
	}
}

// Ruled is the classes that the stylesheet must have a colour or a style for, for the test that compares them.
func Ruled() []string {
	var out []string
	for c := range ruled {
		out = append(out, c)
	}
	return out
}

var (
	tokenClasses = chtml.New(chtml.WithClasses(true), chtml.PreventSurroundingPre(true))
	noStyle      = chroma.MustNewStyle("webui", chroma.StyleEntries{})
)

// lexerNamed finds chroma's lexer by the name chroma gives it, and by nothing else: chroma's own Get falls back, for a name it does not know, to matching the name as a file name
// against every lexer, which took 8 ms for each such fence.
var lexerNamed = sync.OnceValue(func() map[string]chroma.Lexer {
	m := map[string]chroma.Lexer{}
	for _, l := range lexers.GlobalLexerRegistry.Lexers {
		m[l.Config().Name] = l
	}
	return m
})

// lexerCalled finds chroma's lexer by any of the names and aliases that chroma gives it, in lower case, and by nothing else (never by file name, as above). It is for the languages that
// have no constant in package lang, which are not worth one and are still coloured when a fence names them.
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

// ForLanguage is the lexer of a language, or nil when the server does not colour it.
func ForLanguage(l lang.Language) chroma.Lexer {
	name, ok := langs.ChromaName(l)
	if !ok {
		return nil
	}
	return lexerNamed()[name]
}

// ForName is the lexer for what a fence calls its language, or nil when the language is not one the server colours, or is not one at all. A name that package lang knows is the
// language's; any other is looked up among chroma's own names.
func ForName(name string) chroma.Lexer {
	l, ok := lang.ByName(name)
	if !ok {
		return lexerCalled()[strings.ToLower(name)]
	}
	return ForLanguage(l)
}

// Colour is code written as the elements of its tokens, and whether it could be: it cannot for no lexer, and for a text that the lexer cannot read, and then the caller writes the text.
func Colour(lexer chroma.Lexer, code string) (string, bool) {
	if lexer == nil {
		return "", false
	}
	it, err := lexer.Tokenise(nil, code)
	if err != nil {
		return "", false
	}
	var out strings.Builder
	if err := tokenClasses.Format(&out, noStyle, trimmed(it)); err != nil {
		return "", false
	}
	return out.String(), true
}

// classOf is the class that chroma's HTML formatter writes for a token type: the short class of the type, or of the nearest ancestor that has one, and "" for text.
func classOf(t chroma.TokenType) string {
	for ; t != 0; t = t.Parent() {
		if c, ok := chroma.StandardTypes[t]; ok {
			return c
		}
	}
	return ""
}

// trimmed gives the tokens that the stylesheet has no colour for the type of text, and joins the text that is then next to text, so that no element is written for it.
func trimmed(it chroma.Iterator) chroma.Iterator {
	var held strings.Builder
	var pending []chroma.Token
	done := false
	return func() chroma.Token {
		for {
			if len(pending) > 0 {
				t := pending[0]
				pending = pending[1:]
				return t
			}
			if done {
				return chroma.EOF
			}
			t := it()
			if t == chroma.EOF {
				done = true
				if held.Len() > 0 {
					pending = append(pending, chroma.Token{Type: chroma.Text, Value: held.String()})
					held.Reset()
				}
				continue
			}
			if !ruled[classOf(t.Type)] {
				held.WriteString(t.Value)
				continue
			}
			if held.Len() > 0 {
				pending = append(pending, chroma.Token{Type: chroma.Text, Value: held.String()})
				held.Reset()
			}
			pending = append(pending, t)
		}
	}
}

package markdown

import (
	"strings"

	"github.com/Olian04/webui/internal/highlight"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/util"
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
	if coloured, ok := highlight.Colour(highlight.ForName(name), code.String()); ok {
		_, _ = w.WriteString(coloured)
	} else {
		_, _ = w.Write(util.EscapeHTML([]byte(code.String())))
	}
	_, _ = w.WriteString("</code></pre>\n")
	return ast.WalkSkipChildren, nil
}

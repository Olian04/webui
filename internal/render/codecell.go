package render

import (
	"html"

	"github.com/Olian04/webui/internal/highlight"
	"github.com/Olian04/webui/internal/ir"
)

// codeHTML is the text of a DisplayCode field as the elements of its tokens, coloured as the field's language says, or as escaped text when the server has no lexer for the language.
// The elements are chroma's, which escapes the text, so nothing that the model holds is markup.
func codeHTML(f ir.Field, text string) string {
	if coloured, ok := highlight.Colour(highlight.ForLanguage(f.Language), text); ok {
		return coloured
	}
	return html.EscapeString(text)
}

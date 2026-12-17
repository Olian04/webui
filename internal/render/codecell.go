package render

import (
	"html"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/Olian04/webui/internal/highlight"
	"github.com/Olian04/webui/internal/ir"
	"github.com/Olian04/webui/internal/rules"
)

// codeHTML is the text of a DisplayCode field as the elements of its tokens, coloured as the field's language says, or as escaped text when the server has no lexer for the language.
// The elements are chroma's, which escapes the text, so nothing that the model holds is markup.
func codeHTML(f ir.Field, text string) string {
	if coloured, ok := highlight.Colour(highlight.ForLanguage(f.Language), text); ok {
		return coloured
	}
	return html.EscapeString(text)
}

// codeLines is how many lines the text is and how many characters the longest one is, a tab counting as the two that it is drawn at. A newline at the end does not make another line.
func codeLines(text string) (lines, longest int) {
	text = strings.TrimSuffix(text, "\n")
	lines = strings.Count(text, "\n") + 1
	for _, line := range strings.Split(text, "\n") {
		n := utf8.RuneCountInString(line) + strings.Count(line, "\t")
		longest = max(longest, n)
	}
	return lines, longest
}

// codeSize is the style that tells the stylesheet how big the code is: --rows lines, and --cols characters in the longest.
func codeSize(text string) string {
	lines, longest := codeLines(text)
	return "--rows:" + strconv.Itoa(lines) + ";--cols:" + strconv.Itoa(longest)
}

// codeSummary is what a cell says of code that does not fit it: "3 lines · 84 bytes".
func codeSummary(text string) string {
	lines, _ := codeLines(text)
	noun := " lines"
	if lines == 1 {
		noun = " line"
	}
	return strconv.Itoa(lines) + noun + " · " + rules.Size(int64(len(text)))
}

// codeBlockStyle is the style of a code that is read where it is a field, an item or a card: Rows, which is as many lines as it is at most when nothing gives it more room, and how many lines it
// has, which is as many as it is at most when something does (a form taller than its fields).
func codeBlockStyle(f ir.Field, text string) string {
	lines, _ := codeLines(text)
	return "--code-rows:" + strconv.Itoa(f.CodeRows()) + ";--code-lines:" + strconv.Itoa(lines)
}

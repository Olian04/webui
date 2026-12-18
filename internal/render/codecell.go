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

// codeSize is the style that tells the stylesheet how big the code is: --rows lines, and --cols characters in the longest, and the lines above which it is too tall to be shown where it is.
func codeSize(text string, tallAt int) string {
	lines, longest := codeLines(text)
	return "--rows:" + strconv.Itoa(lines) + ";--cols:" + strconv.Itoa(longest) + ";--tall-at:" + strconv.Itoa(tallAt)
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

// codeMode is how code that is read is drawn: one templ (codeView) draws it, and a place says what it is by the flags it sets, so that a way of drawing it is a flag and not another copy of the markup.
// The editor is not a mode of it: script mounts Monaco over a textarea, which is a different component.
type codeMode struct {
	// Dialog is the id of the dialog that the code is the content of. With it the code is drawn where it is while it fits the space there is, and a summary with a button that opens the dialog
	// replaces it when it does not (see .hl-state in the stylesheet): a line wider than the space, or more than TallAt lines. Without it the code is drawn where it is, whatever it is.
	Dialog string

	// TallAt is how many lines the code may be before it is too tall to be shown where it is: 3 in a table cell, and the field's Rows in a field, an item or a card. It does nothing without a Dialog.
	TallAt int

	// Cap is how many lines the code is at most, where there is no dialog to open it in, and it scrolls past them; 0 is as tall as its code. It does nothing with a Dialog.
	Cap int
}

// cellCode is the code of a table cell.
func cellCode(dialog string) codeMode { return codeMode{Dialog: dialog, TallAt: 3} }

// blockCode is the code that is read in a form field, a list item or a card: the cell's rule, with Rows lines instead of three.
func blockCode(f ir.Field, dialog string) codeMode {
	return codeMode{Dialog: dialog, TallAt: f.CodeRows()}
}

// plainCode is code where there is no dialog to open it in (a toolbar value): at most Rows lines high, and it scrolls.
func plainCode(f ir.Field) codeMode { return codeMode{Cap: f.CodeRows()} }

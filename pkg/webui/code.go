package webui

import (
	"github.com/Olian04/webui/internal/ir"
	"github.com/Olian04/webui/pkg/lang"
)

// Code projects a string field of M that is code, and shows it coloured: a table column of commands, queries, expressions or request bodies; a line of such a thing in a list or in cards; a
// read-only field of a form. The server colours it as the page is built, so the colours are in the first paint and need no script, and the same colours are a code block's in
// [Markdown], in the light and in the dark scheme, and for a visitor who asks for more contrast. It only reads: there is no Store. A text that has to be edited is an [Editor].
//
// The colouring is the server's, so the [Language] must be one that package lang says the server colours (most are: see [lang.Language]); App.Compile refuses one that only the code editor
// highlights, and a number that is no language. Left out, the text is shown in the code font and not coloured. What a language is coloured as when it has no lexer of its own, and a
// close relative's is used, is noted at its constant in package lang.
//
// It is text everywhere else: a column of Code sorts, filters, searches and is written to a file as the text, never as markup. In a table cell a long text is cut to its first lines,
// as a [String] with Multiline is, and a read-only form shows all of it. A Code is not a headline, since a headline is one line of plain text.
//
// The cost is on the server: colouring is a lexer's work for each cell, about a tenth of a millisecond for a short command, and a few for a page of a few hundred rows (see the design
// decisions for the figures). Nothing is cached, since a cached text is as long as the text.
type Code[M any] struct {
	// Label is the column header and the field's label. In a table it also names
	// the column in the address.
	Label string

	// ID is the column's identity, which outlives its label: wherever the column has to be named apart from its text (a saved link to the table sorted
	// or filtered by it, and what a source is asked about it) the ID names it, and the label in lower case with dashes does when there is none. Reword
	// or translate the label and the column is still the same column to every link that was saved if it has an ID. It is lower-case letters, digits and
	// single dashes, and no other column of the table has it. It does nothing outside a table.
	ID string

	// Load reads the code from the model. An empty string is shown as a dash.
	Load func(M) string

	// Language is the language of the code, which the server colours it as: a constant of package lang, or [lang.ByName] of a name read at run time. The zero value is plain text.
	Language lang.Language

	// Help is a line or two that tells the visitor what the field is for, in the popover beside the label where there is one. It is text, not markup.
	Help string

	// NoSort leaves the sort link off the column's header, in a table: it cannot be sorted by,
	// and a sort by it in the address is ignored. It does nothing in a form.
	NoSort bool

	// NoFilter leaves the filter off the column's header, in a table: it cannot be filtered by,
	// and a filter on it in the address is ignored. It does nothing in a form.
	NoFilter bool
}

func (a Code[M]) label() string { return a.Label }

func (a Code[M]) meta() accessorMeta {
	return accessorMeta{NoSort: a.NoSort, NoFilter: a.NoFilter, Help: a.Help, ID: a.ID}
}

// ASSERT: Code implements Accessor
var _ Accessor[struct{}] = Code[struct{}]{}

func (a Code[M]) validateAccessor(v *viewValidator, at string, site accessorSite, seen map[string]bool) {
	if site.headline {
		v.add(ErrMisplaced, at+" is a Code", "A headline is one line of plain text. Make the headline a String, and show the code in a field of the item.")
		return
	}
	validateValue(v, at, site, seen, a.Label, a.Load == nil, "func(M) string, returning the code")
	validateServerLanguage(v, at, a.Language)
}

func (a Code[M]) lowerAccessor(name string) ir.Field {
	f := head(name, a.Label, ir.KindString)
	f.Display = ir.DisplayCode
	f.Language = a.Language
	f.Get = func(m any) string { return a.Load(m.(M)) }
	return f
}

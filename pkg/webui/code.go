package webui

import (
	"fmt"
	"io/fs"

	"github.com/Olian04/webui/internal/ir"
	"github.com/Olian04/webui/pkg/lang"
)

// Code projects a string field of M that is code, and shows it coloured: a table column of commands, queries, expressions or request bodies; a line of such a thing in a list or in cards; a
// read-only field of a form. The server colours it as the page is built, so the colours are in the first paint and need no script, and the same colours are a code block's in
// [Markdown], in the light and in the dark scheme, and for a visitor who asks for more contrast. It only reads: there is no Store. A text that has to be edited is an [Editor].
//
// The colouring is the server's, so the [Language] of one that is only read must be one that package lang says the server colours (most are: see [lang.Language]); App.Compile refuses one
// that only the code editor highlights, and a number that is no language. Left out, the text is shown in the code font and not coloured. What a language is coloured as when it has no lexer of its own, and a
// close relative's is used, is noted at its constant in package lang.
//
// With a Store, a Code in a [Form] is edited in the code editor that an [Editor] is drawn with: Monaco, with a text box that works as it is without script, inside the field, at the height
// of Rows lines, with the form's own Save, Required, MaxLen and leave warning. The program must carry the editor (see [Editor]), and the Language must be one that the editor highlights,
// which is not the same set as the server's: App.Compile refuses a Code that has a Store and a language that only the server colours. Context gives the editor's language service what an
// [Editor]'s does. A Code with a Store in a table, a list or cards is still only read, and a visitor who may not edit the form is shown the code coloured, as for a Code with no Store.
//
// Rows is the height of the code in lines at rest, and is the same for what is read and what is edited: an editor is at least that high, and a field, a list item or a card that is read is at most
// that high (or as high as its code, if that is less) and scrolls past it. A form that is taller than its fields, because it is beside a taller panel, gives the height that is left to its code: an
// editor takes it, and code that is read takes it up to its own length. Unset it is 8, which is a placeholder and not a reasoned default: it will be decided on grounds of use. A table cell is not a field, and has its own rule, set by the server from the code.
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

	// Store writes the code to the model when a form that holds the field is saved. With it the field is an editor in a form, without it the field only reads.
	Store func(*M, string)

	// Required makes an empty code a refusal, in the browser before the form is sent and on the server. It needs a Store.
	Required bool

	// Rules are the limits of what is saved: MaxLen and MinLen, in characters. The rules that are a pattern are refused, as for a [String] with Multiline, since a text area has none. They need a
	// Store.
	Rules StringRules

	// Rows is how many lines high the code is at rest, where it is a field, a list item or a card: the editor is at least that high, and what is only read is at most that high and scrolls past it,
	// unless a form that is stretched gives it more room. Positive, and 0 is 8, a placeholder that is to be decided. See the type.
	Rows int

	// Context is what the editor's language service is given besides the code, as for [Editor.Context]: the same folder and the same rules, and only for a language that takes one. It needs a Store.
	Context fs.FS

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
	if a.Rows < 0 {
		v.add(ErrOutOfRange, fmt.Sprintf("%s.Rows is %d", at, a.Rows), fmt.Sprintf("Use a number of lines, or 0 for the default of %d.", ir.DefaultCodeRows))
	}
	if a.Store == nil {
		validateServerLanguage(v, at, a.Language)
		switch {
		case a.Required:
			v.add(ErrConflict, at+" is Required but has no Store", "Required is about a submission, and a Code that only reads has none: remove it, or add a Store.")
		case a.Rules != (StringRules{}):
			v.add(ErrConflict, at+" has Rules but no Store", "Rules limit what is saved, and a Code that only reads saves nothing: remove them, or add a Store.")
		case a.Context != nil:
			v.add(ErrConflict, at+".Context is set but the Code has no Store", "Only what is edited loads a language service, so nothing would read the context: add a Store to make it an editor, or remove Context.")
		}
		return
	}
	needEditor(v, "a Code with a Store")
	validateLanguage(v, at, a.Language)
	validateTextRules(v, at, a.Rules)
	validateTextAreaRules(v, at, "edited as code", a.Rules)
	if site.where == "Toolbar" {
		v.add(ErrMisplaced, at+" has a Store in a toolbar", "A toolbar shows one line for each value: put the code in a Form.")
	}
	validateContext(v, at+".Context", "the Code", a.Context, a.Language, true)
}

func (a Code[M]) lowerAccessor(name string) ir.Field {
	f := head(name, a.Label, ir.KindString)
	f.Display = ir.DisplayCode
	f.Language, f.Rows = a.Language, a.Rows
	f.Get = func(m any) string { return a.Load(m.(M)) }
	if a.Store != nil {
		f.Rules, f.Multiline = lowerStringRules(a.Rules, a.Required), true
		f.Set = setter(a.Store, func(raw string) (string, error) { return raw, nil })
		f.Unset = unsetter(a.Store)
		f.Code = &ir.Editor{Language: editorID(a.Language), Service: editorService(a.Language), Context: lowerContext(a.Context, a.Language)}
	}
	return f
}

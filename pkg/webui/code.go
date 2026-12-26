package webui

import (
	"fmt"
	"io/fs"

	"github.com/Olian04/webui/internal/ir"
	"github.com/Olian04/webui/pkg/lang"
)

// Code projects a string field of M that is code, and shows it coloured: a table column of commands, queries, expressions or request bodies; a line of such a thing in a list or in cards; a
// read-only field of a form. The server colours it as the page is built, so the colours are in the first paint and need no script, and the same colours are a code block's in
// [Document], in the light and in the dark scheme, and for a visitor who asks for more contrast. It only reads: there is no Store. A text that has to be edited is an [Editor].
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
// Rows is a number of lines, and means one thing for what is read and another for what is edited. Code that is read (in a form, a list item or a card, as in a table cell) is the code when it fits and a
// summary with a button that opens it in a dialog when it does not: when a line is wider than its place, or when it has more than Rows lines (a table cell's limit is 3). It has no scrollbar. An editor is
// at least Rows lines high, and a form that is taller than its fields, because it is beside a taller panel, gives the height that is left to it. Unset it is 8, which is a placeholder and not a reasoned default: it will be decided on grounds of use.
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

	// Rows is the number of lines above which code that is read is a summary and a button, and the least height of an editor. Positive, and 0 is 8, a placeholder that is to be decided. See the type.
	Rows int

	// Context is what the editor's language service is given besides the code, as for [Editor.Context]: the same folder and the same rules, and only for a language that takes one. It needs a Store.
	Context fs.FS

	// Help is a line or two that tells the visitor what the field is for, in the popover beside the label where there is one. It is text, not markup.
	Help string
}

func (a Code[M]) label() string { return a.Label }

func (a Code[M]) meta() accessorMeta {
	return accessorMeta{Help: a.Help, ID: a.ID}
}

// ASSERT: Code implements Accessor
var _ Accessor[struct{}] = Code[struct{}]{}

func (a Code[M]) validateAccessor(v *viewValidator, at string, site accessorSite, seen map[string]bool) {
	if site.headline {
		v.add(ErrMisplaced, at+" is a Code", "A headline is one line of plain text. Make the headline a String, and show the code in a field of the item.")
		return
	}
	validateValue(v, at, site, seen, a.Label, a.Load == nil, "func(M) string, returning the code")
	if site.editor {
		a.validateInEditor(v, at)
		return
	}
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

// validateInEditor is validateAccessor for the Content of an Editor: the text is edited or read in the code editor of the panel, so its language is one that the code editor highlights, with a Store or without, and
// the panel's height is the window's, so Rows says nothing, and a Help has no label beside which to be shown.
func (a Code[M]) validateInEditor(v *viewValidator, at string) {
	if a.Rows != 0 {
		v.add(ErrConflict, at+".Rows is set in an Editor", "An Editor is as tall as the window; Rows is the height of a Code in a form field. Remove it.")
	}
	if a.Help != "" {
		v.add(ErrConflict, at+".Help is set in an Editor", "An Editor has no label beside which a help is shown. Say it in the Description of the Editor, and remove Help.")
	}
	validateLanguage(v, at, a.Language)
	if a.Store == nil {
		if a.Required || a.Rules != (StringRules{}) {
			v.add(ErrConflict, at+" has Required or Rules but no Store", "They limit what is saved, and an Editor that only reads saves nothing: remove them, or add a Store.")
		}
		validateContext(v, at+".Context", "the Code", a.Context, a.Language, false)
		return
	}
	validateTextRules(v, at, a.Rules)
	validateTextAreaRules(v, at, "edited as code", a.Rules)
	validateContext(v, at+".Context", "the Code", a.Context, a.Language, true)
}

// editor is what makes the text of this Code a code editor: its language, the service that covers it, and what the service is given besides the text.
func (a Code[M]) editor() *ir.Editor {
	return &ir.Editor{Language: editorID(a.Language), Service: editorService(a.Language), Context: lowerContext(a.Context, a.Language)}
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
		f.Code = a.editor()
	}
	return f
}

package webui

import (
	"context"
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/Olian04/webui/internal/args"
	"github.com/Olian04/webui/internal/ir"
	"github.com/Olian04/webui/internal/rules"
)

// Accessor is a named, typed projection of M. A table cell and a form input
// share the same accessor.
type Accessor[M any] interface {
	// label is the accessor's label, which names a column and resolves a FieldError. A Group has none.
	label() string

	// meta is what an accessor says besides its value: what the column is left out of (its header's sort link, and its
	// filter) and its help. A Group has none.
	meta() accessorMeta

	// validateAccessor checks the accessor where it is, which site says, and names it at in what it reports. seen is the labels of the accessors of its list that have
	// been checked, for the labels that must differ.
	validateAccessor(v *viewValidator, at string, site accessorSite, seen map[string]bool)

	// lowerAccessor is the accessor as the IR holds it, named name. validateAccessor has run, so nothing that it refused reaches it.
	lowerAccessor(name string) ir.Field
}

// accessorMeta is what every accessor has that is not about its value.
type accessorMeta struct {
	NoSort, NoFilter bool
	Help             string

	// ID is the identity the author gave the column; empty leaves it the label's.
	ID string
}

// String projects a string field of M.
type String[M any] struct {
	// Label is the column header and the input's label. In a table it also names the
	// column in the address, unless an ID does.
	Label string

	// ID is the column's identity, which outlives its label: wherever the column has to be named apart from its text (a saved link to the table sorted
	// or filtered by it, and what a source is asked about it) the ID names it, and the label in lower case with dashes does when there is none. Reword
	// or translate the label and the column is still the same column to every link that was saved if it has an ID. It is lower-case letters, digits and
	// single dashes, and no other column of the table has it. It does nothing outside a table.
	ID string

	// Load reads the value from the model.
	Load func(M) string

	// Store writes the submitted value to the model. Without it the field is
	// read-only.
	Store func(*M, string)

	// Required refuses an empty submission: an input left empty is an error that says so, and the browser asks for a value before it sends.
	Required bool

	// Rules are checked in the browser and again on the server.
	Rules StringRules

	// Placeholder is shown in the input while it is empty.
	Placeholder string

	// Multiline makes the field a text area, for text of more than one line, such as a description or some JSON. Its
	// rules are Required, MinLen and MaxLen, which the browser checks too; a Pattern and the text rules are one line's, a
	// text area has no pattern attribute, and they are a compile error here. A line break is a "\n" whatever the
	// browser sent. In a table the cell shows the first lines. For a text that wants a code editor, use an [Editor].
	Multiline bool

	// Help is a line or two that tells the visitor what the field is for, or what to put in it, where its label and
	// its rules cannot: it is in the popover beside the label that lists the rules, under a heading of its own and above
	// them, on hover and on keyboard focus, and is part of the icon's accessible name. It is shown where the field is, in a
	// form or a toolbar, read-only too. In a table it is not shown, as a placeholder is not. It is text, not markup.
	Help string

	// NoSort leaves the sort link off the column's header, in a table: it cannot be sorted by,
	// and a sort by it in the address is ignored. It does nothing in a form.
	NoSort bool

	// NoFilter leaves the filter off the column's header, in a table: it cannot be filtered by,
	// and a filter on it in the address is ignored. It does nothing in a form.
	NoFilter bool
}

func (a String[M]) label() string { return a.Label }

func (a String[M]) meta() accessorMeta {
	return accessorMeta{NoSort: a.NoSort, NoFilter: a.NoFilter, Help: a.Help, ID: a.ID}
}

// StringRules is declarative validation for a string value.
// Scalar zero means "no constraint". Pattern is a pointer because the
// expression needs a user-facing message.
//
// They are not checked on an empty value: a value that is not there is not one that fails them. Whether an empty value is refused is the
// accessor's Required.
type StringRules struct {
	// MinLen is the fewest characters, or zero for no minimum.
	MinLen int

	// MaxLen is the most characters, or zero for no maximum.
	MaxLen int

	// StartsWith, EndsWith and Contains are text that the value must start with, end with or contain, or "" for none.
	// Case matters. They are checked with the strings package on the server, and in the browser as a part of the
	// input's pattern, so that a value is refused in the page by the same rule: where the need is one of these, they
	// are the way to say it, and a [PatternRule] is for what they cannot say. The message names the text: Must start
	// with "https://".
	StartsWith, EndsWith, Contains string

	// NotStartsWith, NotEndsWith and NotContains are text that the value must not start with, end with or contain, or ""
	// for none. They say what a pattern cannot say without a lookahead, which is not part of what a pattern may use.
	NotStartsWith, NotEndsWith, NotContains string

	// Pattern is a regular expression the whole value must match.
	Pattern *PatternRule
}

// PatternRule is a regular expression plus the message shown when it fails.
//
// A pattern is run twice, by Go on the server and by the browser as the pattern attribute of the input, and the two
// regular expressions are not the same: Go's is RE2, a browser's is JavaScript's, and what one does not read the other
// may ignore without a word, so that the field is not checked in the page at all, or read otherwise. So a pattern is
// written in the syntax that both read alike, which is what has been tried against both, and anything else is an error
// when the app starts, with what to write instead. See "Text rules and patterns" in the package documentation for the syntax.
type PatternRule struct {
	// Expr is the expression, in the syntax that Go and a browser both read: see "Text rules and patterns" in the package
	// documentation. It must match the whole value, and is matched against it as a whole: ab|cd is not ab or cd
	// anywhere in the value, but the value ab or the value cd. There are no lookaheads or backreferences, and no flags.
	Expr string

	// Message is shown beneath the field when the value does not match. It says
	// what is wrong with the value, such as "must be a valid IPv4 address", and
	// only then: it is not shown beside a value that is accepted.
	Message string
}

// Int projects an int field of M.
type Int[M any] struct {
	// Label is the column header and the input's label. In a table it also names the
	// column in the address, unless an ID does.
	Label string

	// ID is the column's identity, which outlives its label: wherever the column has to be named apart from its text (a saved link to the table sorted
	// or filtered by it, and what a source is asked about it) the ID names it, and the label in lower case with dashes does when there is none. Reword
	// or translate the label and the column is still the same column to every link that was saved if it has an ID. It is lower-case letters, digits and
	// single dashes, and no other column of the table has it. It does nothing outside a table.
	ID string

	// Load reads the value from the model.
	Load func(M) int

	// Store writes the submitted value to the model. Without it the field is
	// read-only.
	Store func(*M, int)

	// Rules are checked in the browser and again on the server.
	Rules NumberRules[int]

	// Placeholder is shown in the input while it is empty.
	Placeholder string

	// Format says how the value reads where it is only read: a table cell, and a form field
	// that has no Store. It is how a size is shown as "1.5 GiB" while the column still sorts,
	// filters and exports on the number: everything but what is shown keeps the value. A field
	// that can be edited holds the value in its input, so that what is typed is what is stored.
	// The search matches what Format shows as well as the value's own text. The filter of
	// a number is typed in the number, not in the text Format makes of it.
	//
	// For a size in bytes: func(n int) string { return humanBytes(n) }, where humanBytes is the
	// application's own: the library has no formats of its own.
	//
	// If Format panics, the panic is logged and the value is shown as it would be without
	// Format, so a bug in a formatter is a plain number and not a page that does not load.
	Format func(int) string
	// Help is a line or two that tells the visitor what the field is for, or what to put in it, where its label and
	// its rules cannot: it is in the popover beside the label that lists the rules, under a heading of its own and above
	// them, on hover and on keyboard focus, and is part of the icon's accessible name. It is shown where the field is, in a
	// form or a toolbar, read-only too. In a table it is not shown, as a placeholder is not. It is text, not markup.
	Help string

	// NoSort leaves the sort link off the column's header, in a table: it cannot be sorted by,
	// and a sort by it in the address is ignored. It does nothing in a form.
	NoSort bool

	// NoFilter leaves the filter off the column's header, in a table: it cannot be filtered by,
	// and a filter on it in the address is ignored. It does nothing in a form.
	NoFilter bool
}

func (a Int[M]) label() string { return a.Label }

func (a Int[M]) meta() accessorMeta {
	return accessorMeta{NoSort: a.NoSort, NoFilter: a.NoFilter, Help: a.Help, ID: a.ID}
}

// NumberRules is declarative validation for a numeric value.
// Min and Max are pointers because a zero bound is a real constraint.
type NumberRules[T int | float64] struct {
	// Min is the smallest allowed value, or nil for none.
	Min *T

	// Max is the largest allowed value, or nil for none.
	Max *T
}

// Float projects a float64 field of M. Precision is the number of decimals
// shown; zero shows the shortest exact representation.
type Float[M any] struct {
	// Label is the column header and the input's label. In a table it also names the
	// column in the address, unless an ID does.
	Label string

	// ID is the column's identity, which outlives its label: wherever the column has to be named apart from its text (a saved link to the table sorted
	// or filtered by it, and what a source is asked about it) the ID names it, and the label in lower case with dashes does when there is none. Reword
	// or translate the label and the column is still the same column to every link that was saved if it has an ID. It is lower-case letters, digits and
	// single dashes, and no other column of the table has it. It does nothing outside a table.
	ID string

	// Load reads the value from the model.
	Load func(M) float64

	// Store writes the submitted value to the model. Without it the field is
	// read-only.
	Store func(*M, float64)

	// Rules are checked in the browser and again on the server.
	Rules NumberRules[float64]

	// Placeholder is shown in the input while it is empty.
	Placeholder string

	// Precision is the number of decimals shown. Zero shows the shortest exact
	// representation. Format, when set, shows the value instead.
	Precision int

	// Format says how the value reads where it is only read: a table cell, and a form field
	// that has no Store. It is how a size is shown as "1.5 GiB" while the column still sorts,
	// filters and exports on the number: everything but what is shown keeps the value. A field
	// that can be edited holds the value in its input, so that what is typed is what is stored.
	// The search matches what Format shows as well as the value's own text. The filter of
	// a number is typed in the number, not in the text Format makes of it.
	//
	// It is handed the value as it is, so a percentage held as 0.42 can read "42%".
	//
	// If Format panics, the panic is logged and the value is shown as it would be without
	// Format, so a bug in a formatter is a plain number and not a page that does not load.
	Format func(float64) string
	// Help is a line or two that tells the visitor what the field is for, or what to put in it, where its label and
	// its rules cannot: it is in the popover beside the label that lists the rules, under a heading of its own and above
	// them, on hover and on keyboard focus, and is part of the icon's accessible name. It is shown where the field is, in a
	// form or a toolbar, read-only too. In a table it is not shown, as a placeholder is not. It is text, not markup.
	Help string

	// NoSort leaves the sort link off the column's header, in a table: it cannot be sorted by,
	// and a sort by it in the address is ignored. It does nothing in a form.
	NoSort bool

	// NoFilter leaves the filter off the column's header, in a table: it cannot be filtered by,
	// and a filter on it in the address is ignored. It does nothing in a form.
	NoFilter bool
}

func (a Float[M]) label() string { return a.Label }

func (a Float[M]) meta() accessorMeta {
	return accessorMeta{NoSort: a.NoSort, NoFilter: a.NoFilter, Help: a.Help, ID: a.ID}
}

// Group composes accessors inside a form. It is not a table column;
// Compile rejects Group listed in Columns.
type Group[M any] []Accessor[M]

func (Group[M]) label() string { return "" }

func (Group[M]) meta() accessorMeta { return accessorMeta{} }

// Select is a choice from a list of options: the values of a field of M that holds some
// of a set of known words, such as a status, a size or a few tags. Read, in a table or in
// a form that is not editable, each value is a badge, in the [Tone] of its option. With a
// Store it is edited, as a drop-down list, or as a list to tick several of with Multi.
// Either way the badge or the option always carries its words, so the colour is never the only thing
// saying what state something is in.
//
// A Select holds a list of values, since some hold several, so Load returns a slice and Store is
// handed one: of at most one value unless Multi is set. A status that is one word is
// written []string{s.Health}.
//
// A Select does not need to know every value it can hold unless it is edited. How a table filters
// the column depends on where its rows come from:
//
//   - With Rows, the library holds every row, so the filter is a multi-select of the
//     values the rows hold, whether or not Options names them. A field with an open set
//     of values, such as a storage class, can leave Options empty, or name only the
//     values worth a colour.
//   - With Load, the source does the filtering, so the library can only offer what it
//     is told: Options is then the whole set, a multi-select of exactly those values.
//     List a neutral value too, as an Option with no Tone, for it to be filterable. With no
//     Options the column's filter is text.
//
// When the options are not known until the program runs, such as the teams of an organisation, the
// labels in a database or the values that others have used, LoadOptions reads them from wherever
// they are kept, and takes the place of Options everywhere it is used: the list that is chosen from,
// the values that a submission is checked against, what each value says and the tone it is drawn in,
// and, in a table with Load, the options of the filter.
//
// With script, a select that is edited is a field that can be typed into: what is typed narrows the list to the options whose words contain it, and the options are all in the page, so
// that no request is made. Without script it is the browser's own select.
type Select[M any, V ~string] struct {
	// Label is the column header and the field's label. In a table it also names
	// the column in the address.
	Label string

	// ID is the column's identity, which outlives its label: wherever the column has to be named apart from its text (a saved link to the table sorted
	// or filtered by it, and what a source is asked about it) the ID names it, and the label in lower case with dashes does when there is none. Reword
	// or translate the label and the column is still the same column to every link that was saved if it has an ID. It is lower-case letters, digits and
	// single dashes, and no other column of the table has it. It does nothing outside a table.
	ID string

	// Options are the values it can hold, in the order they are listed, with what each says
	// and the tone it is drawn in. They are required with a Store, since they are what the
	// visitor chooses from, and a value that is not among them is refused on the server.
	// See Select for what they mean to a table's filter. Set Options, or LoadOptions, and not both.
	Options []Option[V]

	// LoadOptions reads the options when a request is answered, in place of Options. It is called for each
	// request that draws the select, checks what was submitted for it, filters by it, exports its table
	// or searches it, so a source that is slow is worth keeping a copy of, in the app, which knows how
	// long it may be old. An error fails what it was asked for, as a failed Load does; a value that is empty,
	// is listed twice, or holds a control character is an error of the source. The options it returns are
	// as they are for Options: a value is what is stored, and a Label and a Tone are how it reads.
	LoadOptions func(ctx context.Context) ([]Option[V], error)

	// Load reads the values from the model. Without Multi it returns at most one; a select
	// that was handed several shows them all when it is read, and the first when it is edited.
	Load func(M) []V

	// Store writes the chosen values to the model, for a field that is edited: none, one, or
	// with Multi any number, each one of the Options, and without repeats. Without it the
	// field is read-only.
	Store func(*M, []V)

	// Multi lets the visitor choose any number of the options, as a list to tick, and not
	// one, as a drop-down list. The zero value is one.
	Multi bool

	// Required refuses a submission with nothing chosen. It is for a field that is edited.
	Required bool
	// Help is a line or two that tells the visitor what the field is for, or what to put in it, where its label and
	// its rules cannot: it is in the popover beside the label that lists the rules, under a heading of its own and above
	// them, on hover and on keyboard focus, and is part of the icon's accessible name. It is shown where the field is, in a
	// form or a toolbar, read-only too. In a table it is not shown, as a placeholder is not. It is text, not markup.
	Help string

	// NoSort leaves the sort link off the column's header, in a table: it cannot be sorted by,
	// and a sort by it in the address is ignored. It does nothing in a form.
	NoSort bool

	// NoFilter leaves the filter off the column's header, in a table: it cannot be filtered by,
	// and a filter on it in the address is ignored. It does nothing in a form.
	NoFilter bool
}

func (a Select[M, V]) label() string { return a.Label }

func (a Select[M, V]) meta() accessorMeta {
	return accessorMeta{NoSort: a.NoSort, NoFilter: a.NoFilter, Help: a.Help, ID: a.ID}
}

// Option is one value a [Select] can hold. V is the type of the values, a string or a type of your own made of one, such as a status.
type Option[V ~string] struct {
	// Value is what is stored: what Load returns and what Store is handed. It is not empty.
	Value V

	// Label is what the visitor reads, such as "Healthy" for the value "ok". The value
	// is shown when it is empty.
	Label string

	// Tone is how the value is drawn: neutral, in grey, by default.
	Tone Tone
}

// URL projects a string field of M as a link, which the page declares by using it:
// no other accessor ever makes a link of its value. It is read-only, in a table and
// in a form. The link opens in a new tab, with rel="noopener noreferrer", and is
// marked with an arrow, and screen readers are told it opens a new tab.
//
// The address may be a path on this site, or an http, https or mailto address. A
// value that is none of these, such as a script address, is shown as plain text and
// is never a link, so data in a model cannot make one. The first column of a table
// with a RowClick cannot be a URL, since the row's own link is there.
type URL[M any] struct {
	// Label is the column header and the field's label. In a table it also names
	// the column in the address.
	Label string

	// ID is the column's identity, which outlives its label: wherever the column has to be named apart from its text (a saved link to the table sorted
	// or filtered by it, and what a source is asked about it) the ID names it, and the label in lower case with dashes does when there is none. Reword
	// or translate the label and the column is still the same column to every link that was saved if it has an ID. It is lower-case letters, digits and
	// single dashes, and no other column of the table has it. It does nothing outside a table.
	ID string

	// Load reads the address from the model. An empty string is no link.
	Load func(M) string

	// Text is what the link says, the same on every row, such as "Download". Leave
	// it empty to show the address itself.
	Text string
	// Help is a line or two that tells the visitor what the field is for, or what to put in it, where its label and
	// its rules cannot: it is in the popover beside the label that lists the rules, under a heading of its own and above
	// them, on hover and on keyboard focus, and is part of the icon's accessible name. It is shown where the field is, in a
	// form or a toolbar, read-only too. In a table it is not shown, as a placeholder is not. It is text, not markup.
	Help string

	// NoSort leaves the sort link off the column's header, in a table: it cannot be sorted by,
	// and a sort by it in the address is ignored. It does nothing in a form.
	NoSort bool

	// NoFilter leaves the filter off the column's header, in a table: it cannot be filtered by,
	// and a filter on it in the address is ignored. It does nothing in a form.
	NoFilter bool
}

func (a URL[M]) label() string { return a.Label }

func (a URL[M]) meta() accessorMeta {
	return accessorMeta{NoSort: a.NoSort, NoFilter: a.NoFilter, Help: a.Help, ID: a.ID}
}

// Slider projects a float64 field of M on a range from Min to Max (Max must be
// greater). Without Store it is a bar: in a table, and read-only in a form. With
// Store a form shows a range input, and the server rejects a value outside the
// range. A writable slider moves in steps of StepSize, from Min: it has a range input to
// drag and a number input to type in, and holds only the values that are a step apart. The
// value is shown with the decimals of the step.
type Slider[M any] struct {
	// Label is the column header and the input's label. In a table it also names the
	// column in the address, unless an ID does.
	Label string

	// ID is the column's identity, which outlives its label: wherever the column has to be named apart from its text (a saved link to the table sorted
	// or filtered by it, and what a source is asked about it) the ID names it, and the label in lower case with dashes does when there is none. Reword
	// or translate the label and the column is still the same column to every link that was saved if it has an ID. It is lower-case letters, digits and
	// single dashes, and no other column of the table has it. It does nothing outside a table.
	ID string

	// Load reads the value from the model.
	Load func(M) float64

	// Store writes the submitted value to the model. Without it the slider is a
	// bar, and read-only.
	Store func(*M, float64)

	// Min is the value at the start of the range.
	Min float64

	// Max is the value at the end of the range, and must be greater than Min.
	Max float64

	// StepSize is the distance between the values the slider holds, counted from Min: 1
	// is whole numbers, 0.1 is tenths, 5 is every fifth. It is also how many decimals the
	// value is shown with, since a value cannot have more than its step does. Zero is a
	// power of ten that makes a hundred steps or more of the range (1 for 0 to 100, 0.01
	// for 0 to 1), and, for a slider that is only read, the value in its shortest exact form.
	StepSize float64
	// Help is a line or two that tells the visitor what the field is for, or what to put in it, where its label and
	// its rules cannot: it is in the popover beside the label that lists the rules, under a heading of its own and above
	// them, on hover and on keyboard focus, and is part of the icon's accessible name. It is shown where the field is, in a
	// form or a toolbar, read-only too. In a table it is not shown, as a placeholder is not. It is text, not markup.
	Help string

	// NoSort leaves the sort link off the column's header, in a table: it cannot be sorted by,
	// and a sort by it in the address is ignored. It does nothing in a form.
	NoSort bool

	// NoFilter leaves the filter off the column's header, in a table: it cannot be filtered by,
	// and a filter on it in the address is ignored. It does nothing in a form.
	NoFilter bool
}

func (a Slider[M]) label() string { return a.Label }

func (a Slider[M]) meta() accessorMeta {
	return accessorMeta{NoSort: a.NoSort, NoFilter: a.NoFilter, Help: a.Help, ID: a.ID}
}

// Bool projects a bool field of M: yes or no. Edited it is a toggle switch, which is off for no, and a browser does not send an unchecked checkbox, which a switch is underneath, so an absent field is no;
// read it is a Yes or a No in a badge, and its filter in a table is a choice of the two. A value that may also be not set is an [OptionalBool]. Where a condition is
// read from a model, as a [When] does, this is the accessor for it.
type Bool[M any] struct {
	// Label is the column header and the switch's label. In a table it also names the
	// column in the address, unless an ID does.
	Label string

	// ID is the column's identity, which outlives its label: wherever the column has to be named apart from its text (a saved link to the table sorted
	// or filtered by it, and what a source is asked about it) the ID names it, and the label in lower case with dashes does when there is none. Reword
	// or translate the label and the column is still the same column to every link that was saved if it has an ID. It is lower-case letters, digits and
	// single dashes, and no other column of the table has it. It does nothing outside a table.
	ID string

	// Load reads the value from the model.
	Load func(M) bool

	// Store writes the choice to the model. Without it the field is read-only.
	Store func(*M, bool)

	// Help is a line or two that tells the visitor what the field is for, in the popover beside the label, on hover and on keyboard focus, and is part of the
	// icon's accessible name. It is shown where the field is, in a form or a toolbar, read-only too. In a table it is not shown. It is text, not markup.
	Help string

	// NoSort leaves the sort link off the column's header, in a table: it cannot be sorted by,
	// and a sort by it in the address is ignored. It does nothing in a form.
	NoSort bool

	// NoFilter leaves the filter off the column's header, in a table: it cannot be filtered by,
	// and a filter on it in the address is ignored. It does nothing in a form.
	NoFilter bool
}

func (a Bool[M]) label() string { return a.Label }

func (a Bool[M]) meta() accessorMeta {
	return accessorMeta{NoSort: a.NoSort, NoFilter: a.NoFilter, Help: a.Help, ID: a.ID}
}

// Tone is the semantic meaning of a badge: a closed set, with ToneNeutral as the zero value.
type Tone uint8

// The tones. There are four because the design has a colour for each.
const (
	// ToneNeutral is a value with no particular meaning, in grey. It is the default.
	ToneNeutral Tone = iota

	// ToneOK is healthy or done, in green.
	ToneOK

	// ToneWarning is degraded or needing a look, in amber.
	ToneWarning

	// ToneCritical is failed or urgent, in red.
	ToneCritical
)

// ASSERT: accessors implement Accessor
var (
	_ Accessor[struct{}] = String[struct{}]{}
	_ Accessor[struct{}] = Int[struct{}]{}
	_ Accessor[struct{}] = Float[struct{}]{}
	_ Accessor[struct{}] = Group[struct{}](nil)
	_ Accessor[struct{}] = Select[struct{}, string]{}
	_ Accessor[struct{}] = URL[struct{}]{}
	_ Accessor[struct{}] = Slider[struct{}]{}
	_ Accessor[struct{}] = OptionalInt[struct{}]{}
	_ Accessor[struct{}] = OptionalFloat[struct{}]{}
	_ Accessor[struct{}] = OptionalSlider[struct{}]{}
	_ Accessor[struct{}] = Bool[struct{}]{}
	_ Accessor[struct{}] = OptionalBool[struct{}]{}
	_ BoolLike[struct{}] = Bool[struct{}]{}
	_ BoolLike[struct{}] = OptionalBool[struct{}]{}
	_ Accessor[struct{}] = Email[struct{}]{}
	_ Accessor[struct{}] = Phone[struct{}]{}
	_ Accessor[struct{}] = Website[struct{}]{}
	_ Accessor[struct{}] = ColorPicker[struct{}]{}
	_ Accessor[struct{}] = File[struct{}]{}
)

// ---------------------------------------------------------------- validate

// accessorSite says where an accessor list sits, since the same Accessor is
// legal in one and not the other.
type accessorSite struct {
	where      string // "Form.Fields" or "Table.Columns"
	allowGroup bool
	uniqueLbl  bool // a FieldError resolves by label, so a form needs them unique

	// headline is where an accessor is the headline of a list or of cards, which is one line of text that is the same kind of thing for every item.
	headline bool

	// rowClick says that a click on a row of the table is a control of its own, which covers the first column, so a link of that column would be a link in a link.
	rowClick bool

	// first is the first accessor of the list, and nested one that is inside a Group: they are what a place needs of an accessor that the accessor's own type does not say.
	first, nested bool
}

func validateAccessors[M any](v *viewValidator, accs []Accessor[M], site accessorSite) {
	seen := map[string]bool{}
	for i, acc := range accs {
		at := site
		at.first = i == 0
		checkAccessor[M](v, acc, fmt.Sprintf("%s[%d]", site.where, i), at, seen)
	}
}

// checkAccessor is validateAccessor of an accessor that may be nil, which is the one thing that the accessor itself cannot say.
func checkAccessor[M any](v *viewValidator, acc Accessor[M], at string, site accessorSite, seen map[string]bool) {
	if acc == nil {
		v.add(ErrNil, at+" is nil", "Remove it or declare an accessor.")
		return
	}
	acc.validateAccessor(v, at, site, seen)
}

// validateValue is what every accessor that is not a group needs: a label, unique where that matters, and a Load. sig is what Load must be, for the message.
func validateValue(v *viewValidator, at string, site accessorSite, seen map[string]bool, label string, noLoad bool, sig string) {
	switch {
	case label == "":
		v.add(ErrMissing, at+" has no Label", "Give the accessor a Label; it is the column header and the input label.")
	case site.uniqueLbl && seen[label]:
		v.add(ErrDuplicate, fmt.Sprintf("%s: label %q is used twice", site.where, label),
			"Rename one; a FieldError resolves its accessor by Label, so duplicates are ambiguous.")
	default:
		seen[label] = true
	}
	if noLoad {
		v.add(ErrMissing, at+" has no Load", "Set Load to "+sig+".")
	}
}

// validateSlider checks a slider's range and step.
func validateSlider(v *viewValidator, at string, lo, hi, step float64) {
	if !(hi > lo) {
		v.add(ErrMissing, at+" has no range", "Set Max greater than Min; the slider is drawn between them.")
	}
	switch {
	case step < 0 || math.IsNaN(step) || math.IsInf(step, 0):
		v.add(ErrOutOfRange, at+" has a StepSize that is not a positive number", "Use 0 for a step that is chosen from the range, or the distance between the values: 1 for whole numbers, 0.1 for tenths.")
	case hi > lo && step > hi-lo:
		v.add(ErrOutOfRange, at+" has a StepSize larger than its range", "The slider could hold only Min. Use a step that fits the range, or 0.")
	}
}

func validatePrecision(v *viewValidator, at string, precision int) {
	if precision < 0 {
		v.add(ErrOutOfRange, at+" has a negative Precision", "Use 0 for the shortest exact form, or a number of decimals.")
	}
}

// validateSelect checks a select's options: each has a value, none twice, and one that could not be told
// from a list of several; and that one that is edited has some to choose from.
func validateSelect[M any, V ~string](v *viewValidator, at string, a Select[M, V]) {
	seen := map[string]bool{}
	for i, o := range a.Options {
		switch {
		case o.Value == "":
			v.add(ErrMissing, fmt.Sprintf("%s.Options[%d] has no Value", at, i), "Set Value to what is stored for this option.")
		case strings.Contains(string(o.Value), ir.ListSep):
			v.add(ErrInvalid, fmt.Sprintf("%s.Options[%d] has a control character in its Value", at, i), "A value is a word: remove the character.")
		case seen[string(o.Value)]:
			v.add(ErrDuplicate, fmt.Sprintf("%s.Options[%d], %q, is listed twice", at, i, string(o.Value)), "Remove one: a value is one option.")
		}
		seen[string(o.Value)] = true
	}
	if a.Options != nil && a.LoadOptions != nil {
		v.add(ErrConflict, at+" has both Options and LoadOptions", "Set one: Options lists the values here, and LoadOptions reads them when a request is answered.")
	}
	if a.Store != nil && len(a.Options) == 0 && a.LoadOptions == nil {
		v.add(ErrConflict, at+" has a Store but no Options", "A select that is edited chooses from Options, or from LoadOptions: list them, or remove Store to make it read-only.")
	}
	if a.Required && a.Store == nil {
		v.add(ErrConflict, at+" is Required but has no Store", "Required is about a submission, and a read-only select has none: remove it, or add a Store.")
	}
}

func validateBounds[T int | float64](v *viewValidator, at string, lo, hi *T) {
	if lo != nil && hi != nil && *lo > *hi {
		v.add(ErrOutOfRange, at+" has Min greater than Max", "Swap them, or drop one.")
	}
}

// ------------------------------------------------- the accessors of this file, each as it is checked and lowered

func (a String[M]) validateAccessor(v *viewValidator, at string, site accessorSite, seen map[string]bool) {
	validateValue(v, at, site, seen, a.Label, a.Load == nil, "func(M) string")
	validateTextRules(v, at, a.Rules)
	if a.Multiline {
		validateTextAreaRules(v, at, "Multiline", a.Rules)
		if site.where == "Toolbar" {
			v.add(ErrMisplaced, at+" is Multiline in a toolbar", "A toolbar shows one line for each value: put the text in a Form.")
		}
	}
}

// validateTextAreaRules refuses the rules that a text area cannot hold: the browser checks a pattern, and the text rules as one, of a text input, and a pattern matches one line. what says
// why the field is a text area, such as "Multiline", and at is the field.
func validateTextAreaRules(v *viewValidator, at, what string, r StringRules) {
	switch {
	case r.Pattern != nil:
		v.add(ErrConflict, at+" is "+what+" and has a Pattern", "A text area has no pattern attribute, and a pattern matches one line: remove it, or check the text in Run.")
	case r.StartsWith != "" || r.EndsWith != "" || r.Contains != "" || r.NotStartsWith != "" || r.NotEndsWith != "" || r.NotContains != "":
		v.add(ErrConflict, at+" is "+what+" and has a text rule", "The text rules are checked by the browser as a pattern, which a text area has not: remove them, or check the text in Run.")
	}
}

func (a String[M]) lowerAccessor(name string) ir.Field {
	f := head(name, a.Label, ir.KindString)
	f.Rules, f.Placeholder, f.Multiline = lowerStringRules(a.Rules, a.Required), a.Placeholder, a.Multiline
	f.Get = func(m any) string { return a.Load(m.(M)) }
	f.Set = setter(a.Store, func(raw string) (string, error) { return raw, nil })
	f.Unset = unsetter(a.Store)
	return f
}

func (a Int[M]) validateAccessor(v *viewValidator, at string, site accessorSite, seen map[string]bool) {
	validateValue(v, at, site, seen, a.Label, a.Load == nil, "func(M) int")
	validateBounds(v, at, a.Rules.Min, a.Rules.Max)
}

func (a Int[M]) lowerAccessor(name string) ir.Field {
	f := head(name, a.Label, ir.KindInt)
	f.Rules, f.Placeholder = lowerNumberRules(a.Rules, a.Store != nil), a.Placeholder
	f.Get = func(m any) string { return strconv.Itoa(a.Load(m.(M))) }
	f.Num = func(m any) float64 { return float64(a.Load(m.(M))) }
	f.Show = shown(a.Label, f.Get, a.Format, func(m any) (int, bool) { return a.Load(m.(M)), true })
	f.Set = setter(a.Store, func(raw string) (int, error) { return strconv.Atoi(strings.TrimSpace(raw)) })
	f.Unset = unsetter(a.Store)
	return f
}

func (a Float[M]) validateAccessor(v *viewValidator, at string, site accessorSite, seen map[string]bool) {
	validateValue(v, at, site, seen, a.Label, a.Load == nil, "func(M) float64")
	validatePrecision(v, at, a.Precision)
	validateBounds(v, at, a.Rules.Min, a.Rules.Max)
}

func (a Float[M]) lowerAccessor(name string) ir.Field {
	f := head(name, a.Label, ir.KindFloat)
	f.Rules, f.Placeholder = lowerNumberRules(a.Rules, a.Store != nil), a.Placeholder
	f.Get, f.Num = floatReads(a.Load, a.Precision)
	f.Show = shown(a.Label, f.Get, a.Format, func(m any) (float64, bool) { return a.Load(m.(M)), true })
	f.Set = setter(a.Store, parseFloat)
	f.Unset = unsetter(a.Store)
	return f
}

// validateAccessor checks a group, which is for the places that compose form fields: a group in a group is refused, as is one that is a list's headline, and the accessors
// in it are checked as they would be beside it.
func (g Group[M]) validateAccessor(v *viewValidator, at string, site accessorSite, seen map[string]bool) {
	switch {
	case site.nested:
		v.add(ErrMisplaced, at+" nests a Group in a Group", "Flatten it; groups are one level deep.")
		return
	case site.headline:
		v.add(ErrMisplaced, at+" is a Group", "A group composes form fields; an item has one headline.")
		return
	case !site.allowGroup:
		v.add(ErrMisplaced, at+" is a Group in "+site.where,
			"Groups compose form fields; a nested group has no meaning in a table cell. List the accessors directly.")
	}
	inner := site
	inner.nested = true
	for i, child := range g {
		checkAccessor[M](v, child, fmt.Sprintf("%s[%d]", at, i), inner, seen)
	}
}

func (g Group[M]) lowerAccessor(name string) ir.Field {
	return ir.Field{Name: name, Group: lowerAccessors[M](g, name+"_")}
}

func (a Select[M, V]) validateAccessor(v *viewValidator, at string, site accessorSite, seen map[string]bool) {
	validateValue(v, at, site, seen, a.Label, a.Load == nil, "func(M) []V, V being the type of the values")
	validateSelect(v, at, a)
}

func (a Select[M, V]) lowerAccessor(name string) ir.Field {
	f := head(name, a.Label, ir.KindString)
	f.Display, f.Multi, f.Rules = ir.DisplaySelect, a.Multi, ir.Rules{Required: a.Required}
	for _, o := range a.Options {
		f.Choices = append(f.Choices, ir.Choice{Value: string(o.Value), Label: o.Label, Tone: ir.Tone(o.Tone)})
		f.Options = append(f.Options, string(o.Value))
	}
	if a.LoadOptions != nil {
		f.Options = []string{} // a fixed set, which is read for each request
		f.ChoicesFor = func(ctx context.Context) ([]ir.Choice, error) {
			options, err := a.LoadOptions(ctx)
			choices := make([]ir.Choice, len(options))
			for i, o := range options {
				choices[i] = ir.Choice{Value: string(o.Value), Label: o.Label, Tone: ir.Tone(o.Tone)}
			}
			return choices, err
		}
	}
	f.Get = func(m any) string {
		values := a.Load(m.(M))
		parts := make([]string, len(values))
		for i, v := range values {
			parts[i] = string(v)
		}
		return strings.Join(parts, ir.ListSep)
	}
	f.Set = setter(a.Store, func(raw string) ([]V, error) {
		parts := ir.SplitValues(raw)
		values := make([]V, len(parts))
		for i, p := range parts {
			values[i] = V(p)
		}
		return values, nil
	})
	f.Unset = unsetter(a.Store)
	return f
}

// SelectLike is a [Select] of any type of value, which is what a place that takes one is given when it is not about the type: the badge of a [List] or of [Cards]. Only a Select is one.
type SelectLike[M any] interface {
	Accessor[M]
	badge() badgeShape
}

// badgeShape is what a List says of its badge that is not about its values: whether it was given a source, whether it could store, and whether it was given anything at all.
type badgeShape struct{ load, store, any bool }

func (a Select[M, V]) badge() badgeShape {
	return badgeShape{load: a.Load != nil, store: a.Store != nil, any: a.Label != "" || len(a.Options) > 0 || a.Multi}
}

// validateAccessor checks a URL, which says the same on every row, so it is a column and not a headline, and which is a link of its own, so it is not the first column of a table whose
// rows are links or buttons.
func (a URL[M]) validateAccessor(v *viewValidator, at string, site accessorSite, seen map[string]bool) {
	if site.headline {
		v.add(ErrMisplaced, at+" is a URL", "A URL says the same on every row. Make the headline a String, and put where the item is in Open: a Link for a page of this app, or an Href for an address.")
		return
	}
	validateValue(v, at, site, seen, a.Label, a.Load == nil, "func(M) string, returning the address")
	if site.rowClick && site.first {
		v.add(ErrMisplaced, "a Table's first column is a URL, but its RowClick is there",
			"The row's own link or button covers the first column, and a link cannot hold a link: put the URL in another column.")
	}
}

func (a URL[M]) lowerAccessor(name string) ir.Field {
	f := head(name, a.Label, ir.KindString)
	f.Display = ir.DisplayLink
	f.Get = func(m any) string {
		if a.Text != "" && a.Load(m.(M)) != "" {
			return a.Text
		}
		return a.Load(m.(M))
	}
	f.Link = func(m any) string {
		if u := a.Load(m.(M)); validURL(u) {
			return u
		}
		return ""
	}
	return f
}

func (a Slider[M]) validateAccessor(v *viewValidator, at string, site accessorSite, seen map[string]bool) {
	validateValue(v, at, site, seen, a.Label, a.Load == nil, "func(M) float64")
	validateSlider(v, at, a.Min, a.Max, a.StepSize)
}

func (a Slider[M]) lowerAccessor(name string) ir.Field {
	lo, hi := a.Min, a.Max
	f := head(name, a.Label, ir.KindFloat)
	f.Display, f.Min, f.Max, f.Rules = ir.DisplaySlider, lo, hi, ir.Rules{Min: &lo, Max: &hi}
	step := a.StepSize
	if step == 0 && a.Store != nil {
		// A range input moves in steps, and without one of its own submits whatever the pointer was
		// over, 81.6719540426991, which is not a value anyone chose.
		step = defaultStep(lo, hi)
	}
	f.Get, f.Num = sliderReads(a.Load, lo, step)
	if a.Store != nil {
		f.Rules.Step = step
	}
	f.Set = setter(a.Store, parseFloat)
	f.Unset = unsetter(a.Store)
	return f
}

func (a Bool[M]) validateAccessor(v *viewValidator, at string, site accessorSite, seen map[string]bool) {
	validateValue(v, at, site, seen, a.Label, a.Load == nil, "func(M) bool")
}

func (a Bool[M]) lowerAccessor(name string) ir.Field { return lowerBool(a, name) }

// ------------------------------------------------------------------- lower

func lowerAccessors[M any](accs []Accessor[M], prefix string) []ir.Field {
	out := make([]ir.Field, len(accs))
	for i, acc := range accs {
		out[i] = fieldOf[M](acc, prefix+strconv.Itoa(i))
	}
	return out
}

// fieldOf is an accessor as the IR holds it: what it says of itself (lowerAccessor, which is the one place Store becomes Set), and what it says besides its value.
// validateAccessor has run, so a nil accessor cannot reach here.
func fieldOf[M any](acc Accessor[M], name string) ir.Field {
	if acc == nil {
		return ir.Field{Name: name}
	}
	f := acc.lowerAccessor(name)
	m := acc.meta()
	f.NoSort, f.NoFilter, f.Help = m.NoSort, m.NoFilter, m.Help
	if m.ID != "" {
		f.Key = m.ID
	}
	return f
}

// head is what every field starts with: its name, its label, the key the address names it by,
// and its kind.
func head(name, label string, kind ir.ValueKind) ir.Field {
	return ir.Field{Name: name, Label: label, Key: args.Slug(label), Kind: kind}
}

// setter is the Set of a field: the raw text is read as a T, then stored. A nil store makes no
// Set, which is what makes a field read-only. What went wrong in reading is not said: the form
// answers every unreadable value alike.
func setter[M, T any](store func(*M, T), parse func(string) (T, error)) func(any, string) error {
	if store == nil {
		return nil
	}
	return func(m any, raw string) error {
		v, err := parse(raw)
		if err != nil {
			return err
		}
		store(m.(*M), v)
		return nil
	}
}

// unsetter is the Unset of a field: the zero value of its type, stored. It is what an input that was emptied means.
func unsetter[M, T any](store func(*M, T)) func(any) {
	if store == nil {
		return nil
	}
	return func(m any) {
		var zero T
		store(m.(*M), zero)
	}
}

func parseFloat(raw string) (float64, error) { return strconv.ParseFloat(strings.TrimSpace(raw), 64) }

// floatReads are the Get and Num of a float: the text, with Precision decimals or the shortest
// exact form for zero, and the number.
func floatReads[M any](load func(M) float64, precision int) (get func(any) string, num func(any) float64) {
	prec := -1
	if precision > 0 {
		prec = precision
	}
	return func(m any) string { return strconv.FormatFloat(load(m.(M)), 'f', prec, 64) },
		func(m any) float64 { return load(m.(M)) }
}

// defaultStep is the step of a slider that has none: the power of ten that makes at least a hundred steps of its range.
func defaultStep(lo, hi float64) float64 { return math.Pow10(int(math.Floor(math.Log10(hi-lo))) - 2) }

// sliderReads are the Get and Num of a slider: the value as the nearest step from lo, which is where a range input
// puts it, with the decimals of the step, or in its shortest exact form for no step.
func sliderReads[M any](load func(M) float64, lo, step float64) (get func(any) string, num func(any) float64) {
	decimals := -1
	if step > 0 {
		decimals = 0
		if s := strconv.FormatFloat(step, 'f', -1, 64); strings.Contains(s, ".") {
			decimals = len(s) - strings.IndexByte(s, '.') - 1
		}
	}
	return func(m any) string {
			v := load(m.(M))
			if step > 0 {
				v = lo + math.Round((v-lo)/step)*step
			}
			return strconv.FormatFloat(v, 'f', decimals, 64)
		},
		func(m any) float64 { return load(m.(M)) }
}

func lowerStringRules(r StringRules, required bool) ir.Rules {
	out := ir.Rules{
		Required: required, MinLen: r.MinLen, MaxLen: r.MaxLen,
		StartsWith: r.StartsWith, EndsWith: r.EndsWith, Contains: r.Contains,
		NotStartsWith: r.NotStartsWith, NotEndsWith: r.NotEndsWith, NotContains: r.NotContains,
	}
	if r.Pattern != nil {
		// Recompiled rather than threaded through from validate: it may repeat
		// work, but it never repeats a decision. validate proved it compiles.
		out.Pattern, _ = rules.Compile(r.Pattern.Expr, r.Pattern.Message)
	}
	return out
}

func lowerNumberRules[T int | float64](r NumberRules[T], required bool) ir.Rules {
	out := ir.Rules{Required: required}
	if r.Min != nil {
		f := float64(*r.Min)
		out.Min = &f
	}
	if r.Max != nil {
		f := float64(*r.Max)
		out.Max = &f
	}
	return out
}

// labelOf is the label of an accessor, for a FieldError and a column's name. A nil accessor and a
// Group have none.
func labelOf[M any](acc Accessor[M]) string {
	if acc == nil {
		return ""
	}
	return acc.label()
}

// shown is how a field reads where it is only read, from the application's Format, or nil when it
// has none. value reads the field's value in the form Format takes, and says whether there is
// one: a value that is not one is shown as it is without a Format. A Format that panics is logged,
// to the logger of the app that is answering, and the value is shown that way too, so a bug in a formatter is a plain value and not a page
// that cannot be drawn.
func shown[T any](label string, plain func(any) string, format func(T) string, value func(any) (T, bool)) func(context.Context, any) string {
	if format == nil {
		return nil
	}
	return func(ctx context.Context, m any) (text string) {
		defer func() {
			if r := recover(); r != nil {
				ir.LoggerFrom(ctx).ErrorContext(ctx, "webui: a Format panicked, so the value is shown as it is", "column", label, "panic", r)
				text = plain(m)
			}
		}()
		if v, ok := value(m); ok {
			return format(v)
		}
		return plain(m)
	}
}

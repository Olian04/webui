package ir

import (
	"context"
	"errors"
	"fmt"
	"iter"
	"regexp"
	"strings"

	"github.com/Olian04/webui/pkg/lang"
)

// Field is one accessor, lowered. The same Field can render as a table cell
// or a form input. Decorators from the declaration are flattened into it.
type Field struct {
	// Name is the stable form-control name, derived from position ("f0", "f0_1"
	// inside a group; "c0" for a table column). It never comes from user input.
	Name  string
	Label string
	Kind  ValueKind // KindString, KindInt or KindFloat: what an accessor holds
	Group []Field   // non-empty means a group; Get and Set are then nil

	// Get formats the value for display and for echoing into an input. Set
	// parses and assigns to a *model, and is nil for a read-only accessor,
	// which is what a missing Store lowers to.
	Get func(model any) string
	Set func(model any, raw string) error

	// Num is the value as a number, for a numeric column, which a table sorts and
	// filters as a number and not as the text Get shows. Nil for any other kind.
	Num func(model any) float64

	// Show is the text a person reads where the value is only read: a table cell, a field that
	// cannot be edited, and what the search looks in. Nil means Get. It is how an application
	// says a size reads "1.5 GiB" while the column sorts, filters and exports on the number:
	// nothing but what is shown reads it. It is given the context of the request, which carries the app's logger
	// (see [LoggerFrom]) for a Format that panics.
	Show func(ctx context.Context, model any) string

	Rules Rules

	Key         string // the name the address gives the column: its accessor's ID, or its label lower-cased with dashes; what Query.Sort carries
	Placeholder string // from the accessor

	// Options is the fixed set of values a column can hold, when it has one: a
	// table's filter offers exactly these, as a multi-select. Nil means free
	// text, which a table's filter takes as typed. For a DisplaySelect it is the
	// values of Choices, in their order.
	Options []string

	// Link is the address of a DisplayLink field, "" when the value is not one that
	// may be a link, which is then shown as plain text.
	Link func(model any) string

	// OpenSet says the column's values are not declared but are whatever its rows
	// hold, for a table whose rows the library holds in full: its filter is a
	// multi-select of the values present, whatever they are, and matches the rows
	// holding any of those chosen.
	OpenSet bool

	// Display is how the value is shown. Text is the default.
	Display Display

	// Choices is, for a DisplaySelect, the values it can hold in the order the author gave
	// them, each with what it says and its tone. It may be empty for a read-only select whose
	// values are whatever its rows hold. Multi says it holds any number of them: Get then
	// returns the values joined by ListSep, and Set is handed them joined the same way.
	Choices []Choice
	Multi   bool

	// NoSort and NoFilter leave a column out of the table's sort and of its filters: its header has no sort link or
	// no filter, and the address cannot ask for one. A form ignores them.
	NoSort, NoFilter bool

	// ChoicesFor, when a select has it, reads Choices (and Options, the values of them) when a request is
	// answered, from whatever the app keeps them in: until it has been read there are none, and Options is
	// the empty set, so that the column is known to have a fixed one. A field is shared by every request, so
	// it is not filled in: see [ResolveChoices].
	ChoicesFor func(ctx context.Context) ([]Choice, error)

	// Secret says the value is never read back: Get returns "", the form never echoes what was typed, and an empty
	// submission leaves what is stored as it is.
	Secret bool

	// Stored says whether a Secret has a value, for a model: the one thing about it that the page is told, so that it can say
	// there is one (as a row of bullets) without saying what it is. Nil for a field that is not a Secret.
	Stored func(model any) bool

	// Multiline says the text is of more than one line: a text area, and a cell that shows the first lines. A line break in
	// what is submitted is "\n", whatever the browser sent.
	Multiline bool

	// Help is what the field is for, in the popover beside its label in a form; "" for none.
	Help string

	// Country is the country a phone number is taken to be of when none is chosen, by its ISO code, or "" for none.
	Country string

	// DateOnly says a moment is a date: the input picks a day, and not a time, and the day is read, shown and stored as midnight
	// UTC. It is set only for DisplayTime.
	DateOnly bool

	// Nullable says the value may be absent: Get is "" for none, Num is NaN, an emptied input is set to nothing and not left
	// as it was, and where it is only read it says so with a dash. A Bool, which is held as a select, is one.
	Nullable bool

	// Bool says the select holds a bool, which a file of it writes as true, false or null, and not as a list of words.
	Bool bool

	// Switch says a Bool that cannot be absent is edited with a toggle switch and not a select: an off one is not sent, and an absent value is false.
	Switch bool

	// Unset writes the zero value of the field's type to the model it is given, a pointer, for a field that has a
	// Set: what an input that was emptied means. Nil for a field that is read-only.
	Unset func(model any)

	// File is set for a field that holds a file: what it accepts, and how it is stored. Its Get is the stored file's name and its
	// Link its address, so that it reads as a link where it is only read.
	File *FileSpec

	Min float64 // DisplaySlider: the range, also in Rules for a writable one
	Max float64

	// Trend is set for a DisplayTrend field: the points it draws and the change it states.
	Trend *Trend

	// Language is the language of a DisplayCode field's text, which the server colours it as.
	Language lang.Language

	// Origins are the origins a picture in a DisplayMarkdown field's text may be fetched from besides this site, each as markdown.Origin writes it.
	Origins []string

	// Rows is the height of a DisplayCode field's code in lines where it is drawn in a form, a list or cards: at most this many, and it scrolls past them. 0 is the default.
	Rows int

	// Code is set for a DisplayCode field that is edited, as a Form's is when it is a code editor: the language the editor highlights, the service that covers it and what the service is
	// given. Nil for a field that is only read. Like an Editor's, it goes only to a visitor who may edit.
	Code *Editor
}

// DefaultCodeRows is the height of the code of a Code field, in lines, for none: a placeholder, not a reasoned default.
const DefaultCodeRows = 8

// CodeRows is the height of a Code field's code in lines: its Rows, or the default for none.
func (f Field) CodeRows() int {
	if f.Rows > 0 {
		return f.Rows
	}
	return DefaultCodeRows
}

// Trend is a small chart of a list of numbers and, beside it, a change as a percent. Either may be absent for a model.
type Trend struct {
	// Read reads a model once, for the app's Load is called once for what a cell draws and not once for each part of it.
	Read func(model any) TrendReading

	// Lower says a lower value is the better one (a response time), so a fall is drawn as good and a rise as bad.
	Lower bool
}

// TrendReading is what a trend says of one model.
type TrendReading struct {
	// Points are the points to draw, in order, with those that are not numbers left out. A line marks its last point. No points draws no chart.
	Points []float64

	// Describe is the chart in words, for a reader who cannot see it: what it is, how many values, from where to where.
	Describe string

	// Change is the change as it is written, "+4.40%", and Sign is which way it moved as written: -1, 0 or 1, so that the text, the arrow and the
	// colour agree. HasChange is false when the model has none, and the text is then not shown.
	Change    string
	Sign      int
	HasChange bool
}

// Writable is whether the field can be changed by a submission: it has a Set, or it is a file that has a Store.
func (f Field) Writable() bool {
	return f.Set != nil || (f.File != nil && f.File.Store != nil)
}

// ListSep joins the values of a field that holds several, and of a parameter that may repeat,
// into one string. It is a control character, so it cannot be typed into a field and no value
// contains it.
const ListSep = "\x1f"

// Choice is one value a select can hold: what is stored, what it says, and how it is drawn.
type Choice struct {
	Value string
	Label string // what it says; the value when it is empty
	Tone  Tone
}

// Flatten is the fields of fs that are not groups, in order, with the fields of a group in the
// place of the group.
func Flatten(fs []Field) iter.Seq[Field] {
	return func(yield func(Field) bool) {
		for _, f := range fs {
			if len(f.Group) == 0 {
				if !yield(f) {
					return
				}
				continue
			}
			for inner := range Flatten(f.Group) {
				if !yield(inner) {
					return
				}
			}
		}
	}
}

// Shown is the text that a value is read as: Show, else Get.
func (f Field) Shown(ctx context.Context, row any) string {
	if f.Show != nil {
		return f.Show(ctx, row)
	}
	return f.Get(row)
}

// Values are the values a DisplaySelect field holds in a row: what Get returns, split.
func (f Field) Values(row any) []string { return SplitValues(f.Get(row)) }

// SplitValues is a select's values, as Get holds them joined by ListSep. An empty one is none.
func SplitValues(joined string) []string {
	if joined == "" {
		return nil
	}
	return strings.Split(joined, ListSep)
}

// Choice is the choice a value is, if the field declares one.
func (f Field) Choice(value string) (Choice, bool) {
	for _, c := range f.Choices {
		if c.Value == value {
			return c, true
		}
	}
	return Choice{}, false
}

// ToneOf is the tone a value is drawn in: the one its choice has, or neutral for a value the field does
// not declare.
func (f Field) ToneOf(value string) Tone {
	c, _ := f.Choice(value)
	return c.Tone
}

// LabelOf is what a value says: its choice's label, or the value itself.
func (f Field) LabelOf(value string) string {
	if c, ok := f.Choice(value); ok && c.Label != "" {
		return c.Label
	}
	return value
}

// Display is how a field shows its value, in a table cell and in a form.
type Display uint8

// The displays.
const (
	DisplayText     Display = iota
	DisplaySelect           // badges when read, a choice from a list when writable
	DisplaySlider           // a bar when read-only, a range input when writable
	DisplayLink             // a link: Get is the text it shows, and Link its address
	DisplayTime             // a moment: Get is "2006-01-02 15:04" in UTC, or a date alone, and Num is Unix seconds
	DisplayTrend            // a small chart of a list of numbers and a change as a percent, drawn where they are read; Trend says. Num is the change, NaN for none
	DisplayCode             // code: Get is the text, which is sorted, filtered and exported as it is, and is drawn coloured as Language says, where it is read
	DisplayMarkdown         // markdown: Get is the text, which is sorted, filtered and exported as it is, and is drawn set as markup in a form, and as the text in a table cell
)

// Ranged is whether a table filters the column by a minimum and a maximum, as it
// does a number, and sorts it by Num: a numeric column, or a moment.
func (f Field) Ranged() bool {
	return f.Kind == KindInt || f.Kind == KindFloat || f.Display == DisplayTime
}

// Tone is the semantic meaning of a badge. Its values are those of the public Tone, and of the renderer's, in the same order (a test pins it), so a conversion between them is the one that
// the type allows.
type Tone uint8

// The tones (neutral is the zero value).
const (
	ToneNeutral Tone = iota
	ToneOK
	ToneWarning
	ToneCritical
)

// Rules is one struct for every value kind. pkg/webui guarantees only the
// applicable parts are set, so downstream renders unconditionally.
type Rules struct {
	Required bool

	MinLen int // strings; 0 means no minimum
	MaxLen int // strings; 0 means no maximum

	// What the text of a string must, or must not, start with, end with and contain; "" means no constraint. A value
	// holds them all, and case matters.
	StartsWith, EndsWith, Contains          string
	NotStartsWith, NotEndsWith, NotContains string

	Min *float64 // numbers; nil means unbounded
	Max *float64 // numbers; nil means unbounded

	// Step is a number that is one of a step from its minimum, such as a slider's, or 0 for any number.
	Step float64

	// Format is what kind of text a string is, which the browser draws an input of its own for and the server checks, or ""
	// for text of any kind.
	Format Format

	Pattern *Pattern
}

// Format is a kind of text that has an input of its own: its value is the type attribute of the input.
type Format string

// The formats.
const (
	FormatEmail Format = "email"
	FormatURL   Format = "url"
	FormatTel   Format = "tel"
	FormatColor Format = "color"
)

// Pattern is an expression with the message shown when it fails. It runs twice, in Go on the server and in the
// browser as the pattern attribute, and Go's regexp and JavaScript's differ, so it is written in the syntax that both
// read alike (see rules.Compile). pkg/webui compiled it while lowering; it is valid here.
//
// Expr is for Go: anchored, because the whole value must match, which is what an HTML pattern attribute does, so that
// the browser and the server agree, and with what a browser reads differently written as the browser reads it. Source is
// the expression as the user wrote it, for the attribute.
type Pattern struct {
	Expr    *regexp.Regexp
	Source  string
	Message string
}

// ReadsChoices is whether any of the fields reads its choices from the application, which is whether [ResolveChoices] has anything to call.
func ReadsChoices(fields []Field) bool {
	for _, f := range fields {
		if f.ChoicesFor != nil || ReadsChoices(f.Group) {
			return true
		}
	}
	return false
}

// ResolveChoices returns the fields with the choices of each select that reads them, as they are now. It copies what it
// changes, and returns fields itself when no field reads its choices, which is nearly always. A source that fails, or
// that names a value that is empty, holds the separator or is named twice, fails the request: it is the app's.
func ResolveChoices(ctx context.Context, fields []Field) ([]Field, error) {
	var out []Field
	for i, f := range fields {
		r, err := f.resolved(ctx)
		if err != nil {
			return nil, err
		}
		if r == nil {
			continue
		}
		if out == nil {
			out = append([]Field(nil), fields...)
		}
		out[i] = *r
	}
	if out == nil {
		return fields, nil
	}
	return out, nil
}

// The ways the options that a field loads are refused.
var (
	errOptionNoValue   = errors.New("it has no Value")
	errOptionControl   = errors.New("its Value has a control character in it")
	errOptionDuplicate = errors.New("it is listed twice")
)

// resolved is the field with its choices read, or nil when it has nothing to read.
func (f Field) resolved(ctx context.Context) (*Field, error) {
	if len(f.Group) > 0 {
		group, err := ResolveChoices(ctx, f.Group)
		if err != nil || len(group) == 0 || &group[0] == &f.Group[0] {
			return nil, err
		}
		f.Group = group
		return &f, nil
	}
	if f.ChoicesFor == nil {
		return nil, nil
	}
	choices, err := f.ChoicesFor(ctx)
	if err != nil {
		return nil, fmt.Errorf("the options of %q: %w", f.Label, err)
	}
	seen := make(map[string]bool, len(choices))
	f.Choices, f.Options = choices, make([]string, 0, len(choices))
	for i, c := range choices {
		switch {
		case c.Value == "":
			return nil, fmt.Errorf("the options of %q: option %d: %w", f.Label, i, errOptionNoValue)
		case strings.Contains(c.Value, ListSep):
			return nil, fmt.Errorf("the options of %q: option %d, %q: %w", f.Label, i, c.Value, errOptionControl)
		case seen[c.Value]:
			return nil, fmt.Errorf("the options of %q: %q: %w", f.Label, c.Value, errOptionDuplicate)
		}
		seen[c.Value] = true
		f.Options = append(f.Options, c.Value)
	}
	return &f, nil
}

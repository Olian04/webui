package webui

import (
	"errors"
	"fmt"

	"github.com/Olian04/webui/internal/ir"
	"github.com/Olian04/webui/internal/phone"
	"github.com/Olian04/webui/internal/rules"
)

// Email projects a string field of M that holds an email address. The browser draws an email input, which has the right keyboard
// on a phone and refuses a value that is not an address, in the words that the server uses; and the server checks it again.
// It is held to the HTML standard's grammar, which is what the browser holds it to, and is looser than the RFCs: "a@b" is an
// address. Otherwise it is a [String], with the rules and the Placeholder of one, but not a Secret or a text area, which are inputs of their own.
type Email[M any] struct {
	// Label is the column header and the input's label. In a table it also names the
	// column in the address, unless an ID does.
	Label string

	// ID is the column's identity, which outlives its label: wherever the column has to be named apart from its text (a saved link to the table sorted
	// or filtered by it, and what a source is asked about it) the ID names it, and the label in lower case with dashes does when there is none. Reword
	// or translate the label and the column is still the same column to every link that was saved if it has an ID. It is lower-case letters, digits and
	// single dashes, and no other column of the table has it. It does nothing outside a table.
	ID string

	// Load reads the address from the model. An empty one is no value.
	Load func(M) string

	// Store writes the submitted address to the model. Without it the field is read-only.
	Store func(*M, string)

	// Required refuses an empty submission: an input left empty is an error that says so, and the browser asks for a value before it sends.
	Required bool

	// Rules are checked in the browser and again on the server.
	Rules StringRules

	// Placeholder is shown in the input while it is empty.
	Placeholder string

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

func (a Email[M]) label() string { return a.Label }

func (a Email[M]) meta() accessorMeta {
	return accessorMeta{NoSort: a.NoSort, NoFilter: a.NoFilter, Help: a.Help, ID: a.ID}
}

// Phone projects a string field of M that holds a phone number. The browser draws a telephone input, which has a keypad on a phone and
// checks nothing; the server checks that it is digits with the punctuation that numbers are written with ("+46 8 123 45", "(08) 123-45",
// "0701234567 x12"), and at least one digit. There is no grammar for phone numbers, so it is not stricter than that.
// A number written with a country code ("+46 70 123 45 67") is stored as E.164, "+46701234567", with no spaces: one
// form of each number to search, compare and dial. A number without one is stored as it was typed. The input is
// split in two: a selector of the country calling code, and the national number, which script spaces for reading as it is
// typed (see DefaultCountry); the server makes the one number of them. Otherwise it is a [String].
type Phone[M any] struct {
	// Label is the column header and the input's label. In a table it also names the
	// column in the address, unless an ID does.
	Label string

	// ID is the column's identity, which outlives its label: wherever the column has to be named apart from its text (a saved link to the table sorted
	// or filtered by it, and what a source is asked about it) the ID names it, and the label in lower case with dashes does when there is none. Reword
	// or translate the label and the column is still the same column to every link that was saved if it has an ID. It is lower-case letters, digits and
	// single dashes, and no other column of the table has it. It does nothing outside a table.
	ID string

	// Load reads the number from the model. An empty one is no value.
	Load func(M) string

	// Store writes the submitted number to the model. Without it the field is read-only.
	Store func(*M, string)

	// Required refuses an empty submission: an input left empty is an error that says so, and the browser asks for a value before it sends.
	Required bool

	// Rules are checked in the browser and again on the server, on the number as it is sent. With script that is E.164,
	// which has no spaces and starts with "+", and the browser leaves the length and the pattern to the server: what is
	// typed there is the national number.
	Rules StringRules

	// Placeholder is shown in the input while it is empty.
	Placeholder string

	// DefaultCountry is the country that the selector starts at when the field has no number, by its ISO 3166 alpha-2
	// code ("SE"). Without it the server takes the country of the visitor's Accept-Language, when that is in the list,
	// and otherwise leaves it to the visitor. A number that is there is shown with the country its code says.
	DefaultCountry string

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

func (a Phone[M]) label() string { return a.Label }

func (a Phone[M]) meta() accessorMeta {
	return accessorMeta{NoSort: a.NoSort, NoFilter: a.NoFilter, Help: a.Help, ID: a.ID}
}

// Website projects a string field of M that holds a web address, to be typed: the browser draws a web address input and refuses a value
// that is not an address. Read, it is text; [URL] is the accessor that links. The server holds the value to more than the browser does,
// which accepts any address with a scheme, "javascript:" among them: it is an http or https address with a host, since what is stored
// is likely to be linked, and the rules popover says so. Otherwise it is a [String].
type Website[M any] struct {
	// Label is the column header and the input's label. In a table it also names the
	// column in the address, unless an ID does.
	Label string

	// ID is the column's identity, which outlives its label: wherever the column has to be named apart from its text (a saved link to the table sorted
	// or filtered by it, and what a source is asked about it) the ID names it, and the label in lower case with dashes does when there is none. Reword
	// or translate the label and the column is still the same column to every link that was saved if it has an ID. It is lower-case letters, digits and
	// single dashes, and no other column of the table has it. It does nothing outside a table.
	ID string

	// Load reads the address from the model. An empty one is no value.
	Load func(M) string

	// Store writes the submitted address to the model. Without it the field is read-only.
	Store func(*M, string)

	// Required refuses an empty submission: an input left empty is an error that says so, and the browser asks for a value before it sends.
	Required bool

	// Rules are checked in the browser and again on the server.
	Rules StringRules

	// Placeholder is shown in the input while it is empty.
	Placeholder string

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

func (a Website[M]) label() string { return a.Label }

func (a Website[M]) meta() accessorMeta {
	return accessorMeta{NoSort: a.NoSort, NoFilter: a.NoFilter, Help: a.Help, ID: a.ID}
}

// ColorPicker projects a string field of M that holds a colour, "#rrggbb", chosen with the browser's picker. A picker cannot be empty: a field
// whose Load returns nothing shows black, and a submission always holds a colour, so it has no Required, and no rule of the length
// or the text of a string. The server checks that what is submitted is "#" and six hex digits.
type ColorPicker[M any] struct {
	// Label is the column header and the input's label. In a table it also names the
	// column in the address, unless an ID does.
	Label string

	// ID is the column's identity, which outlives its label: wherever the column has to be named apart from its text (a saved link to the table sorted
	// or filtered by it, and what a source is asked about it) the ID names it, and the label in lower case with dashes does when there is none. Reword
	// or translate the label and the column is still the same column to every link that was saved if it has an ID. It is lower-case letters, digits and
	// single dashes, and no other column of the table has it. It does nothing outside a table.
	ID string

	// Load reads the color from the model, as "#rrggbb".
	Load func(M) string

	// Store writes the chosen color to the model. Without it the field is read-only.
	Store func(*M, string)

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

func (a ColorPicker[M]) label() string { return a.Label }

func (a ColorPicker[M]) meta() accessorMeta {
	return accessorMeta{NoSort: a.NoSort, NoFilter: a.NoFilter, Help: a.Help, ID: a.ID}
}

// validateTextRules checks what the rules of a text say of themselves: that the pattern can be read by both engines, that the lengths
// agree, and that no value could satisfy them all.
func validateTextRules(v *viewValidator, at string, r StringRules) {
	if p := r.Pattern; p != nil {
		if _, err := rules.Compile(p.Expr, p.Message); err != nil {
			fix := "Rewrite the pattern in RE2 syntax."
			if pe, ok := errors.AsType[*rules.PatternError](err); ok {
				fix = pe.Fix
			}
			v.addCause(ErrInvalid, err, fmt.Sprintf("%s: %v", at, err), fix)
		}
	}
	if r.MinLen < 0 || r.MaxLen < 0 || (r.MaxLen > 0 && r.MinLen > r.MaxLen) {
		v.add(ErrConflict, at+" has inconsistent length rules", "MinLen and MaxLen must be non-negative with MinLen <= MaxLen.")
	}
	for _, p := range rules.Unsatisfiable(lowerStringRules(r, false)) {
		v.add(ErrInvalid, at+": "+p[0], p[1])
	}
}

// lowerFormatted is a string field of a kind of text that has an input of its own, as the IR holds it.
func lowerFormatted[M any](name, label string, format ir.Format, required bool, r StringRules, placeholder string, load func(M) string, store func(*M, string)) ir.Field {
	f := head(name, label, ir.KindString)
	f.Rules, f.Placeholder = lowerStringRules(r, required), placeholder
	f.Rules.Format = format
	f.Get = func(m any) string { return load(m.(M)) }
	parse := func(raw string) (string, error) { return raw, nil }
	if format == ir.FormatTel {
		parse = func(raw string) (string, error) { return phone.Normalize(raw), nil } // E.164 for a number with a code
	}
	f.Set = setter(store, parse)
	f.Unset = unsetter(store)
	return f
}

// ------------------------------------------------- the accessors of this file, each as it is checked and lowered

func (a Email[M]) validateAccessor(v *viewValidator, at string, site accessorSite, seen map[string]bool) {
	validateValue(v, at, site, seen, a.Label, a.Load == nil, "func(M) string")
	validateTextRules(v, at, a.Rules)
}

func (a Email[M]) lowerAccessor(name string) ir.Field {
	return lowerFormatted(name, a.Label, ir.FormatEmail, a.Required, a.Rules, a.Placeholder, a.Load, a.Store)
}

func (a Phone[M]) validateAccessor(v *viewValidator, at string, site accessorSite, seen map[string]bool) {
	validateValue(v, at, site, seen, a.Label, a.Load == nil, "func(M) string")
	validateTextRules(v, at, a.Rules)
	if a.DefaultCountry != "" && !phone.Known(a.DefaultCountry) {
		v.add(ErrInvalid, fmt.Sprintf("%s has the unknown DefaultCountry %q", at, a.DefaultCountry), "Use the ISO 3166 alpha-2 code of a country, such as \"SE\" or \"US\", or leave it empty.")
	}
}

func (a Phone[M]) lowerAccessor(name string) ir.Field {
	f := lowerFormatted(name, a.Label, ir.FormatTel, a.Required, a.Rules, a.Placeholder, a.Load, a.Store)
	f.Country = a.DefaultCountry
	return f
}

func (a Website[M]) validateAccessor(v *viewValidator, at string, site accessorSite, seen map[string]bool) {
	validateValue(v, at, site, seen, a.Label, a.Load == nil, "func(M) string")
	validateTextRules(v, at, a.Rules)
}

func (a Website[M]) lowerAccessor(name string) ir.Field {
	return lowerFormatted(name, a.Label, ir.FormatURL, a.Required, a.Rules, a.Placeholder, a.Load, a.Store)
}

func (a ColorPicker[M]) validateAccessor(v *viewValidator, at string, site accessorSite, seen map[string]bool) {
	validateValue(v, at, site, seen, a.Label, a.Load == nil, `func(M) string, returning "#rrggbb"`)
}

func (a ColorPicker[M]) lowerAccessor(name string) ir.Field {
	return lowerFormatted(name, a.Label, ir.FormatColor, false, StringRules{}, "", a.Load, a.Store)
}

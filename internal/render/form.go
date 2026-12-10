package render

import (
	"cmp"
	"context"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/Olian04/webui/internal/ir"
	"github.com/Olian04/webui/internal/phone"
	c "github.com/Olian04/webui/internal/render/templates/components"
	"github.com/Olian04/webui/internal/rules"
	"github.com/a-h/templ"
)

// LoadedForm is a form with its model loaded. The runtime fills it.
type LoadedForm struct {
	Node *ir.Form
	Page *ir.Page

	// Path and Query are the page's current arguments, so a submission returns
	// to the address it came from.
	Path, Query map[string]string

	Model any

	// Values echoes what the user typed, by Field.Name, after a rejected
	// submission. A field with no entry shows the model's value. The echo is
	// raw input, not the model: otherwise the bad value disappears and the
	// form looks like it reset.
	Values map[string]string

	// Resubmitted is whether the form is drawn again after a submission that was refused: what the visitor typed is in it, whether Values echoes it or the
	// model holds it, and is nowhere else.
	Resubmitted bool

	// Languages is the Accept-Language the visitor sent, which a phone number that has no country starts at the country of.
	Languages string

	// Errors is the message for each rejected field, by label.
	Errors map[string]string

	// SubmitRefused is whether the viewer may not submit, whatever the Guard said of it. A viewer who
	// may not submit is offered a Back button in place of Save and Cancel.
	SubmitRefused bool

	// SubmitReason is why the viewer may not submit, in the words of the Guard that said Disabled, and "" when it said nothing (or the form is not refused).
	SubmitReason string

	// CancelHref is where Cancel, or Back, goes, "" for neither.
	CancelHref string

	Failed bool // Load failed: the panel says so, the page stands

	// Refusal is what the Load said the visitor may be told, when it was a refusal and not a failure.
	Refusal *ir.Refusal
}

// Editable is whether the visitor can change the text of a code editor: it has a Store,
// and they may submit. A viewer, or an editor whose guard refuses them, is read.
func (v LoadedForm) Editable() bool {
	return len(v.Node.Fields) > 0 && v.editable(v.Node.Fields[0])
}

// storedBullets is what a secret that has a value shows in its empty input: the same row of bullets whatever the value is, so
// that neither the value nor its length is in the page.
const storedBullets = "••••••••"

// fieldView is one input with everything the component needs resolved.
type fieldView struct {
	ID        string
	Name      string // empty for a read-only input: it is never submitted
	Field     ir.Field
	Value     string
	Error     string
	RuleLines []string
	Model     any // what the form loaded, which a link or a <time> element of the field reads
	ReadOnly  bool
	Type      string
	Rules     c.Rules

	// Placeholder is what the input shows while it is empty: the field's own, or for a secret that has a value the bullets.
	Placeholder string

	// Autocomplete is what the browser may fill the control in with: "new-password" for a secret, so it does not offer a
	// password that it has saved.
	Autocomplete string

	// Attrs are attributes for the input that script reads, such as the mark of a phone number.
	Attrs templ.Attributes

	// Autofocus is whether the page opens with the focus on this control: it is the first that was refused, so that a person who is told that something is
	// wrong is put at it, with the error read to them as what describes it.
	Autofocus bool

	// Phone is the country and the national number of an editable phone number, nil for any other field.
	Phone *c.PhoneInputProps

	// Stored is the file that the model holds, for a file field that is edited, and nil for none.
	Stored *ir.StoredFile

	// Thumb is where the small picture of the stored file is served, "" when it has none.
	Thumb string

	// Validity and Title are what an editable field tells the browser to say when it is refused: see [c.InputProps].
	Validity templ.Attributes
	Title    string
}

// editable is whether the visitor can change a field: it has a Store, and the
// form can be submitted by them. A form with no Submit, or whose Submit is refused
// to the visitor, is only read.
// firstInvalid is the label of the first field, in the order they are drawn, that was refused, "" when none was.
func (v LoadedForm) firstInvalid() string {
	if len(v.Errors) == 0 {
		return ""
	}
	for f := range ir.Flatten(v.Node.Fields) {
		if v.Errors[f.Label] != "" {
			return f.Label
		}
	}
	return ""
}

func (v LoadedForm) editable(f ir.Field) bool {
	return f.Writable() && v.Node.Submit != nil && !v.SubmitRefused
}

func (r *Renderer) fieldView(ctx context.Context, v LoadedForm, f ir.Field) fieldView {
	editable := v.editable(f)
	fv := fieldView{
		ID:        fieldID(v.Node.At, f.Name),
		Name:      f.Name,
		Field:     f,
		Error:     v.Errors[f.Label],
		RuleLines: ruleLines(f, editable),
		Model:     v.Model,
		ReadOnly:  !editable,
		Type:      "text",
		Rules:     htmlRules(f, editable),
	}
	fv.Validity, fv.Title = validity(f, editable)
	fv.Autofocus = editable && v.Errors[f.Label] != "" && v.firstInvalid() == f.Label
	if raw, ok := v.Values[f.Name]; ok {
		fv.Value = raw
	} else if f.Get != nil {
		fv.Value = f.Get(v.Model)
		if !editable && f.Show != nil {
			fv.Value = f.Shown(ctx, v.Model) // only read: as a person reads it, and not as it is held
		}
	}
	if fv.ReadOnly {
		fv.Name = ""
	}
	fv.Placeholder = f.Placeholder
	if f.Secret {
		fv.Value = "" // not even what was typed, in the form that answers a refusal
		if f.Stored != nil && f.Stored(v.Model) {
			fv.Placeholder = storedBullets // that there is one, and not what it is, nor how long
		}
	}
	if f.File != nil && editable {
		fv.Stored = f.File.Stored(v.Model)
		if r.ThumbPicture(ctx, v.Page, v.Node, f, fv.Stored) != nil {
			fv.Thumb = r.thumbHref(v, f, fv.Stored)
		}
		fv.Attrs = fileAttrs(f)
		if v.Values != nil {
			// A browser cannot fill a file chooser in, so a form that was refused has lost the file that was chosen.
			fv.RuleLines = append(fv.RuleLines, "Choose the file again")
		}
	}
	switch {
	case f.File != nil:
		fv.Type = "file"
	case fv.ReadOnly:
		// A number input shows its value in the viewer's locale ("0,67"), which is
		// right for typing and wrong for reading. A read-only field is only read.
	case f.Display == ir.DisplayTime:
		// A date and time picker, whose value is the moment in UTC to the second, not
		// the text a table shows. What was typed, after a rejection, stays as it was.
		fv.Type, fv.Rules.Step = "datetime-local", "1"
		if f.DateOnly {
			fv.Type, fv.Rules.Step = "date", ""
		}
		if _, typed := v.Values[f.Name]; !typed {
			fv.Value = momentInput(f, v.Model)
		}
	case f.Secret:
		fv.Type, fv.Autocomplete = "password", "new-password"
	case f.Rules.Format != "":
		fv.Type = string(f.Rules.Format)
		if f.Rules.Format == ir.FormatTel && editable {
			fv.Phone = phoneInput(v, f, fv)
		}
		if f.Rules.Format == ir.FormatColor && fv.Value == "" {
			fv.Value = "#000000" // a picker cannot be empty: a field with no color is black
		}
	case f.Kind == ir.KindInt:
		fv.Type, fv.Rules.Step = "number", "1"
	case f.Display == ir.DisplaySlider:
		// What the range beside it moves in, and what the server holds a value to.
		fv.Type, fv.Rules.Step = "number", num(f.Rules.Step)
	case f.Kind == ir.KindFloat:
		fv.Type, fv.Rules.Step = "number", "any"
	}
	return fv
}

// phoneCountries are the countries of a phone number's selector, by name, which is how a visitor looks for one.
var phoneCountries = sync.OnceValue(func() []phone.Country {
	all := slices.Clone(phone.All())
	slices.SortFunc(all, func(a, b phone.Country) int { return strings.Compare(a.Name, b.Name) })
	return all
})

// phoneInput is an editable phone number as the selector and the input that hold it. The number is held as E.164, or as the text that
// was typed after a rejection, and shows as the national number in the country it is of: the country that was chosen, which a
// rejected number keeps when it is not one that has its own, else the field's DefaultCountry, else the country of the visitor's
// language. The server does what script used to: script only spaces the digits as they are typed.
func phoneInput(v LoadedForm, f ir.Field, fv fieldView) *c.PhoneInputProps {
	national, iso := fv.Value, ""
	if country, rest, ok := phone.Split(fv.Value); ok {
		national, iso = phone.Spaced(country, rest), country.ISO
	} else if typed, ok := v.Values[f.Name+PhoneCountrySuffix]; ok {
		iso = typed // refused as it was typed, which is not a number that has its own country
	} else if fv.Value == "" {
		iso = cmp.Or(f.Country, phone.FromLanguages(v.Languages))
	}
	p := &c.PhoneInputProps{
		ID: fv.ID, Name: fv.Name, CCName: fv.Name + PhoneCountrySuffix, Value: national, Placeholder: f.Placeholder,
		Required: fv.Rules.Required, Invalid: fv.Error != "", Help: fv.hasHelp(),
	}
	for _, country := range phoneCountries() {
		groups := make([]string, len(country.Groups))
		for i, g := range country.Groups {
			groups[i] = strconv.Itoa(g)
		}
		p.Countries = append(p.Countries, c.PhoneCountry{
			ISO: country.ISO, Label: "+" + country.Code + " " + country.Name, Code: country.Code, Groups: strings.Join(groups, ","),
			Trunk: country.Trunk, Selected: country.ISO == iso,
		})
	}
	return p
}

// hasHelp is whether the field has the popover of help and rules beside its label, which is what describes its control (see c.Field).
func (fv fieldView) hasHelp() bool { return fv.Field.Help != "" || len(fv.RuleLines) > 0 }

// PhoneCountrySuffix is what a phone number's name has added to it for the name of the selector of its country.
const PhoneCountrySuffix = ".cc"

// choices are the options of an editable select, each with whether the field holds it: from what was
// typed, after a rejection, or from the model. A value the field holds that is not an option
// is not offered, and is dropped when it is saved.
func (fv fieldView) choices() []c.SelectChoice {
	held := ir.SplitValues(fv.Value)
	if !fv.Field.Multi && len(held) > 1 {
		held = held[:1] // a single select shows the first
	}
	out := make([]c.SelectChoice, len(fv.Field.Choices))
	for i, ch := range fv.Field.Choices {
		out[i] = c.SelectChoice{Value: ch.Value, Label: fv.Field.LabelOf(ch.Value), Selected: slices.Contains(held, ch.Value), Tone: c.Tone(fv.Field.ToneOf(ch.Value))}
	}
	return out
}

// momentInput is a moment as a date and time input holds it, in UTC, or "" when the
// field has none.
func momentInput(f ir.Field, model any) string {
	if f.Get(model) == "" {
		return ""
	}
	seconds := f.Num(model)
	if math.IsInf(seconds, 0) || math.IsNaN(seconds) {
		return ""
	}
	if f.DateOnly {
		return time.Unix(int64(seconds), 0).UTC().Format("2006-01-02")
	}
	return time.Unix(int64(seconds), 0).UTC().Format("2006-01-02T15:04:05")
}

// fieldID is unique in the document: a page may hold several forms.
func fieldID(at ir.Pos, name string) string {
	return strings.ReplaceAll(ViewID(at), ".", "-") + "-" + name
}

// validity is the words that a field is refused in, for the browser to say, and what a matching value looks like: the
// same as the server says beneath it (see [rules.Validity]), so a value that the browser refuses reads as one that the
// server would. A read-only field has none, and a moment is only ever missing.
//
// A field that has more than one condition on what the value is, the text rules and the pattern, has them as parts too: a
// pattern attribute is one expression, so the browser cannot say which of them a value fails, and script, given each
// with the words that the server says for it, finds the first that fails and says that one.
func validity(f ir.Field, editable bool) (attrs templ.Attributes, title string) {
	if !editable {
		return nil, ""
	}
	kind := f.Kind
	if f.Display == ir.DisplayTime || f.Display == ir.DisplaySelect {
		kind = ir.KindString
	}
	m := rules.Validity(f.Rules, kind)
	if f.Display == ir.DisplayTime || f.Display == ir.DisplaySelect {
		m = map[string]string{"valueMissing": m["valueMissing"]}
		if m["valueMissing"] == "" {
			m = nil
		}
	}
	for reason, message := range m {
		if attrs == nil {
			attrs = templ.Attributes{}
		}
		attrs["data-msg-"+kebab(reason)] = message
	}
	text := kind == ir.KindString && f.Display != ir.DisplayTime && f.Display != ir.DisplaySelect
	if ps := rules.Parts(f.Rules); text && rules.HasText(f.Rules) {
		msgs := make([]string, len(ps))
		for i, p := range ps {
			msgs[i] = p.Message
		}
		title = strings.Join(msgs, " ")
		if len(ps) > 1 {
			if attrs == nil {
				attrs = templ.Attributes{}
			}
			for i, p := range ps {
				attrs["data-part-"+strconv.Itoa(i)] = p.Expr
				attrs["data-part-"+strconv.Itoa(i)+"-msg"] = p.Message
			}
		}
	} else if p := f.Rules.Pattern; p != nil {
		title = p.Message
	}
	return attrs, title
}

// kebab is the name of a ValidityState property as an attribute name has it: "valueMissing" is "value-missing".
func kebab(name string) string {
	var b strings.Builder
	for _, r := range name {
		if unicode.IsUpper(r) {
			b.WriteByte('-')
			r = unicode.ToLower(r)
		}
		b.WriteRune(r)
	}
	return b.String()
}

// htmlRules is the one place ir.Rules becomes HTML constraint attributes. A
// read-only field carries none: it is never submitted, so a rule on it could
// only block the form.
func htmlRules(f ir.Field, editable bool) c.Rules {
	if !editable {
		return c.Rules{}
	}
	out := c.Rules{Required: f.Rules.Required, MinLen: f.Rules.MinLen, MaxLen: f.Rules.MaxLen, Min: f.Rules.Min, Max: f.Rules.Max}
	out.Pattern = rules.BrowserPattern(f.Rules)
	return out
}

// ruleLines is every constraint on an editable field, in words: what the
// information icon beside its label lists. A pattern is there by its message, which
// says what a matching value is, and which the field shows otherwise only when a
// value is refused. Required is not among them:
// the asterisk beside the label says it.
func ruleLines(f ir.Field, editable bool) []string {
	if !editable {
		return nil
	}
	var out []string
	if f.File != nil {
		out = append(out, rules.FileLines(f.File)...)
	}
	if f.Display == ir.DisplayTime {
		out = append(out, "Date and time in UTC")
		if f.DateOnly {
			out[len(out)-1] = "Date in UTC"
		}
	}
	if f.Rules.Format == ir.FormatURL {
		out = append(out, "A web address, http or https")
	}
	if f.Display == ir.DisplaySelect && f.Multi {
		out = append(out, "Hold Ctrl or ⌘ to choose more than one")
	}
	if f.Secret {
		out = append(out, "Leave empty to keep the current value")
	}
	for _, s := range []string{lengthRule(f.Rules), boundsRule(f.Rules), stepRule(f)} {
		if s != "" {
			out = append(out, s)
		}
	}
	out = append(out, rules.TextLines(f.Rules)...)
	if p := f.Rules.Pattern; p != nil && p.Message != "" {
		out = append(out, p.Message)
	}
	return out
}

// stepRule is what a slider moves in, when that is not already clear from the bounds.
func stepRule(f ir.Field) string {
	if f.Display != ir.DisplaySlider || f.Rules.Step <= 0 {
		return ""
	}
	return "In steps of " + num(f.Rules.Step)
}

func lengthRule(r ir.Rules) string {
	switch {
	case r.MinLen > 0 && r.MaxLen > 0:
		return fmt.Sprintf("%d–%d characters", r.MinLen, r.MaxLen)
	case r.MinLen > 0:
		return fmt.Sprintf("At least %d characters", r.MinLen)
	case r.MaxLen > 0:
		return fmt.Sprintf("Up to %d characters", r.MaxLen)
	}
	return ""
}

func boundsRule(r ir.Rules) string {
	switch {
	case r.Min != nil && r.Max != nil:
		return fmt.Sprintf("%s–%s", num(*r.Min), num(*r.Max))
	case r.Min != nil:
		return "At least " + num(*r.Min)
	case r.Max != nil:
		return "At most " + num(*r.Max)
	}
	return ""
}

func num(f float64) string { return strconv.FormatFloat(f, 'f', -1, 64) }

// formAttrs are the attributes of the form's element: the mark that script finds it by, and the encoding of a form that has a file
// chooser, which is what carries a file. A form without one is posted as it always was.
func (v LoadedForm) formAttrs() templ.Attributes {
	attrs := templ.Attributes{"data-view-form": ViewID(v.Node.At)}
	if v.Node.Submit != nil && !v.SubmitRefused {
		// A form that the visitor can save is one that script does not let them leave with what they changed (data-warn-leave), and one that is drawn again with what
		// they typed, after a refusal, has changes already: they are in it, and nowhere else (data-edited).
		attrs["data-warn-leave"] = true
		if v.Resubmitted {
			attrs["data-edited"] = true
		}
	}
	for f := range ir.Flatten(v.Node.Fields) {
		if f.File != nil && v.editable(f) {
			attrs["enctype"] = "multipart/form-data"
			break
		}
	}
	return attrs
}

// currentName is the stored file's name, "" when the field holds none.
func (fv fieldView) currentName() string {
	if fv.Stored == nil {
		return ""
	}
	return fv.Stored.Name
}

// currentHref is where the stored file is served from, "" for no link.
func (fv fieldView) currentHref() string {
	if fv.Stored == nil {
		return ""
	}
	return fv.Stored.URL
}

// currentSize is how large the stored file is, as a person reads it, "" when that is not known.
func (fv fieldView) currentSize() string {
	if fv.Stored == nil || fv.Stored.Size <= 0 {
		return ""
	}
	return rules.Size(fv.Stored.Size)
}

// removable is the value that the Remove checkbox sends, the field's name, "" when the field cannot be emptied, or has nothing stored
// to remove.
func (fv fieldView) removable() string {
	if fv.Stored == nil || fv.Field.File == nil || !fv.Field.File.Removable {
		return ""
	}
	return fv.Name
}

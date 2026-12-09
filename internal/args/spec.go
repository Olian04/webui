package args

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/Olian04/webui/internal/ir"
)

// Problem is one thing wrong with an argument struct. The caller attaches the
// page coordinates; this package knows only the type.
type Problem struct {
	Detail string
	Fix    string
}

// ViewSep separates a panel's ID from the name of one of its view parameters in
// the address ("devices.offset"). Argument names may not contain it, so a view
// parameter can never collide with a page argument.
const ViewSep = "."

// ViewKey is the address parameter for one piece of a panel's view state.
func ViewKey(id, param string) string { return id + ViewSep + param }

// FilterKey is the address parameter for the filter on one column of a table:
// "devices.filter.status". The column is named by its sort key.
func FilterKey(id, column string) string { return ViewKey(id, "filter."+column) }

// RangeKeys are the address parameters for the bounds of a numeric column's
// filter: "devices.min.count" and "devices.max.count".
func RangeKeys(id, column string) (lower, upper string) {
	return ViewKey(id, "min."+column), ViewKey(id, "max."+column)
}

// FromKey is the address parameter that remembers where the user came from, so
// a form can return there. It is the library's, and it contains ViewSep, so it
// is carried through the page's own links like any other view state. Its value
// is an address, which may itself carry one: a chain of pages unwinds in order.
const FromKey = "webui" + ViewSep + "from"

// The ways an ID can be unfit to name a column, a tab or a view. Each is the one thing that is wrong with it, said so that it reads after "the ID is not valid:", and
// each is returned as it is, so a caller can tell them apart with [errors.Is].
var (
	ErrIDEmpty        = errors.New("it is empty")
	ErrIDViewSep      = errors.New(`it has a "." in it, which is what marks the state of a view in the address`)
	ErrIDUpperCase    = errors.New("it has an upper-case letter in it: use lower case")
	ErrIDBadCharacter = errors.New("it has a character in it that is not a letter, a digit or a dash, such as a space or an underscore")
	ErrIDDashAtEdge   = errors.New("it starts or ends with a dash")
	ErrIDDoubleDash   = errors.New("it has two dashes in a row")
)

// ValidID is nil when id can name a column, a tab or a view, and otherwise the first thing that is wrong with it, as one of the Err values above. It is valid when [Slug]
// would leave it as it is: lower-case letters and digits, with single dashes between, so it cannot hold the separator that marks view state, and it is spelled as the address
// spells any name.
func ValidID(id string) error {
	if id == "" {
		return ErrIDEmpty
	}
	for _, r := range id {
		switch {
		case r == '.':
			return ErrIDViewSep
		case unicode.IsUpper(r):
			return ErrIDUpperCase
		case r != '-' && !unicode.IsLetter(r) && !unicode.IsDigit(r):
			return ErrIDBadCharacter
		}
	}
	switch {
	case strings.HasPrefix(id, "-") || strings.HasSuffix(id, "-"):
		return ErrIDDashAtEdge
	case strings.Contains(id, "--"):
		return ErrIDDoubleDash
	}
	return nil
}

// Slug is the name a label has in an address: lower-case letters and digits,
// each run of anything else a single dash, none at the ends. "Mean rate / s" is
// "mean-rate-s". It is empty when the label has no letter or digit to name it by.
func Slug(label string) string {
	var b strings.Builder
	dash := false
	for _, r := range label {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			if dash && b.Len() > 0 {
				b.WriteByte('-')
			}
			dash = false
			b.WriteRune(unicode.ToLower(r))
		} else {
			dash = true
		}
	}
	return b.String()
}

// IsViewKey reports whether an address parameter is view state, not an argument.
func IsViewKey(key string) bool { return strings.Contains(key, ViewSep) }

// tag is the struct tag that renames an argument. `webui:"-"` hides a field.
const tag = "webui"

// Name derives a field's argument name: its lower-cased Go name, or the
// `webui` tag when present. The empty string means the field is not an
// argument (unexported or tagged "-").
func Name(f reflect.StructField) string {
	if !f.IsExported() {
		return ""
	}
	if v, ok := f.Tag.Lookup(tag); ok {
		if v == "-" {
			return ""
		}
		if v != "" {
			return v
		}
	}
	return strings.ToLower(f.Name)
}

// KindOf maps a Go type to its argument kind, for one value. ok is false for anything a URL cannot carry as one value.
func KindOf(t reflect.Type) (kind ir.ValueKind, ok bool) {
	switch t.Kind() {
	case reflect.String:
		return ir.KindString, true
	case reflect.Bool:
		return ir.KindBool, true
	case reflect.Int:
		return ir.KindInt, true
	case reflect.Int64:
		return ir.KindInt64, true
	case reflect.Float64:
		return ir.KindFloat, true
	default:
		return 0, false
	}
}

// fieldKind is the kind of a field's value, and whether it is a list of them: a slice of any of the scalar types is
// a parameter that repeats, or, for a []string at the {name...} of a path, the rest of it.
func fieldKind(t reflect.Type) (kind ir.ValueKind, list, ok bool) {
	if t.Kind() == reflect.Slice {
		kind, ok = KindOf(t.Elem())
		return kind, true, ok
	}
	kind, ok = KindOf(t)
	return kind, false, ok
}

// restMark follows the name in a placeholder that takes the rest of the path,
// "{key...}", as it does in a [net/http.ServeMux] pattern.
const restMark = "..."

// Placeholder reads one path segment. name is what it is called, and rest is true
// for "{name...}", which takes every segment from there on and so may only be the
// last. ok is false for a segment that is not a placeholder.
func Placeholder(seg string) (name string, rest, ok bool) {
	if len(seg) < 3 || seg[0] != '{' || seg[len(seg)-1] != '}' {
		return "", false, false
	}
	name = seg[1 : len(seg)-1]
	if cut, found := strings.CutSuffix(name, restMark); found && cut != "" {
		return cut, true, true
	}
	return name, false, true
}

// Placeholders lists the {name} segments of a path template, in order.
func Placeholders(template string) []string {
	var names []string
	for seg := range strings.SplitSeq(template, "/") {
		if name, _, ok := Placeholder(seg); ok {
			names = append(names, name)
		}
	}
	return names
}

// RestPlaceholder is the name of the template's {name...} segment, or "".
func RestPlaceholder(template string) string {
	segs := strings.Split(template, "/")
	if name, rest, ok := Placeholder(segs[len(segs)-1]); ok && rest {
		return name
	}
	return ""
}

// Spec resolves an argument struct against a path template. Every problem is
// collected rather than reported one at a time. When the type is not a struct
// no later check can run, so only that problem is returned.
func Spec(t reflect.Type, template string) ([]ir.ArgSpec, []Problem) {
	if t.Kind() != reflect.Struct {
		return nil, []Problem{{
			Detail: fmt.Sprintf("the argument type %s is not a struct", t),
			Fix:    "Use a struct, or webui.NoArgs for a page without arguments.",
		}}
	}

	var (
		specs    []ir.ArgSpec
		problems []Problem
		owner    = map[string]string{}

		// declared is every name that a field maps to, whatever is wrong with the field: the path is not also said to
		// have no field for a name that has one, which is a problem of its own.
		declared = map[string]bool{}
	)
	inPath := map[string]bool{}
	for _, name := range Placeholders(template) {
		inPath[name] = true
	}

	for f := range t.Fields() {
		name := Name(f)
		if name == "" {
			continue
		}
		declared[name] = true
		kind, list, ok := fieldKind(f.Type)
		if !ok {
			problems = append(problems, Problem{
				Detail: fmt.Sprintf("field %s has unsupported type %s", f.Name, f.Type),
				Fix:    "Arguments must be string, bool, int, int64 or float64, or a slice of one of them for a query parameter that repeats (?tag=a&tag=b), or a []string for the {name...} that takes the rest of a path.",
			})
			continue
		}
		rest := RestPlaceholder(template)
		switch {
		case list && inPath[name] && name != rest:
			problems = append(problems, Problem{
				Detail: fmt.Sprintf("field %s is a %s, but {%s} is one segment of the path", f.Name, f.Type, name),
				Fix: fmt.Sprintf("A path segment is one value. Write {%s...} as the last segment to take the rest of the address, one element for each segment, "+
					"or drop {%s} from the path so that %s is a query parameter that repeats.", name, name, f.Name),
			})
			continue
		case list && name == rest && kind == ir.KindString:
			kind, list = ir.KindStrings, false // the rest of the path: a list of its segments, which is its own kind
		}
		if strings.Contains(name, ViewSep) {
			problems = append(problems, Problem{
				Detail: fmt.Sprintf("field %s maps to the argument %q, which contains %q", f.Name, name, ViewSep),
				Fix:    fmt.Sprintf("Drop the %q from the name. It is reserved for table and tab state, such as devices.offset.", ViewSep),
			})
			continue
		}
		if first, dup := owner[name]; dup {
			problems = append(problems, Problem{
				Detail: fmt.Sprintf("two fields both map to the argument %q (%s and %s)", name, first, f.Name),
				Fix:    "Rename one field, or give it a distinct name with a `webui:\"...\"` tag.",
			})
			continue
		}
		owner[name] = f.Name
		specs = append(specs, ir.ArgSpec{Name: name, Field: f.Name, Kind: kind, InPath: inPath[name], List: list})
	}

	if rest := RestPlaceholder(template); rest != "" {
		for _, s := range specs {
			if s.Name == rest && s.Kind != ir.KindStrings {
				problems = append(problems, Problem{
					Detail: fmt.Sprintf("the path takes the rest of the address as {%s...}, but %s is not a []string", rest, s.Field),
					Fix:    "Make the field a []string: it holds one element for each of the remaining segments.",
				})
			}
		}
	}
	for _, name := range Placeholders(template) {
		if declared[name] {
			continue
		}
		problems = append(problems, Problem{
			Detail: fmt.Sprintf("the path declares {%s} but %s has no field for it", name, typeName(t)),
			Fix: fmt.Sprintf("Add a field named %s to %s, or change the placeholder to match an existing field.",
				capitalise(name), typeName(t)),
		})
	}
	return specs, problems
}

func typeName(t reflect.Type) string {
	if n := t.Name(); n != "" {
		return n
	}
	return t.String()
}

func capitalise(s string) string {
	r, n := utf8.DecodeRuneInString(s)
	return string(unicode.ToUpper(r)) + s[n:]
}

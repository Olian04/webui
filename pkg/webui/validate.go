package webui

import (
	"context"
	"fmt"
	"net/url"
	"reflect"
	"regexp"
	"strings"

	"github.com/Olian04/webui/internal/args"
	"github.com/Olian04/webui/internal/langs"
	"github.com/Olian04/webui/internal/theme"
	"github.com/Olian04/webui/pkg/lang"
)

// viewKinds is what every error about a missing View says one may be, so that the four of them agree.
const viewKinds = "a panel (Table, Form, Editor, Diff, Markdown, List, Cards, Calendar, Toolbar or FileUpload) or a layout (Stack, Split, Columns, When or Tabs)"

// validate checks what the type system cannot, and never stops at the first
// problem: Compile reports every error at once so one fix cycle clears them
// all. It emits nothing and decides nothing about shape.
//
// Name derivation and RE2 compilation are not reimplemented here. validate
// calls internal/args and internal/rules, so it cannot disagree with lower
// about what an argument is called or whether a pattern is valid.

func (a App) validate() []CompileError {
	f := a.collectFacts()
	var errs []CompileError
	errs = append(errs, validateTheme(a.Theme)...)
	errs = append(errs, a.validateNavigation()...)
	for i, o := range a.Observers {
		if o == nil {
			errs = append(errs, CompileError{
				Kind:   ErrNil,
				Detail: fmt.Sprintf("App.Observers[%d] is nil", i),
				Fix:    "Remove it, or give the Observer.",
			})
		}
	}
	if n := len(a.Secret); n > 0 && n < 16 {
		errs = append(errs, CompileError{
			Kind:   ErrOutOfRange,
			Detail: fmt.Sprintf("App.Secret is %d bytes, which is too short to keep an address private", n),
			Fix:    "Use at least 16 random bytes, or leave Secret empty and the app makes one when it starts.",
		})
	}

	for i, p := range a.Pages {
		if p == nil {
			errs = append(errs, CompileError{
				Kind:   ErrNil,
				Detail: fmt.Sprintf("Pages[%d] is nil", i),
				Fix:    "Remove it, or declare a Page.",
			})
			continue
		}
		errs = append(errs, p.validatePage(f)...)
	}
	return errs
}

// facts is the set of things the cross-page checks need before any page is
// validated, because they need the whole set.
type facts struct {
	paths    map[string]int          // Path → how many pages declare it
	argTypes map[string]reflect.Type // Path → argument type, for Link checks
}

func (a App) collectFacts() *facts {
	f := &facts{
		paths:    map[string]int{},
		argTypes: map[string]reflect.Type{},
	}
	for _, p := range a.Pages {
		if p == nil {
			continue
		}
		f.paths[p.pagePath()]++
		f.argTypes[p.pagePath()] = p.pageArgType()
	}
	return f
}

// viewValidator carries one page's coordinates so every error from anywhere in
// its body names the page.
type viewValidator struct {
	page    string // Path
	args    string // argument type name
	argType reflect.Type
	facts   *facts

	errs []CompileError

	// contexts is the text of each file of an editor's Context on this page, by the language
	// and path the service sees it at. A page's TypeScript service is one program, so two
	// editors cannot give one path two texts.
	contexts map[string]string

	// compilers is the options of each language's tsconfig.json on this page, which the page's
	// one service for that language has only one set of.
	compilers map[string]string

	// viewIDs is the IDs that views on the page have been given in their declarations, which are in the address as they are written: no other view that is on screen
	// with them may have the same.
	viewIDs map[string]bool
}

// claimViewID checks an ID that a view was given, and takes it; empty is the title's.
func (v *viewValidator) claimViewID(what, id string) {
	if id == "" {
		return
	}
	if err := args.ValidID(id); err != nil {
		v.addCause(ErrInvalid, err, fmt.Sprintf("%s.ID %q is not valid: %v", what, id, err), "An ID is lower-case letters, digits and single dashes, such as \"open-alerts\".")
		return
	}
	if v.viewIDs[id] {
		v.add(ErrDuplicate, fmt.Sprintf("%s.ID %q is the ID of another view on the page", what, id), "Give each view on a page its own ID: they name its state in the address, and two would share one sort and one offset.")
	}
	if v.viewIDs == nil {
		v.viewIDs = map[string]bool{}
	}
	v.viewIDs[id] = true
}

// add records a problem of a kind: what sort it is, what is wrong, and what to do.
func (v *viewValidator) add(kind error, detail, fix string) {
	v.addCause(kind, nil, detail, fix)
}

// addCause is add for a problem that another error explains, which stays in the chain.
func (v *viewValidator) addCause(kind, cause error, detail, fix string) {
	v.errs = append(v.errs, CompileError{Page: v.page, Args: v.args, Detail: detail, Fix: fix, Kind: kind, cause: cause})
}

var hexColor = regexp.MustCompile(`^#([0-9a-fA-F]{3,4}|[0-9a-fA-F]{6}|[0-9a-fA-F]{8})$`)

func validateTheme(t Theme) []CompileError {
	var errs []CompileError
	bad := false
	check := func(name string, value Color) {
		if value != "" && !hexColor.MatchString(string(value)) {
			bad = true
			errs = append(errs, CompileError{
				Kind:   ErrInvalid,
				Detail: fmt.Sprintf("Theme.%s is %q, which is not a hex colour", name, string(value)),
				Fix:    "Write it as #rgb, #rrggbb or #rrggbbaa, such as \"#3d71d9\".",
			})
		}
	}
	check("Accent", t.Accent)
	check("OK", t.OK)
	check("Warning", t.Warning)
	check("Critical", t.Critical)
	for _, m := range []struct {
		name   string
		colors ModeColors
	}{{"Light", t.Light}, {"Dark", t.Dark}} {
		check(m.name+".Canvas", m.colors.Canvas)
		check(m.name+".Accent", m.colors.Accent)
		check(m.name+".OK", m.colors.OK)
		check(m.name+".Warning", m.colors.Warning)
		check(m.name+".Critical", m.colors.Critical)
	}
	if bad {
		return errs // what is not a colour has no contrast to check
	}
	for _, p := range theme.Check(specOf(t)) {
		errs = append(errs, CompileError{Kind: ErrInvalid, Detail: p.Detail, Fix: p.Fix})
	}
	return errs
}

// specOf is the Theme as internal/theme reads it.
func specOf(t Theme) theme.Spec {
	mode := func(m ModeColors) theme.Colors {
		return theme.Colors{Canvas: string(m.Canvas), Accent: string(m.Accent), OK: string(m.OK), Warning: string(m.Warning), Critical: string(m.Critical)}
	}
	return theme.Spec{
		Accent: string(t.Accent), OK: string(t.OK), Warning: string(t.Warning), Critical: string(t.Critical),
		Light: mode(t.Light), Dark: mode(t.Dark),
	}
}

// validURL is whether an address may be a link: a path on this site, or an http,
// https or mailto address. Nothing else is one, whatever it holds: a script or data
// address in a link is how a stored value becomes code.
func validURL(s string) bool {
	if strings.HasPrefix(s, "/") {
		return !strings.HasPrefix(s, "//") && !strings.HasPrefix(s, `/\`) && !strings.ContainsAny(s, "\n\r")
	}
	u, err := url.Parse(s)
	if err != nil {
		return false
	}
	switch u.Scheme {
	case "http", "https":
		return u.Host != ""
	case "mailto":
		return u.Opaque != ""
	}
	return false
}

// needLoad reports a body that has no Load. what is the body as the message names it, such as "a Form".
func needLoad(v *viewValidator, what string, loads bool) {
	if !loads {
		v.add(ErrMissing, what+" has no Load", "Set Load to func(ctx) (M, webui.Loaded).")
	}
}

// validateLanguage reports a Language that the code editor does not highlight: one the server alone colours, or a number that is no language of package lang. where is the body, such as "Editor".
func validateLanguage(v *viewValidator, where string, l lang.Language) {
	if _, ok := langs.MonacoID(l); ok {
		return
	}
	if !l.Valid() {
		v.add(ErrInvalid, fmt.Sprintf("%s.Language is %d, which is not a language of package lang", where, uint16(l)),
			"Use one of the constants of pkg/lang, such as lang.JSON or lang.Go, or lang.ByName for a name that is read at run time.")
		return
	}
	v.add(ErrInvalid, fmt.Sprintf("%s.Language %q is colourable on the server (Markdown, Code) and is not highlighted by the code editor", where, l.String()),
		"Use a language the editor highlights (lang.Go, lang.JSON, lang.TypeScript and most others), or leave Language unset for plain text.")
}

// validateServerLanguage reports a Language that the server does not colour: one the code editor alone highlights, or a number that is no language of package lang. where is the field, such as "Table.Columns[2]".
func validateServerLanguage(v *viewValidator, where string, l lang.Language) {
	if _, ok := langs.ChromaName(l); ok {
		return
	}
	if !l.Valid() {
		v.add(ErrInvalid, fmt.Sprintf("%s.Language is %d, which is not a language of package lang", where, uint16(l)),
			"Use one of the constants of pkg/lang, such as lang.JSON or lang.Go, or lang.ByName for a name that is read at run time.")
		return
	}
	v.add(ErrInvalid, fmt.Sprintf("%s.Language %q is highlighted by the code editor (Editor, Diff) and is not coloured by the server", where, l.String()),
		"Use a language the server colours (lang.Go, lang.JSON, lang.SQL and most others), or leave Language unset for plain text; an Editor shows this one.")
}

// eraseLoad is a body's Load with its model's type erased, as the IR holds it.
func eraseLoad[M any](load func(context.Context) (M, Loaded)) func(context.Context) (any, error) {
	return func(ctx context.Context) (any, error) {
		model, loaded := load(ctx)
		return model, loaded.apply(ctx)
	}
}

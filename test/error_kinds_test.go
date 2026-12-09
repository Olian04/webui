package webui_test

import (
	"context"
	"errors"
	"testing"

	"github.com/Olian04/webui/internal/args"
	"github.com/Olian04/webui/pkg/webui"
	"github.com/Olian04/webui/test/util/assert"
)

// A problem that Compile reports has a kind, and the error it returns says so to errors.Is: a program can tell what sort
// of problem a declaration has without reading its words. Each kind is made by a declaration here, so that one that nothing makes
// does not stay in the list. ErrUnavailable is the one that needs a program without the code editor, which is the test of
// editor_installed_test.go in the package itself.
func TestACompileProblemHasAKind(t *testing.T) {
	t.Parallel()

	id := func(d Device) string { return d.Id }
	one, zero := 1, 0
	form := func(fields ...webui.Accessor[Device]) webui.View {
		return webui.Form[Device]{Load: func(context.Context) (Device, webui.Loaded) { return Device{}, webui.Ready() }, Fields: fields}
	}
	text := webui.String[Device]{Label: "ID", Load: id}

	tests := map[string]struct {
		view webui.View
		want error
	}{
		"a field with no Label":                {form(webui.String[Device]{Load: id}), webui.ErrMissing},
		"a field that is nil":                  {form(nil), webui.ErrNil},
		"a label that is used twice":           {form(text, text), webui.ErrDuplicate},
		"a Min above its Max":                  {form(webui.Int[Device]{Label: "N", Load: func(Device) int { return 0 }, Rules: webui.NumberRules[int]{Min: &one, Max: &zero}}), webui.ErrOutOfRange},
		"a Select that is Required, read-only": {form(webui.Select[Device, string]{Label: "S", Load: func(Device) []string { return nil }, Required: true}), webui.ErrConflict},
		"a Group in a Group":                   {form(webui.Group[Device]{webui.Group[Device]{text}}), webui.ErrMisplaced},
		"a link to a page that is not there": {webui.Toolbar{Left: []webui.ToolbarItem{webui.Link[webui.NoArgs, webui.NoArgs]{
			Label: "Go", Page: webui.PageID[webui.NoArgs]("/elsewhere"), Args: func(context.Context, webui.NoArgs) webui.NoArgs { return webui.NoArgs{} },
		}}}, webui.ErrUnknown},
		"the ID of a tab that is not valid": {webui.Tabs{{Label: "A", ID: "Not Valid", View: form(text)}}, webui.ErrInvalid},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			_, err := webui.App{Pages: webui.Pages{webui.Page[webui.NoArgs]{Path: "/p", View: tc.view}}}.Compile("/admin")
			assert.True(t, errors.Is(err, tc.want))
			for _, e := range compileErrors(t, webui.App{Pages: webui.Pages{webui.Page[webui.NoArgs]{Path: "/p", View: tc.view}}}) {
				assert.True(t, e.Kind != nil) // a problem never has no kind
			}
		})
	}
}

// What made a problem is in the chain, and not only in its words.
func TestACompileProblemKeepsItsCause(t *testing.T) {
	t.Parallel()

	view := webui.Tabs{{Label: "A", ID: "Not Valid", View: webui.Stack{}}}
	_, err := webui.App{Pages: webui.Pages{webui.Page[webui.NoArgs]{Path: "/p", View: view}}}.Compile("/admin")
	assert.True(t, errors.Is(err, webui.ErrInvalid))
	assert.True(t, errors.Is(err, args.ErrIDUpperCase))
}

// A page whose path is not one, and a mount prefix that is not one, are of a kind too.
func TestAPathAndAPrefixAreInvalid(t *testing.T) {
	t.Parallel()

	_, err := webui.App{Pages: webui.Pages{webui.Page[webui.NoArgs]{Path: "no-slash", View: webui.Stack{}}}}.Compile("/admin")
	assert.True(t, errors.Is(err, webui.ErrInvalid))

	_, err = webui.App{Pages: webui.Pages{webui.Page[webui.NoArgs]{Path: "/p", View: webui.Stack{}}}}.Compile("admin/")
	assert.True(t, errors.Is(err, webui.ErrInvalid))

	_, err = webui.App{Pages: webui.Pages{webui.Page[webui.NoArgs]{Path: "/p", View: webui.Stack{}}, webui.Page[webui.NoArgs]{Path: "/p", View: webui.Stack{}}}}.Compile("/admin")
	assert.True(t, errors.Is(err, webui.ErrDuplicate))
}

// SearchRows with nothing to search says so with a name.
func TestSearchRowsWithNothingToSearchIsNamed(t *testing.T) {
	t.Parallel()

	search := webui.SearchRows[Device, webui.NoArgs](nil, nil)
	_, err := search(context.Background(), "q", 5)
	assert.True(t, errors.Is(err, webui.ErrSearchIncomplete))
}

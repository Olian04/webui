package webui_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/Olian04/webui/pkg/webui"
	"github.com/Olian04/webui/test/util/assert"
	"github.com/Olian04/webui/test/util/page"
)

// columnPanel is a panel of one line, to put in a column.
func columnPanel(title string) webui.Markdown[handbook] {
	return webui.Markdown[handbook]{
		Title:   title,
		Load:    func(context.Context) (handbook, webui.Loaded) { return handbook{Text: title}, webui.Ready() },
		Content: handbookText,
	}
}

func TestEachElementOfASplitHoldsOneBodyInTheOrderTheyAreDeclared(t *testing.T) {
	t.Parallel()

	h := editorApp(webui.Split{
		webui.WithWeight(25, columnPanel("Left")),
		webui.WithWeight(50, columnPanel("Middle")),
		webui.WithWeight(25, columnPanel("Right")),
	})
	// How wide each is, from its weight, is said in the browser suite.
	assert.DeepEqual(t, panels(pageOf(t, h, "/admin/e")), [][2]string{{"p.0", "Left"}, {"p.1", "Middle"}, {"p.2", "Right"}})
}

func TestOneViewIsStillASplit(t *testing.T) {
	t.Parallel()

	assert.DeepEqual(t, panels(pageOf(t, editorApp(webui.Split{columnPanel("Only")}), "/admin/e")), [][2]string{{"p.0", "Only"}})
}

func TestAWeightDoesNotMoveAPanelsPositionalID(t *testing.T) {
	t.Parallel()

	p := pageOf(t, editorApp(webui.Stack{
		webui.Split{columnPanel("A"), webui.WithWeight(2, columnPanel("B"))},
		webui.Split{columnPanel("C"), columnPanel("D")},
	}), "/admin/e")
	assert.DeepEqual(t, panels(p), [][2]string{{"p.0.0", "A"}, {"p.0.1", "B"}, {"p.1.0", "C"}, {"p.1.1", "D"}})
}

func TestASplitNestsInAnyLayoutAndTakesAnyBody(t *testing.T) {
	t.Parallel()

	p := pageOf(t, editorApp(webui.Split{
		webui.Stack{columnPanel("Top"), columnPanel("Bottom")},
		webui.WithWeight(3, webui.Split{columnPanel("Inner left"), webui.WithWeight(2, columnPanel("Inner right"))}),
		webui.Tabs{{Label: "One", View: columnPanel("Tabbed")}},
		webui.Split{columnPanel("S1"), columnPanel("S2")},
	}), "/admin/e")
	var titles []string
	for _, panel := range panels(p) {
		titles = append(titles, panel[1])
	}
	assert.DeepEqual(t, titles, []string{"Top", "Bottom", "Inner left", "Inner right", "Tabbed", "S1", "S2"})
	assert.Equal(t, len(p.ByRole("navigation", "Views: One")), 1)
}

func TestTheViewsOfALoadingSplitStreamInOrder(t *testing.T) {
	t.Parallel()

	rec := serve(editorApp(webui.Split{columnPanel("First"), webui.WithWeight(2, columnPanel("Second"))}), http.MethodGet, "/admin/e")
	assert.Equal(t, rec.Code, http.StatusOK)
	assert.DeepEqual(t, panels(page.Parse(t, rec.Body.String())), [][2]string{{"p.0", "First"}, {"p.1", "Second"}})
}

func TestASplitThatCannotBeDrawnIsACompileError(t *testing.T) {
	t.Parallel()

	for name, tc := range map[string]struct {
		body  webui.View
		names []string
	}{
		"none":                  {webui.Split{}, []string{"Split has no View"}},
		"nil element":           {webui.Split{nil, columnPanel("B")}, []string{"Split[0] is nil"}},
		"weight given nil":      {webui.Split{webui.WithWeight(2, nil)}, []string{"Split[0] holds a nil View"}},
		"a weight of nothing":   {webui.Split{columnPanel("A"), webui.WithWeight(0, columnPanel("B"))}, []string{"Split[1] has a weight of 0"}},
		"a weight set twice":    {webui.Split{webui.WithWeight(2, webui.WithWeight(3, columnPanel("A")))}, []string{"Split[0] has its weight set 2 times"}},
		"a bad body inside":     {webui.Split{webui.WithWeight(2, webui.Markdown[handbook]{Title: "No load"})}, []string{"Markdown"}},
		"a bad body, no weight": {webui.Split{webui.Markdown[handbook]{Title: "No load"}}, []string{"Markdown"}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			refuses(t, editorErrors(t, tc.body), tc.names...)
		})
	}
}

// What makes Stack{webui.WithWeight(2, v)} a compile error: what WithWeight returns is a Slot and not a View, and every View is a Slot.
func TestAWeightedViewIsASlotAndNotAView(t *testing.T) {
	t.Parallel()

	weighted := webui.WithWeight(2, columnPanel("A"))
	if _, ok := weighted.(webui.View); ok {
		t.Fatal("what WithWeight returns is a View, so it could be put anywhere a View goes")
	}
	for _, v := range []webui.View{
		webui.Stack{}, webui.Split{}, webui.Tabs{}, webui.When[struct{}]{}, columnPanel("A"),
		webui.Table[struct{}]{}, webui.Form[struct{}]{}, webui.Editor[struct{}]{}, webui.Diff[struct{}]{}, webui.Cards[struct{}]{},
		webui.Cards[struct{}]{}, webui.Calendar[struct{}]{}, webui.Toolbar{}, webui.FileUpload[struct{}]{},
	} {
		var _ webui.Slot = v
	}
}

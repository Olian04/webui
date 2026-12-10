package webui_test

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/Olian04/webui/pkg/webui"
	"github.com/Olian04/webui/test/util/assert"
	"github.com/Olian04/webui/test/util/page"
)

// A column, a tab or a view is named by its ID when it has one, and by the spelling of its label or title when it has none. An ID is what keeps a
// saved link where it is when the label is reworded or translated.

func identifiedApp(label string) (http.Handler, *webui.PagedQuery) {
	seen := webui.Time[queried]{Label: label, ID: "seen", Load: func(q queried) time.Time { return q.Seen }}
	var last webui.PagedQuery
	table := webui.Table[queried]{
		Title:   "Things",
		Columns: []webui.Accessor[queried]{qName, seen},
		Loader: webui.PagedLoader[queried]{Load: func(_ context.Context, q webui.PagedQuery) (webui.PagedWindow[queried], webui.Loaded) {
			last = q
			return webui.PagedWindow[queried]{Items: []queried{{Name: "x"}}, Total: 1}, webui.Ready()
		}, SortBy: []webui.Accessor[queried]{qName, seen}, FilterBy: []webui.Accessor[queried]{seen}},
	}
	return webui.App{Pages: webui.Pages{webui.Page[webui.NoArgs]{Path: "/t", View: table}}}.MustCompile("/admin"), &last
}

func TestAColumnWithAnIDIsNamedByItWhateverItsLabelIs(t *testing.T) {
	t.Parallel()

	for _, label := range []string{"Last seen", "Senast sedd", "Seen"} { // the label is reworded, translated, or shortened
		h, last := identifiedApp(label)
		serve(h, http.MethodGet, "/admin/t?things.sort=seen&things.desc=true&things.min.seen=1791600000")
		seen := webui.Time[queried]{Label: label, ID: "seen"}
		assert.True(t, last.SortedBy(seen))
		assert.True(t, last.Descending)
		assert.Equal(t, last.SortedBy(qName), false)
		got := seen.Filter(*last)
		assert.Equal(t, got.Min.Unix(), int64(1791600000))

		// Its links are spelled by the ID too.
		table := page.One(t, "the table", pageOf(t, h, "/admin/t").ByRole("table", "Things"))
		var hrefs []string
		for _, l := range table.Links() {
			hrefs = append(hrefs, l.Href)
		}
		assert.True(t, strings.Contains(strings.Join(hrefs, " "), "things.sort=seen"))
	}

	// The label's own spelling is not a way in once an ID names the column.
	h, last := identifiedApp("Last seen")
	serve(h, http.MethodGet, "/admin/t?things.sort=last-seen")
	assert.False(t, last.SortedBy(webui.Time[queried]{Label: "Last seen", ID: "seen"}))
}

func TestATabWithAnIDIsSelectedByItWhateverItsLabelIs(t *testing.T) {
	t.Parallel()

	h := streamApp(webui.Tabs{
		{Label: "Overview", View: quickTable("First")},
		{Label: "Raw events", ID: "logs", View: quickTable("Second")},
	})
	p := pageOf(t, h, "/admin/p?tabs.tab=logs")
	assert.Equal(t, len(p.ByRole("table", "Second")), 1)
	assert.Equal(t, len(p.ByRole("table", "First")), 0)
	strip := page.One(t, "the strip", p.ByRoleContaining("navigation", "Views:"))
	var hrefs []string
	for _, l := range strip.Links() {
		hrefs = append(hrefs, l.Href)
	}
	assert.True(t, strings.Contains(strings.Join(hrefs, " "), "tabs.tab=logs"))
	assert.False(t, strings.Contains(strings.Join(hrefs, " "), "raw-events"))
}

func TestAViewWithAnIDHasItsStateNamedByItAndATitleGivesWayToIt(t *testing.T) {
	t.Parallel()

	rows := webui.RowsLoader[queried]{Load: func(context.Context) ([]queried, webui.Loaded) { return []queried{{Name: "x"}}, webui.Ready() }}
	cols := []webui.Accessor[queried]{qName}
	h := streamApp(webui.Stack{
		webui.Table[queried]{Title: "Things", ID: "all", Loader: rows, Columns: cols}, // named by its ID, whatever it is titled
		webui.Table[queried]{Title: "All", Loader: rows, Columns: cols},               // titled as that ID is: it gives way
	})
	body := serve(h, http.MethodGet, "/admin/p").Body.String()
	assert.True(t, strings.Contains(body, "all.sort=name"))
	assert.True(t, strings.Contains(body, "all-2.sort=name"))
	assert.False(t, strings.Contains(body, "things.sort="))
}

func TestWhatAnIDMustBeAndWhatItMustNotShare(t *testing.T) {
	t.Parallel()

	rows := webui.RowsLoader[queried]{Load: func(context.Context) ([]queried, webui.Loaded) { return nil, webui.Ready() }}
	col := func(label, id string) webui.Accessor[queried] {
		return webui.String[queried]{Label: label, ID: id, Load: qName.Load}
	}
	table := func(cols ...webui.Accessor[queried]) webui.View {
		return webui.Table[queried]{Loader: rows, Columns: cols}
	}
	withID := func(id string) webui.View {
		return webui.Table[queried]{ID: id, Loader: rows, Columns: []webui.Accessor[queried]{qName}}
	}

	// An ID is the alphabet that the address spells in.
	for bad, said := range map[string]string{
		"Last Seen": "upper-case", "last_seen": "not a letter", "a.b": `"."`, "-a": "dash", "a-": "dash", "a--b": "two dashes", "---": "dash", "Größe": "upper-case",
	} {
		refuses(t, editorErrors(t, table(col("Seen", bad))), "Table.Columns", "ID", `"`+bad+`"`, "is not valid", said)
	}
	assert.NoError(t, compileOf(table(col("Seen", "last-seen-2"), col("Other", "x1"))))

	// Two columns have one name however it came to them: by an ID, by a label, or by one of each.
	refuses(t, editorErrors(t, table(col("A", "x"), col("B", "x"))), "Table.Columns", "same name", `"x"`)
	refuses(t, editorErrors(t, table(col("Name", ""), col("Other", "name"))), "Table.Columns", "same name", `"name"`)
	assert.NoError(t, compileOf(table(col("Name", ""), col("Name", "second")))) // the ID tells two labels apart

	// A label that has nothing to spell is named by an ID.
	assert.NoError(t, compileOf(table(col("!!!", "marks"))))
	refuses(t, editorErrors(t, table(col("!!!", ""))), "Table.Columns", "Set ID")

	// A tab is the same.
	tab := func(label, id string) webui.Tab { return webui.Tab{Label: label, ID: id, View: withID("")} }
	refuses(t, editorErrors(t, webui.Tabs{tab("One", "x"), tab("Two", "x")}), "Tabs[1]", "same name")
	refuses(t, editorErrors(t, webui.Tabs{tab("One", "A B")}), "Tabs[0]", "ID", `"A B"`)
	assert.NoError(t, compileOf(webui.Tabs{tab("Same", "a"), tab("Same", "b")}))

	// A view's ID: the alphabet, and one panel each of the page; two panels of one Tabs are never on screen together.
	refuses(t, editorErrors(t, withID("Not Ok")), "Table.ID", `"Not Ok"`)
	refuses(t, editorErrors(t, webui.Stack{withID("a"), withID("a")}), "Table.ID", "of another view")
	assert.NoError(t, compileOf(webui.Stack{withID("a"), withID("b")}))
	assert.NoError(t, compileOf(webui.Tabs{
		{Label: "One", View: withID("a")}, {Label: "Two", View: withID("a")},
	}))
	refuses(t, editorErrors(t, webui.Stack{withID("a"), webui.Tabs{{Label: "One", View: withID("a")}}}), "Table.ID", "of another view")
	refuses(t, editorErrors(t, webui.Stack{webui.Calendar[queried]{ID: "a", Load: func(context.Context, webui.Span) ([]queried, webui.Loaded) { return nil, webui.Ready() }, Date: func(queried) time.Time { return time.Time{} }}, withID("a")}),
		"ID", "of another view")
}

func compileOf(body webui.View) error {
	_, err := webui.App{Pages: webui.Pages{webui.Page[webui.NoArgs]{Path: "/e", View: body}}}.Compile("/admin")
	return err
}

package webui_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"

	"github.com/Olian04/webui/pkg/lang"
	"github.com/Olian04/webui/pkg/webui"
)

// Rule is an alert rule, with the query that it fires on.
type Rule struct {
	Name  string
	Query string
}

// A value that is code is a Code column: the server colours it as the page is built, so the colours are in the first paint and need no script and no editor. The
// table sorts, filters and exports it by its text, never by the markup, and markup in the value is text.
func ExampleCode() {
	page := webui.Page[webui.NoArgs]{
		Path: "/rules",
		View: webui.Table[Rule]{
			Title: "Rules",
			Loader: webui.RowsLoader[Rule]{Load: func(context.Context) ([]Rule, webui.Loaded) {
				return []Rule{{Name: "lag", Query: `rate(ingest_errors_total[5m]) > 0.5 # <b>page</b>`}}, webui.Ready()
			}},
			Columns: []webui.Accessor[Rule]{
				webui.String[Rule]{Label: "Name", Load: func(r Rule) string { return r.Name }},
				// PromQL is a language that the code editor lacks and the server colours. A language that only the editor knows is refused when the app compiles.
				webui.Code[Rule]{Label: "Query", Language: lang.PromQL, Load: func(r Rule) string { return r.Query }},
			},
		},
	}
	h := webui.App{Pages: webui.Pages{page}}.MustCompile("/admin")

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/admin/rules", nil))
	body := rec.Body.String()
	for _, want := range []string{`<code class="hl hl-cell">`, `<span class="kr">rate</span>`, "&lt;b&gt;page&lt;/b&gt;"} {
		fmt.Println(strings.Contains(body, want))
	}

	// Output:
	// true
	// true
	// true
}

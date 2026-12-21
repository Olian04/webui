package webui_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"time"

	"github.com/Olian04/webui/pkg/webui"
)

// Deploy is an item of a feed: a deploy and the stages it went through.
type Deploy struct {
	ID, Title, State string
	Stages           []Stage
}

// Stage is one thing that a deploy did.
type Stage struct{ Name, Took string }

// A Feed is items read in order and acted on. An item has a headline, a badge for its status, small facts, the Steps that belong to it, and Actions at its foot; the items are shown in
// the order the Loader gives them, and a Load that returns RefreshAfter has the panel asked for again, which is how a log is followed.
func ExampleFeed() {
	deploys := []Deploy{
		{ID: "d1", Title: "Deploy the api", State: "done", Stages: []Stage{{"Build", "41s"}, {"Push", "9s"}}},
		{ID: "d2", Title: "Migrate the schema", State: "waiting"},
	}
	page := webui.Page[webui.NoArgs]{
		Path: "/deploys",
		View: webui.Feed[Deploy]{
			Title: "Deploys",
			Loader: webui.RowsLoader[Deploy]{Load: func(context.Context) ([]Deploy, webui.Loaded) {
				return deploys, webui.Ready().RefreshAfter(2 * time.Second) // not final: asked for again
			}},
			Key:      func(d Deploy) string { return d.ID },
			Headline: webui.String[Deploy]{Label: "Deploy", Load: func(d Deploy) string { return d.Title }},
			Badge: webui.Select[Deploy, string]{Label: "State", Load: func(d Deploy) []string { return []string{d.State} }, Options: []webui.Option[string]{
				{Value: "done", Label: "Done", Tone: webui.ToneOK}, {Value: "waiting", Label: "Waiting for approval", Tone: webui.ToneWarning},
			}},
			// What belongs to a deploy, in order, under it.
			Steps: webui.Steps[Deploy, Stage]{
				Load:     func(d Deploy) []Stage { return d.Stages },
				Headline: webui.String[Stage]{Label: "Stage", Load: func(s Stage) string { return s.Name }},
				Meta:     []webui.Accessor[Stage]{webui.String[Stage]{Label: "Took", Load: func(s Stage) string { return s.Took }}},
			},
			Actions: []webui.Control[Deploy]{webui.Action[Deploy]{
				Label: "Approve",
				Guard: func(_ context.Context, d Deploy) error {
					if d.State != "waiting" {
						return fmt.Errorf("nothing to approve") // no button for the others
					}
					return nil
				},
				Run: func(context.Context, Deploy) (webui.Outcome, error) { return webui.Success("Approved"), nil },
			}},
		},
	}
	h := webui.App{Pages: webui.Pages{page}}.MustCompile("/admin")

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/admin/deploys", nil))
	body := rec.Body.String()
	fmt.Println(strings.Count(body, `<li class="item item-feed">`), "items shown")
	fmt.Println(strings.Count(body, `<li class="step">`), "steps, under the item they belong to")
	fmt.Println(strings.Count(body, `value="row:0:d2"`), "button for the one that waits")
	fmt.Println(strings.Contains(body, `data-refresh-after="2"`), "the panel is asked for again")

	// Output:
	// 2 items shown
	// 2 steps, under the item they belong to
	// 1 button for the one that waits
	// true the panel is asked for again
}

package webui_test

import (
	"context"
	"net/http"
	"net/url"
	"testing"

	"github.com/Olian04/webui/pkg/webui"
	"github.com/Olian04/webui/test/util/assert"
)

// A Select holds the type of value that its field holds: a status of its own is read, stored, offered and filtered by as that status, and never as a string
// that the program has to turn into one.

type phase string

const (
	phaseOpen  phase = "open"
	phaseDone  phase = "done"
	phaseLater phase = "later"
)

type job struct {
	Name   string
	Phases []phase
}

var (
	jobName   = webui.String[job]{Label: "Name", Load: func(j job) string { return j.Name }}
	jobPhases = webui.Select[job, phase]{
		Label:    "Phase",
		Load:     func(j job) []phase { return j.Phases },
		Store:    func(j *job, v []phase) { j.Phases = v },
		Required: true,
		Options: []webui.Option[phase]{
			{Value: phaseOpen, Label: "Open", Tone: webui.ToneWarning}, {Value: phaseDone, Label: "Done", Tone: webui.ToneOK}, {Value: phaseLater},
		},
	}
)

func TestASelectOfYourOwnTypeIsStoredAndFilteredAsThatType(t *testing.T) {
	t.Parallel()

	// Edited: what was submitted is stored as the type, and an option is offered with the words of its value.
	var saved job
	form := webui.Form[job]{
		Load: func(context.Context) (job, webui.Loaded) {
			return job{Name: "a", Phases: []phase{phaseDone}}, webui.Ready()
		},
		Fields: []webui.Accessor[job]{jobName, jobPhases},
		Submit: webui.Action[job]{Run: func(_ context.Context, j job) (webui.Outcome, error) {
			saved = j
			return webui.Success("Saved"), nil
		}},
	}
	h := webui.App{Pages: webui.Pages{webui.Page[webui.NoArgs]{Path: "/t", View: form}}}.MustCompile("/admin")
	field, _ := pageOf(t, h, "/admin/t").Field("f1")
	assert.Equal(t, field.Type, "select")
	rec := post(h, "/admin/t", url.Values{"_view": {"p"}, "f0": {"a"}, "f1": {"later"}})
	assert.Equal(t, rec.Code, http.StatusSeeOther)
	assert.DeepEqual(t, saved.Phases, []phase{phaseLater})
	assert.Equal(t, post(h, "/admin/t", url.Values{"_view": {"p"}, "f0": {"a"}, "f1": {"never"}}).Code, http.StatusUnprocessableEntity) // not an option of the type

	// Read from a source that filters: the options chosen arrive as the type, among those it offers.
	var last webui.PagedQuery
	table := webui.Table[job]{
		Title:   "Jobs",
		Columns: []webui.Accessor[job]{jobName, jobPhases},
		Loader: webui.PagedLoader[job]{
			Load: func(_ context.Context, q webui.PagedQuery) (webui.PagedWindow[job], webui.Loaded) {
				last = q
				return webui.PagedWindow[job]{Items: []job{{Name: "x", Phases: []phase{phaseOpen}}}, Total: 1}, webui.Ready()
			},
			FilterBy: []webui.Accessor[job]{jobPhases},
		},
	}
	h = webui.App{Pages: webui.Pages{webui.Page[webui.NoArgs]{Path: "/j", View: table}}}.MustCompile("/admin")
	serve(h, http.MethodGet, "/admin/j?jobs.filter.phase=later&jobs.filter.phase=open&jobs.filter.phase=nope")
	chosen := jobPhases.Filter(last) // a []phase: it does not compile as anything else
	assert.DeepEqual(t, chosen, []phase{phaseLater, phaseOpen})
	serve(h, http.MethodGet, "/admin/j")
	assert.Equal(t, len(jobPhases.Filter(last)), 0)

	// The value that is read is a badge in the tone of its option.
	assert.True(t, len(pageOf(t, h, "/admin/j").ByText("Open")) >= 1)
}

// What a List or Cards is given as its badge is a Select of whatever type, and a Select with no source is refused as it was.
func TestABadgeOfAListIsASelectOfAnyType(t *testing.T) {
	t.Parallel()

	rows := webui.RowsLoader[job]{Load: func(context.Context) ([]job, webui.Loaded) {
		return []job{{Name: "x", Phases: []phase{phaseDone}}}, webui.Ready()
	}}
	list := func(badge webui.SelectLike[job]) webui.View {
		return webui.Cards[job]{Title: "Jobs", Loader: rows, Headline: jobName, Badge: badge}
	}
	assert.NoError(t, compileOf(list(nil)))
	assert.NoError(t, compileOf(list(webui.Select[job, phase]{Label: "Phase", Load: jobPhases.Load, Options: jobPhases.Options})))
	assert.NoError(t, compileOf(list(webui.Select[job, string]{Label: "Phase", Load: func(j job) []string { return []string{string(j.Phases[0])} }})))
	refuses(t, editorErrors(t, list(webui.Select[job, phase]{Label: "Phase"})), "Cards.Badge", "no Load")
	refuses(t, editorErrors(t, list(jobPhases)), "Cards.Badge", "Store")

	h := streamApp(list(webui.Select[job, phase]{Label: "Phase", Load: jobPhases.Load, Options: jobPhases.Options}))
	// The badge is on the item, and the filter that the badge makes offers it as an option: the items are what is looked at.
	assert.DeepEqual(t, items(pageOf(t, h, "/admin/p")), []string{"x Done"})
}

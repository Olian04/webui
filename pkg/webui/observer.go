package webui

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/Olian04/webui/internal/ir"
)

// Observer is told what an app does, so that the program can count and time it, or keep a record of it: with Prometheus, by the [github.com/Olian04/webui/pkg/prom] package, or with
// whatever else it uses, by an Observer of its own. It is told, and it only observes: nothing it does changes an answer, and the app serves none of what it collects. Set them as
// App.Observers, as many as the program has, each told of every event; left empty, an app counts nothing. Observe is called from many requests at once, so an Observer must be safe for
// concurrent use, and it is called as the app works, so it should not block. One that panics is recovered and logged, and the others are told all the same.
//
// What it is told is an [Event], one of a few small types that are listed below, and it tells them apart with a type switch:
//
//	func (o *counter) Observe(_ context.Context, e webui.Event) {
//		switch e := e.(type) {
//		case webui.RequestFinished:
//			o.requests.Add(e.Page, e.Status)
//		case webui.ActionAnswered:
//			o.actions.Add(e.Page, e.Result.String())
//		}
//	}
//
// An Observer that does not care about an event ignores it, and that is what lets the library tell it more: a later version that has a new kind of event, or a new field in
// one, changes nothing for an Observer that was written before it, which does not see the new event, and still builds. The release notes list what is new. That is also what lets
// one program have several, each for what it cares about: a counter for the requests, a log for the actions.
//
// The context is the request's, which the program's own middleware has put what it knows of the request in: who the visitor is, say, for an Observer that keeps an audit log of
// the actions. The events say what was done and where, and nothing of who did it, since the library does not know. The context is the request's, so it is cancelled when the visitor
// leaves, and an Observer that keeps what it is told after Observe returns does not keep the context.
//
// Every page is named by its path template, "/device/{id}", and never by the address that was asked for, so that what an Observer keys by does not grow with the data.
type Observer interface {
	Observe(ctx context.Context, e Event)
}

// Event is something that the app did and tells its [Observer]: a [RequestStarted], a [RequestFinished], a [PanelLoaded], an [ActionAnswered], an [Exported], a [Searched], a [SearchFailed] or a
// [NavFailed]. Only the library makes them, so an Observer is only ever handed one of these.
type Event interface {
	event()
}

// RequestStarted is a request to a page that was received, before it is answered, which is what counts the requests that are in flight. It is told for every request to a page, and
// not for the assets.
type RequestStarted struct{}

// RequestFinished is a request to a page that has been answered.
type RequestFinished struct {
	// Page is the page that answered, by its path template.
	Page string

	// Method is the request's HTTP method.
	Method string

	// Status is what the handler wrote, 200 for a handler that wrote none.
	Status int

	// Started is when the request was received.
	Started time.Time
}

// PanelLoaded is one of the application's own Load functions that has run.
type PanelLoaded struct {
	// Page is the page it is on, by its path template.
	Page string

	// Kind is what it loaded.
	Kind LoadKind

	// Started is when the Load was started.
	Started time.Time

	// Err is the error that it ended with, nil for none. A visitor who left makes a Load fail with [context.Canceled], which is not the application's fault.
	Err error
}

// ActionAnswered is an action that has been answered.
type ActionAnswered struct {
	// Page is the page it is on, by its path template.
	Page string

	// Result is what it came to.
	Result ActionResult
}

// Exported is a table that has been exported.
type Exported struct {
	// Page is the page it is on, by its path template.
	Page string

	// Format is what it was exported as.
	Format ExportFormat
}

// Searched is a search that has been answered, across every page that is searched.
type Searched struct {
	// Started is when it was started.
	Started time.Time
}

// SearchFailed is a page whose Search failed or timed out, and is left out of the results.
type SearchFailed struct {
	// Page is the page, by its path template.
	Page string
}

// NavFailed is a page whose NavEntries failed or timed out, and is left out of the sidebar.
type NavFailed struct {
	// Page is the page, by its path template.
	Page string
}

func (RequestStarted) event()  {}
func (RequestFinished) event() {}
func (PanelLoaded) event()     {}
func (ActionAnswered) event()  {}
func (Exported) event()        {}
func (Searched) event()        {}
func (SearchFailed) event()    {}
func (NavFailed) event()       {}

// LoadKind is what a [PanelLoaded] event is a Load of: a closed set, with a name for each that String says.
type LoadKind uint8

// The kinds.
const (
	LoadForm LoadKind = iota
	LoadEditor
	LoadTable
	LoadList
	LoadCards
	LoadCalendar
	LoadDiff
	LoadMarkdown
	LoadUpload
	LoadToolbar

	// LoadWhen is the condition of a [When].
	LoadWhen

	// LoadOptions is the options of a select that reads them.
	LoadOptions

	// LoadExport is the rows of a table that is exported.
	LoadExport
)

var loadKindNames = ir.LoadKinds

// loadKinds is the kind that the runtime's name stands for.
var loadKinds = map[string]LoadKind{
	ir.LoadForm: LoadForm, ir.LoadEditor: LoadEditor, ir.LoadTable: LoadTable, ir.LoadList: LoadList, ir.LoadCards: LoadCards, ir.LoadCalendar: LoadCalendar,
	ir.LoadDiff: LoadDiff, ir.LoadMarkdown: LoadMarkdown, ir.LoadUpload: LoadUpload, ir.LoadToolbar: LoadToolbar, ir.LoadWhen: LoadWhen,
	ir.LoadOptions: LoadOptions, ir.LoadExport: LoadExport,
}

// String is the kind's name, as a metric labels it: "form", "table", "when".
func (k LoadKind) String() string {
	if int(k) < len(loadKindNames) {
		return loadKindNames[k]
	}
	return fmt.Sprintf("LoadKind(%d)", uint8(k))
}

// ActionResult is what an action came to: a closed set, with a name for each that String says.
type ActionResult uint8

// The results.
const (
	ActionSuccess ActionResult = iota
	ActionWarning
	ActionFailure

	// ActionReject is a field that was refused by the action's own checks.
	ActionReject

	// ActionInvalid is an action that the rules of its fields refused before it ran.
	ActionInvalid

	// ActionDenied is an action that its Guard refused the visitor.
	ActionDenied

	// ActionError is an action whose Run failed.
	ActionError
)

var actionResultNames = ir.Results

// actionResults is the result that the runtime's name stands for.
var actionResults = map[string]ActionResult{
	ir.ResultSuccess: ActionSuccess, ir.ResultWarning: ActionWarning, ir.ResultFailure: ActionFailure, ir.ResultReject: ActionReject,
	ir.ResultInvalid: ActionInvalid, ir.ResultDenied: ActionDenied, ir.ResultError: ActionError,
}

// String is the result's name, as a metric labels it: "success", "denied".
func (r ActionResult) String() string {
	if int(r) < len(actionResultNames) {
		return actionResultNames[r]
	}
	return fmt.Sprintf("ActionResult(%d)", uint8(r))
}

// ExportFormat is what a table was exported as.
type ExportFormat uint8

// The formats.
const (
	ExportCSV ExportFormat = iota
	ExportJSON
)

// String is the format's name, as a metric labels it: "csv", "json".
func (f ExportFormat) String() string {
	switch f {
	case ExportCSV:
		return "csv"
	case ExportJSON:
		return "json"
	}
	return fmt.Sprintf("ExportFormat(%d)", uint8(f))
}

// observing is the [Observer]s as the runtime is told: the runtime says what happened in plain values, and this makes of each the [Event] that every Observer is handed. The names that
// the runtime gives are the ones that the String methods above say.
type observing struct {
	os  []Observer
	log *slog.Logger
}

func observerOf(os []Observer, log *slog.Logger) ir.Observer {
	if len(os) == 0 {
		return nil
	}
	return observing{os, log}
}

// tell hands an event to each Observer, in order. One that panics is logged and the rest are told all the same: what counts is not a reason for a request to fail.
func (v observing) tell(ctx context.Context, e Event) {
	for _, o := range v.os {
		func() {
			defer func() {
				if r := recover(); r != nil && v.log != nil {
					v.log.Error("webui: an Observer panicked", "event", fmt.Sprintf("%T", e), "panic", r)
				}
			}()
			o.Observe(ctx, e)
		}()
	}
}

func (v observing) Begin(ctx context.Context) func(page, method string, status int, started time.Time) {
	v.tell(ctx, RequestStarted{})
	return func(page, method string, status int, started time.Time) {
		v.tell(ctx, RequestFinished{Page: page, Method: method, Status: status, Started: started})
	}
}

func (v observing) Load(ctx context.Context, page, kind string, started time.Time, err error) {
	if k, ok := loadKinds[kind]; ok {
		v.tell(ctx, PanelLoaded{Page: page, Kind: k, Started: started, Err: err})
	}
}

func (v observing) Action(ctx context.Context, page, result string) {
	if r, ok := actionResults[result]; ok {
		v.tell(ctx, ActionAnswered{Page: page, Result: r})
	}
}

func (v observing) Export(ctx context.Context, page, format string) {
	switch format {
	case "csv":
		v.tell(ctx, Exported{Page: page, Format: ExportCSV})
	case "json":
		v.tell(ctx, Exported{Page: page, Format: ExportJSON})
	}
}

func (v observing) Search(ctx context.Context, started time.Time) {
	v.tell(ctx, Searched{Started: started})
}
func (v observing) SearchFailed(ctx context.Context, page string) {
	v.tell(ctx, SearchFailed{Page: page})
}
func (v observing) NavFailed(ctx context.Context, page string) { v.tell(ctx, NavFailed{Page: page}) }

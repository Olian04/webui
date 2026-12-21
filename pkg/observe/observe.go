// Package observe is what an app tells the program about what it does, so that the program can count it, time it or keep a record of it: an [Observer], which is given to an app as
// its App.Observers, and the [Event]s that it is told. It is its own package so that the events, which are what an app only needs to write an Observer of its own, are not names
// in the package that every app imports: most programs count with the [github.com/Olian04/webui/pkg/prom] package, or do not count, and never write one.
//
//	reg := prometheus.NewRegistry()
//	counter, err := prom.New(reg)
//	handler := webui.App{Observers: []observe.Observer{counter, activityLog}, Pages: pages}.MustCompile("/admin")
package observe

import (
	"context"
	"fmt"
	"time"

	"github.com/Olian04/webui/internal/correlation"
)

// Observer is told what an app does, so that the program can count and time it, or keep a record of it: with Prometheus, by the [github.com/Olian04/webui/pkg/prom] package, or with
// whatever else it uses, by an Observer of its own. It is told, and it only observes: nothing it does changes an answer, and the app serves none of what it collects. Set them as
// [webui.App.Observers], as many as the program has, each told of every event; left empty, an app counts nothing. Observe is called from many requests at once, so an Observer must be safe for
// concurrent use, and it is called as the app works, so it should not block. One that panics is recovered and logged, and the others are told all the same.
//
// What it is told is an [Event], one of a few small types that are listed below, and it tells them apart with a type switch:
//
//	func (o *counter) Observe(e observe.Event) {
//		switch e := e.(type) {
//		case observe.RequestFinished:
//			o.requests.Add(e.Page, e.Status)
//		case observe.ActionFinished:
//			o.actions.Add(e.Page, e.Result.String())
//		}
//	}
//
// An Observer that does not care about an event ignores it, and that is what lets the library tell it more: a later version that has a new kind of event, or a new field in
// one, changes nothing for an Observer that was written before it, which does not see the new event, and still builds. The release notes list what is new. That is also what lets
// one program have several, each for what it cares about: a counter for the requests, a log for the actions.
//
// What an Observer is told is what each event says and nothing more: the library hands it no request, no context and nothing of the visitor, since an Observer is often written by
// someone other than the program that runs it, and what is not in an event is not exposed to it.
//
// Every page is named by its path template, "/device/{id}", and never by the address that was asked for, so that what an Observer keys by does not grow with the data.
type Observer interface {
	Observe(e Event)
}

// CorrelationID is the identifier of the request that ctx belongs to: 32 hexadecimal digits, in the form of a W3C trace-id, that the library makes when it receives the request, which every context that the application's own code is handed
// carries (a Load, a Run, a Guard, a Format), that the request's events carry in their CorrelationID, and that the lines of the log that are about it carry as "correlation_id". Use it as the
// trace identifier of the calls that the request makes to other services, so that what they log can be joined to what this app logged. It is "" for a context that is not a request's.
//
// It has the form of a W3C trace-id, so it can be sent on as one in a traceparent header or given to a tracer as a trace identifier. It is the library's own: the app does not take one from a header
// of the request, since a visitor who chose it could make two requests one.
func CorrelationID(ctx context.Context) string { return correlation.From(ctx) }

// Event is something that the app did and tells its [Observer]. Only the library makes them, so an Observer is only ever handed one of these.
//
// Every event is named <Subject><Outcome>, and nothing else. The Subject is one of the app's operations: Request, Load, Action, Export, Search, SearchPage (one page's Search) or NavEntries
// (one page's). The Outcome is one of three words, which mean the same for every Subject:
//
//   - Started: the operation began. Every operation has one, and it says which operation it is (Page, Kind, Format).
//   - Finished: it ran to its end. What it came to is a field of the event (Status, Result), and never a different name.
//   - Failed: it ended in an error of the application's: it carries the Err. A visitor who left makes it fail with [context.Canceled], which is not the application's fault. A Request and a
//     Search have none: a request is answered whatever its status, and a search is answered with the pages that did not fail left out.
//
// An operation has an OperationID, which its Started, and the one Finished or Failed that follows it, all carry, and each of those two also carries Started, the time that its Started was told.
// CorrelationID says which request every event is of, and OperationID which operation, so a log is joined by the one and the pairs by the other. A test of this package enforces
// the names and the fields, so an event that is added is one of these words after one of these subjects.
type Event interface {
	event()
}

// RequestStarted is a request to a page that was received, before it is answered, which is what counts the requests that are in flight. It is told for every request to a page, and not for the assets.
type RequestStarted struct {
	// CorrelationID is the identifier of the request that this happened in, 32 hexadecimal digits, in the form of a W3C trace-id, that the library makes when the request is received. Every event of one request carries the same one,
	// and the request's context carries it to the application's own code, where [CorrelationID] reads it back.
	CorrelationID string

	// OperationID identifies this operation, and is not an OpenTelemetry span: it only joins the events of the operation.
	//
	// It is 16 hexadecimal digits, in the form of a W3C parent-id, that is made for it, and that its Finished or its Failed carries too, so that the two are joined in a log.
	OperationID string

	// Page is the page that answers, by its path template.
	Page string

	// Method is the request's HTTP method.
	Method string
}

// RequestFinished is a request to a page that has been answered.
type RequestFinished struct {
	// CorrelationID is the identifier of the request that this happened in, 32 hexadecimal digits, in the form of a W3C trace-id, that the library makes when the request is received. Every event of one request carries the same one,
	// and the request's context carries it to the application's own code, where [CorrelationID] reads it back.
	CorrelationID string

	// OperationID is the OperationID of the Started event that this ends, so that the pair is joined in a log.
	OperationID string

	// Page is the page that answered, by its path template.
	Page string

	// Method is the request's HTTP method.
	Method string

	// Status is what the handler wrote, 200 for a handler that wrote none.
	Status int

	// Started is when the matching Started event was told.
	Started time.Time
}

// LoadStarted is one of the application's own Load functions that is about to run.
type LoadStarted struct {
	// CorrelationID is the identifier of the request that this happened in, 32 hexadecimal digits, in the form of a W3C trace-id, that the library makes when the request is received. Every event of one request carries the same one,
	// and the request's context carries it to the application's own code, where [CorrelationID] reads it back.
	CorrelationID string

	// OperationID identifies this operation, and is not an OpenTelemetry span: it only joins the events of the operation.
	//
	// It is 16 hexadecimal digits, in the form of a W3C parent-id, that is made for it, and that its Finished or its Failed carries too, so that the two are joined in a log.
	OperationID string

	// Page is the page it is on, by its path template.
	Page string

	// Kind is what it loaded.
	Kind LoadKind
}

// LoadFinished is one of the application's own Load functions that has returned.
type LoadFinished struct {
	// CorrelationID is the identifier of the request that this happened in, 32 hexadecimal digits, in the form of a W3C trace-id, that the library makes when the request is received. Every event of one request carries the same one,
	// and the request's context carries it to the application's own code, where [CorrelationID] reads it back.
	CorrelationID string

	// OperationID is the OperationID of the Started event that this ends, so that the pair is joined in a log.
	OperationID string

	// Page is the page it is on, by its path template.
	Page string

	// Kind is what it loaded.
	Kind LoadKind

	// Started is when the matching Started event was told.
	Started time.Time
}

// LoadFailed is one of the application's own Load functions that returned an error.
type LoadFailed struct {
	// CorrelationID is the identifier of the request that this happened in, 32 hexadecimal digits, in the form of a W3C trace-id, that the library makes when the request is received. Every event of one request carries the same one,
	// and the request's context carries it to the application's own code, where [CorrelationID] reads it back.
	CorrelationID string

	// OperationID is the OperationID of the Started event that this ends, so that the pair is joined in a log.
	OperationID string

	// Page is the page it is on, by its path template.
	Page string

	// Kind is what it loaded.
	Kind LoadKind

	// Started is when the matching Started event was told.
	Started time.Time

	// Err is the error that it ended with.
	Err error
}

// ActionStarted is an action that is about to be answered: its Guard and its Run, or the rules of its fields.
type ActionStarted struct {
	// CorrelationID is the identifier of the request that this happened in, 32 hexadecimal digits, in the form of a W3C trace-id, that the library makes when the request is received. Every event of one request carries the same one,
	// and the request's context carries it to the application's own code, where [CorrelationID] reads it back.
	CorrelationID string

	// OperationID identifies this operation, and is not an OpenTelemetry span: it only joins the events of the operation.
	//
	// It is 16 hexadecimal digits, in the form of a W3C parent-id, that is made for it, and that its Finished or its Failed carries too, so that the two are joined in a log.
	OperationID string

	// Page is the page it is on, by its path template.
	Page string
}

// ActionFinished is an action that has been answered, with what it came to.
type ActionFinished struct {
	// CorrelationID is the identifier of the request that this happened in, 32 hexadecimal digits, in the form of a W3C trace-id, that the library makes when the request is received. Every event of one request carries the same one,
	// and the request's context carries it to the application's own code, where [CorrelationID] reads it back.
	CorrelationID string

	// OperationID is the OperationID of the Started event that this ends, so that the pair is joined in a log.
	OperationID string

	// Page is the page it is on, by its path template.
	Page string

	// Result is what it came to.
	Result ActionResult

	// Started is when the matching Started event was told.
	Started time.Time
}

// ActionFailed is an action whose Run returned an error.
type ActionFailed struct {
	// CorrelationID is the identifier of the request that this happened in, 32 hexadecimal digits, in the form of a W3C trace-id, that the library makes when the request is received. Every event of one request carries the same one,
	// and the request's context carries it to the application's own code, where [CorrelationID] reads it back.
	CorrelationID string

	// OperationID is the OperationID of the Started event that this ends, so that the pair is joined in a log.
	OperationID string

	// Page is the page it is on, by its path template.
	Page string

	// Started is when the matching Started event was told.
	Started time.Time

	// Err is the error that it ended with.
	Err error
}

// ExportStarted is a table that is about to be exported.
type ExportStarted struct {
	// CorrelationID is the identifier of the request that this happened in, 32 hexadecimal digits, in the form of a W3C trace-id, that the library makes when the request is received. Every event of one request carries the same one,
	// and the request's context carries it to the application's own code, where [CorrelationID] reads it back.
	CorrelationID string

	// OperationID identifies this operation, and is not an OpenTelemetry span: it only joins the events of the operation.
	//
	// It is 16 hexadecimal digits, in the form of a W3C parent-id, that is made for it, and that its Finished or its Failed carries too, so that the two are joined in a log.
	OperationID string

	// Page is the page it is on, by its path template.
	Page string

	// Format is what it is exported as.
	Format ExportFormat
}

// ExportFinished is a table that has been exported.
type ExportFinished struct {
	// CorrelationID is the identifier of the request that this happened in, 32 hexadecimal digits, in the form of a W3C trace-id, that the library makes when the request is received. Every event of one request carries the same one,
	// and the request's context carries it to the application's own code, where [CorrelationID] reads it back.
	CorrelationID string

	// OperationID is the OperationID of the Started event that this ends, so that the pair is joined in a log.
	OperationID string

	// Page is the page it is on, by its path template.
	Page string

	// Format is what it is exported as.
	Format ExportFormat

	// Started is when the matching Started event was told.
	Started time.Time
}

// ExportFailed is a table whose export was stopped by an error: of its options, or of the Load that reads its rows.
type ExportFailed struct {
	// CorrelationID is the identifier of the request that this happened in, 32 hexadecimal digits, in the form of a W3C trace-id, that the library makes when the request is received. Every event of one request carries the same one,
	// and the request's context carries it to the application's own code, where [CorrelationID] reads it back.
	CorrelationID string

	// OperationID is the OperationID of the Started event that this ends, so that the pair is joined in a log.
	OperationID string

	// Page is the page it is on, by its path template.
	Page string

	// Format is what it is exported as.
	Format ExportFormat

	// Started is when the matching Started event was told.
	Started time.Time

	// Err is the error that it ended with.
	Err error
}

// SearchStarted is a search that is about to ask the pages that are searched.
type SearchStarted struct {
	// CorrelationID is the identifier of the request that this happened in, 32 hexadecimal digits, in the form of a W3C trace-id, that the library makes when the request is received. Every event of one request carries the same one,
	// and the request's context carries it to the application's own code, where [CorrelationID] reads it back.
	CorrelationID string

	// OperationID identifies this operation, and is not an OpenTelemetry span: it only joins the events of the operation.
	//
	// It is 16 hexadecimal digits, in the form of a W3C parent-id, that is made for it, and that its Finished or its Failed carries too, so that the two are joined in a log.
	OperationID string
}

// SearchFinished is a search that has been answered, across every page that is searched. A page whose part of it failed is a [SearchPageFailed], and the search is finished all the same.
type SearchFinished struct {
	// CorrelationID is the identifier of the request that this happened in, 32 hexadecimal digits, in the form of a W3C trace-id, that the library makes when the request is received. Every event of one request carries the same one,
	// and the request's context carries it to the application's own code, where [CorrelationID] reads it back.
	CorrelationID string

	// OperationID is the OperationID of the Started event that this ends, so that the pair is joined in a log.
	OperationID string

	// Started is when the matching Started event was told.
	Started time.Time
}

// SearchPageStarted is one page's Search that is about to run, for a search.
type SearchPageStarted struct {
	// CorrelationID is the identifier of the request that this happened in, 32 hexadecimal digits, in the form of a W3C trace-id, that the library makes when the request is received. Every event of one request carries the same one,
	// and the request's context carries it to the application's own code, where [CorrelationID] reads it back.
	CorrelationID string

	// OperationID identifies this operation, and is not an OpenTelemetry span: it only joins the events of the operation.
	//
	// It is 16 hexadecimal digits, in the form of a W3C parent-id, that is made for it, and that its Finished or its Failed carries too, so that the two are joined in a log.
	OperationID string

	// Page is the page it is on, by its path template.
	Page string
}

// SearchPageFinished is one page's Search that has returned.
type SearchPageFinished struct {
	// CorrelationID is the identifier of the request that this happened in, 32 hexadecimal digits, in the form of a W3C trace-id, that the library makes when the request is received. Every event of one request carries the same one,
	// and the request's context carries it to the application's own code, where [CorrelationID] reads it back.
	CorrelationID string

	// OperationID is the OperationID of the Started event that this ends, so that the pair is joined in a log.
	OperationID string

	// Page is the page it is on, by its path template.
	Page string

	// Started is when the matching Started event was told.
	Started time.Time
}

// SearchPageFailed is one page's Search that failed or timed out, and is left out of the results.
type SearchPageFailed struct {
	// CorrelationID is the identifier of the request that this happened in, 32 hexadecimal digits, in the form of a W3C trace-id, that the library makes when the request is received. Every event of one request carries the same one,
	// and the request's context carries it to the application's own code, where [CorrelationID] reads it back.
	CorrelationID string

	// OperationID is the OperationID of the Started event that this ends, so that the pair is joined in a log.
	OperationID string

	// Page is the page it is on, by its path template.
	Page string

	// Started is when the matching Started event was told.
	Started time.Time

	// Err is the error that it ended with.
	Err error
}

// NavEntriesStarted is one page's NavEntries that is about to run, for the sidebar.
type NavEntriesStarted struct {
	// CorrelationID is the identifier of the request that this happened in, 32 hexadecimal digits, in the form of a W3C trace-id, that the library makes when the request is received. Every event of one request carries the same one,
	// and the request's context carries it to the application's own code, where [CorrelationID] reads it back.
	CorrelationID string

	// OperationID identifies this operation, and is not an OpenTelemetry span: it only joins the events of the operation.
	//
	// It is 16 hexadecimal digits, in the form of a W3C parent-id, that is made for it, and that its Finished or its Failed carries too, so that the two are joined in a log.
	OperationID string

	// Page is the page it is on, by its path template.
	Page string
}

// NavEntriesFinished is one page's NavEntries that has returned.
type NavEntriesFinished struct {
	// CorrelationID is the identifier of the request that this happened in, 32 hexadecimal digits, in the form of a W3C trace-id, that the library makes when the request is received. Every event of one request carries the same one,
	// and the request's context carries it to the application's own code, where [CorrelationID] reads it back.
	CorrelationID string

	// OperationID is the OperationID of the Started event that this ends, so that the pair is joined in a log.
	OperationID string

	// Page is the page it is on, by its path template.
	Page string

	// Started is when the matching Started event was told.
	Started time.Time
}

// NavEntriesFailed is one page's NavEntries that failed or timed out, and is left out of the sidebar.
type NavEntriesFailed struct {
	// CorrelationID is the identifier of the request that this happened in, 32 hexadecimal digits, in the form of a W3C trace-id, that the library makes when the request is received. Every event of one request carries the same one,
	// and the request's context carries it to the application's own code, where [CorrelationID] reads it back.
	CorrelationID string

	// OperationID is the OperationID of the Started event that this ends, so that the pair is joined in a log.
	OperationID string

	// Page is the page it is on, by its path template.
	Page string

	// Started is when the matching Started event was told.
	Started time.Time

	// Err is the error that it ended with.
	Err error
}

func (RequestStarted) event()     {}
func (RequestFinished) event()    {}
func (LoadStarted) event()        {}
func (LoadFinished) event()       {}
func (LoadFailed) event()         {}
func (ActionStarted) event()      {}
func (ActionFinished) event()     {}
func (ActionFailed) event()       {}
func (ExportStarted) event()      {}
func (ExportFinished) event()     {}
func (ExportFailed) event()       {}
func (SearchStarted) event()      {}
func (SearchFinished) event()     {}
func (SearchPageStarted) event()  {}
func (SearchPageFinished) event() {}
func (SearchPageFailed) event()   {}
func (NavEntriesStarted) event()  {}
func (NavEntriesFinished) event() {}
func (NavEntriesFailed) event()   {}

// LoadKind is what a [LoadFinished] event is a Load of: a closed set, with a name for each that String says.
type LoadKind uint8

// The kinds.
const (
	LoadForm LoadKind = iota
	LoadEditor
	LoadTable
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

	// LoadFeed is the items of a [webui.Feed], as LoadCards is of Cards.
	LoadFeed
)

var loadKindNames = [...]string{"form", "editor", "table", "cards", "calendar", "diff", "markdown", "upload", "toolbar", "when", "options", "export", "feed"}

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
)

var actionResultNames = [...]string{"success", "warning", "failure", "reject", "invalid", "denied"}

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

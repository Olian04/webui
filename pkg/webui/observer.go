package webui

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/Olian04/webui/internal/correlation"
	"github.com/Olian04/webui/internal/ir"
	"github.com/Olian04/webui/pkg/observe"
)

// loadKinds is the kind that the runtime's name stands for.
var loadKinds = map[string]observe.LoadKind{
	ir.LoadForm: observe.LoadForm, ir.LoadEditor: observe.LoadEditor, ir.LoadTable: observe.LoadTable, ir.LoadCards: observe.LoadCards,
	ir.LoadCalendar: observe.LoadCalendar, ir.LoadDiff: observe.LoadDiff, ir.LoadMarkdown: observe.LoadMarkdown, ir.LoadUpload: observe.LoadUpload,
	ir.LoadToolbar: observe.LoadToolbar, ir.LoadWhen: observe.LoadWhen, ir.LoadOptions: observe.LoadOptions, ir.LoadExport: observe.LoadExport,
	ir.LoadFeed: observe.LoadFeed,
}

// actionResults is the result that the runtime's name stands for.
var actionResults = map[string]observe.ActionResult{
	ir.ResultSuccess: observe.ActionSuccess, ir.ResultWarning: observe.ActionWarning, ir.ResultFailure: observe.ActionFailure, ir.ResultReject: observe.ActionReject,
	ir.ResultInvalid: observe.ActionInvalid, ir.ResultDenied: observe.ActionDenied,
}

// observing is the [observe.Observer]s as the runtime is told: the runtime says what happened in plain values, and this makes of each the [observe.Event] that every Observer is handed. The names that
// the runtime gives are the ones that the String methods of the observe package say.
type observing struct {
	os  []observe.Observer
	log *slog.Logger
}

func observerOf(os []observe.Observer, log *slog.Logger) ir.Observer {
	if len(os) == 0 {
		return nil
	}
	if log != nil {
		log = slog.New(correlation.Handler(log.Handler()))
	}
	return observing{os, log}
}

// tell hands an event to each Observer, in order. One that panics is logged and the rest are told all the same: what counts is not a reason for a request to fail.
func (v observing) tell(ctx context.Context, e observe.Event) {
	for _, o := range v.os {
		func() {
			defer func() {
				if r := recover(); r != nil && v.log != nil {
					v.log.ErrorContext(ctx, "webui: an Observer panicked", "event", fmt.Sprintf("%T", e), "panic", r)
				}
			}()
			o.Observe(e)
		}()
	}
}

// exportFormats is the format that the runtime's name stands for.
var exportFormats = map[string]observe.ExportFormat{ir.FormatCSV: observe.ExportCSV, ir.FormatJSON: observe.ExportJSON}

func (v observing) Begin(ctx context.Context, page, method string) func(status int) {
	id, op, started := correlation.From(ctx), correlation.NewOperation(), time.Now()
	v.tell(ctx, observe.RequestStarted{CorrelationID: id, OperationID: op, Page: page, Method: method})
	return func(status int) {
		v.tell(ctx, observe.RequestFinished{CorrelationID: id, OperationID: op, Page: page, Method: method, Status: status, Started: started})
	}
}

func (v observing) Load(ctx context.Context, page, kind string) func(err error) {
	k, ok := loadKinds[kind]
	if !ok {
		return func(error) {}
	}
	id, op, started := correlation.From(ctx), correlation.NewOperation(), time.Now()
	v.tell(ctx, observe.LoadStarted{CorrelationID: id, OperationID: op, Page: page, Kind: k})
	return func(err error) {
		if err != nil {
			v.tell(ctx, observe.LoadFailed{CorrelationID: id, OperationID: op, Page: page, Kind: k, Started: started, Err: err})
			return
		}
		v.tell(ctx, observe.LoadFinished{CorrelationID: id, OperationID: op, Page: page, Kind: k, Started: started})
	}
}

func (v observing) Action(ctx context.Context, page string) func(result string, err error) {
	id, op, started := correlation.From(ctx), correlation.NewOperation(), time.Now()
	v.tell(ctx, observe.ActionStarted{CorrelationID: id, OperationID: op, Page: page})
	return func(result string, err error) {
		if err != nil {
			v.tell(ctx, observe.ActionFailed{CorrelationID: id, OperationID: op, Page: page, Started: started, Err: err})
			return
		}
		if r, ok := actionResults[result]; ok {
			v.tell(ctx, observe.ActionFinished{CorrelationID: id, OperationID: op, Page: page, Result: r, Started: started})
		}
	}
}

func (v observing) Export(ctx context.Context, page, format string) func(err error) {
	f, ok := exportFormats[format]
	if !ok {
		return func(error) {}
	}
	id, op, started := correlation.From(ctx), correlation.NewOperation(), time.Now()
	v.tell(ctx, observe.ExportStarted{CorrelationID: id, OperationID: op, Page: page, Format: f})
	return func(err error) {
		if err != nil {
			v.tell(ctx, observe.ExportFailed{CorrelationID: id, OperationID: op, Page: page, Format: f, Started: started, Err: err})
			return
		}
		v.tell(ctx, observe.ExportFinished{CorrelationID: id, OperationID: op, Page: page, Format: f, Started: started})
	}
}

func (v observing) Search(ctx context.Context) func() {
	id, op, started := correlation.From(ctx), correlation.NewOperation(), time.Now()
	v.tell(ctx, observe.SearchStarted{CorrelationID: id, OperationID: op})
	return func() { v.tell(ctx, observe.SearchFinished{CorrelationID: id, OperationID: op, Started: started}) }
}

func (v observing) SearchPage(ctx context.Context, page string) func(err error) {
	id, op, started := correlation.From(ctx), correlation.NewOperation(), time.Now()
	v.tell(ctx, observe.SearchPageStarted{CorrelationID: id, OperationID: op, Page: page})
	return func(err error) {
		if err != nil {
			v.tell(ctx, observe.SearchPageFailed{CorrelationID: id, OperationID: op, Page: page, Started: started, Err: err})
			return
		}
		v.tell(ctx, observe.SearchPageFinished{CorrelationID: id, OperationID: op, Page: page, Started: started})
	}
}

func (v observing) NavEntries(ctx context.Context, page string) func(err error) {
	id, op, started := correlation.From(ctx), correlation.NewOperation(), time.Now()
	v.tell(ctx, observe.NavEntriesStarted{CorrelationID: id, OperationID: op, Page: page})
	return func(err error) {
		if err != nil {
			v.tell(ctx, observe.NavEntriesFailed{CorrelationID: id, OperationID: op, Page: page, Started: started, Err: err})
			return
		}
		v.tell(ctx, observe.NavEntriesFinished{CorrelationID: id, OperationID: op, Page: page, Started: started})
	}
}

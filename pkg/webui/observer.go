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
	ir.LoadForm: observe.LoadForm, ir.LoadEditor: observe.LoadEditor, ir.LoadTable: observe.LoadTable, ir.LoadList: observe.LoadList, ir.LoadCards: observe.LoadCards,
	ir.LoadCalendar: observe.LoadCalendar, ir.LoadDiff: observe.LoadDiff, ir.LoadMarkdown: observe.LoadMarkdown, ir.LoadUpload: observe.LoadUpload,
	ir.LoadToolbar: observe.LoadToolbar, ir.LoadWhen: observe.LoadWhen, ir.LoadOptions: observe.LoadOptions, ir.LoadExport: observe.LoadExport,
}

// actionResults is the result that the runtime's name stands for.
var actionResults = map[string]observe.ActionResult{
	ir.ResultSuccess: observe.ActionSuccess, ir.ResultWarning: observe.ActionWarning, ir.ResultFailure: observe.ActionFailure, ir.ResultReject: observe.ActionReject,
	ir.ResultInvalid: observe.ActionInvalid, ir.ResultDenied: observe.ActionDenied, ir.ResultError: observe.ActionError,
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

func (v observing) Begin(ctx context.Context) func(page, method string, status int, started time.Time) {
	id := correlation.From(ctx)
	v.tell(ctx, observe.RequestStarted{CorrelationID: id})
	return func(page, method string, status int, started time.Time) {
		v.tell(ctx, observe.RequestFinished{CorrelationID: id, Page: page, Method: method, Status: status, Started: started})
	}
}

func (v observing) Load(ctx context.Context, page, kind string, started time.Time, err error) {
	if k, ok := loadKinds[kind]; ok {
		v.tell(ctx, observe.LoadFinished{CorrelationID: correlation.From(ctx), Page: page, Kind: k, Started: started, Err: err})
	}
}

func (v observing) Action(ctx context.Context, page, result string) {
	if r, ok := actionResults[result]; ok {
		v.tell(ctx, observe.ActionFinished{CorrelationID: correlation.From(ctx), Page: page, Result: r})
	}
}

func (v observing) Export(ctx context.Context, page, format string) {
	id := correlation.From(ctx)
	switch format {
	case ir.FormatCSV:
		v.tell(ctx, observe.ExportFinished{CorrelationID: id, Page: page, Format: observe.ExportCSV})
	case ir.FormatJSON:
		v.tell(ctx, observe.ExportFinished{CorrelationID: id, Page: page, Format: observe.ExportJSON})
	}
}

func (v observing) Search(ctx context.Context, started time.Time) {
	v.tell(ctx, observe.SearchFinished{CorrelationID: correlation.From(ctx), Started: started})
}
func (v observing) SearchFailed(ctx context.Context, page string) {
	v.tell(ctx, observe.SearchFailed{CorrelationID: correlation.From(ctx), Page: page})
}
func (v observing) NavEntriesFailed(ctx context.Context, page string) {
	v.tell(ctx, observe.NavEntriesFailed{CorrelationID: correlation.From(ctx), Page: page})
}

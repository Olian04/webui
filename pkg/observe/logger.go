package observe

import (
	"context"
	"errors"
	"log/slog"
	"time"
)

// Logger is an [Observer] that writes each event to l as one structured line, each with the event's CorrelationID, so that the lines of one request can be joined. A nil l is [slog.Default].
//
// The level is what the event is worth: every Started, and a Load, a page's Search or NavEntries that finished, are Debug; a finished request, action, export or search is Info; a request that was
// answered with a status of 500 or more and a Load, an action or an export that failed are Error; and a page's Search or NavEntries that failed is Warn. A failure for a visitor who left is Debug. A program that wants
// fewer lines sets the level of l. This is for the record of what the app did; what went wrong inside it that the visitor was not told is [webui.App.Logger]'s, which Logger does not replace.
//
//	handler := webui.App{Observers: []observe.Observer{observe.Logger(slog.Default())}, Pages: pages}.MustCompile("/admin")
func Logger(l *slog.Logger) Observer {
	if l == nil {
		l = slog.Default()
	}
	return logger{l}
}

type logger struct{ l *slog.Logger }

func (g logger) Observe(e Event) {
	switch e := e.(type) {
	case RequestStarted:
		g.line(slog.LevelDebug, "request started", e.CorrelationID, slog.String("operation_id", e.OperationID), slog.String("page", e.Page), slog.String("method", e.Method))
	case RequestFinished:
		level := slog.LevelInfo
		if e.Status >= 500 {
			level = slog.LevelError
		}
		g.line(level, "request finished", e.CorrelationID, slog.String("operation_id", e.OperationID), slog.String("page", e.Page), slog.String("method", e.Method), slog.Int("status", e.Status), took(e.Started))
	case LoadStarted:
		g.line(slog.LevelDebug, "load started", e.CorrelationID, slog.String("operation_id", e.OperationID), slog.String("page", e.Page), slog.String("kind", e.Kind.String()))
	case LoadFinished:
		g.line(slog.LevelDebug, "load finished", e.CorrelationID, slog.String("operation_id", e.OperationID), slog.String("page", e.Page), slog.String("kind", e.Kind.String()), took(e.Started))
	case LoadFailed:
		g.line(failed(e.Err, slog.LevelError), "load failed", e.CorrelationID, slog.String("operation_id", e.OperationID), slog.String("page", e.Page), slog.String("kind", e.Kind.String()), took(e.Started), slog.String("err", e.Err.Error()))
	case ActionStarted:
		g.line(slog.LevelDebug, "action started", e.CorrelationID, slog.String("operation_id", e.OperationID), slog.String("page", e.Page))
	case ActionFinished:
		g.line(slog.LevelInfo, "action finished", e.CorrelationID, slog.String("operation_id", e.OperationID), slog.String("page", e.Page), slog.String("result", e.Result.String()), took(e.Started))
	case ActionFailed:
		g.line(failed(e.Err, slog.LevelError), "action failed", e.CorrelationID, slog.String("operation_id", e.OperationID), slog.String("page", e.Page), took(e.Started), slog.String("err", e.Err.Error()))
	case ExportStarted:
		g.line(slog.LevelDebug, "export started", e.CorrelationID, slog.String("operation_id", e.OperationID), slog.String("page", e.Page), slog.String("format", e.Format.String()))
	case ExportFinished:
		g.line(slog.LevelInfo, "export finished", e.CorrelationID, slog.String("operation_id", e.OperationID), slog.String("page", e.Page), slog.String("format", e.Format.String()), took(e.Started))
	case ExportFailed:
		g.line(failed(e.Err, slog.LevelError), "export failed", e.CorrelationID, slog.String("operation_id", e.OperationID), slog.String("page", e.Page), slog.String("format", e.Format.String()), took(e.Started), slog.String("err", e.Err.Error()))
	case SearchStarted:
		g.line(slog.LevelDebug, "search started", e.CorrelationID, slog.String("operation_id", e.OperationID))
	case SearchFinished:
		g.line(slog.LevelInfo, "search finished", e.CorrelationID, slog.String("operation_id", e.OperationID), took(e.Started))
	case SearchPageStarted:
		g.line(slog.LevelDebug, "search page started", e.CorrelationID, slog.String("operation_id", e.OperationID), slog.String("page", e.Page))
	case SearchPageFinished:
		g.line(slog.LevelDebug, "search page finished", e.CorrelationID, slog.String("operation_id", e.OperationID), slog.String("page", e.Page), took(e.Started))
	case SearchPageFailed:
		g.line(failed(e.Err, slog.LevelWarn), "search page failed", e.CorrelationID, slog.String("operation_id", e.OperationID), slog.String("page", e.Page), took(e.Started), slog.String("err", e.Err.Error()))
	case NavEntriesStarted:
		g.line(slog.LevelDebug, "nav entries started", e.CorrelationID, slog.String("operation_id", e.OperationID), slog.String("page", e.Page))
	case NavEntriesFinished:
		g.line(slog.LevelDebug, "nav entries finished", e.CorrelationID, slog.String("operation_id", e.OperationID), slog.String("page", e.Page), took(e.Started))
	case NavEntriesFailed:
		g.line(failed(e.Err, slog.LevelWarn), "nav entries failed", e.CorrelationID, slog.String("operation_id", e.OperationID), slog.String("page", e.Page), took(e.Started), slog.String("err", e.Err.Error()))
	}
}

func (g logger) line(level slog.Level, msg, id string, attrs ...slog.Attr) {
	g.l.LogAttrs(context.Background(), level, "webui: "+msg, append([]slog.Attr{slog.String("correlation_id", id)}, attrs...)...)
}

func took(started time.Time) slog.Attr { return slog.Duration("took", time.Since(started)) }

// failed is the level of a failure: a visitor who left is Debug, since it is not the application's fault, and any other is level.
func failed(err error, level slog.Level) slog.Level {
	if errors.Is(err, context.Canceled) {
		return slog.LevelDebug
	}
	return level
}

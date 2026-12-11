package observe

import (
	"context"
	"errors"
	"log/slog"
	"time"
)

// Logger is an [Observer] that writes each event to l as one structured line, each with the event's CorrelationID, so that the lines of one request can be joined. A nil l is [slog.Default].
//
// The level is what the event is worth: a request that started and a Load that ran are Debug, a finished request, an answered action, an export and a search are Info, a request that was
// answered with a status of 500 or more and a Load that failed (other than for a visitor who left) are Error, and a search or a sidebar entry that was left out is Warn. A program that wants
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
	ctx := context.Background()
	switch e := e.(type) {
	case RequestStarted:
		g.l.LogAttrs(ctx, slog.LevelDebug, "webui: request started", slog.String("correlation_id", e.CorrelationID))
	case RequestFinished:
		level := slog.LevelInfo
		if e.Status >= 500 {
			level = slog.LevelError
		}
		g.l.LogAttrs(ctx, level, "webui: request finished", slog.String("correlation_id", e.CorrelationID), slog.String("page", e.Page),
			slog.String("method", e.Method), slog.Int("status", e.Status), slog.Duration("took", time.Since(e.Started)))
	case LoadFinished:
		level, attrs := slog.LevelDebug, []slog.Attr{slog.String("correlation_id", e.CorrelationID), slog.String("page", e.Page),
			slog.String("kind", e.Kind.String()), slog.Duration("took", time.Since(e.Started))}
		if e.Err != nil {
			attrs = append(attrs, slog.String("err", e.Err.Error()))
			if !errors.Is(e.Err, context.Canceled) {
				level = slog.LevelError
			}
		}
		g.l.LogAttrs(ctx, level, "webui: load finished", attrs...)
	case ActionFinished:
		g.l.LogAttrs(ctx, slog.LevelInfo, "webui: action finished", slog.String("correlation_id", e.CorrelationID), slog.String("page", e.Page), slog.String("result", e.Result.String()))
	case ExportFinished:
		g.l.LogAttrs(ctx, slog.LevelInfo, "webui: export finished", slog.String("correlation_id", e.CorrelationID), slog.String("page", e.Page), slog.String("format", e.Format.String()))
	case SearchFinished:
		g.l.LogAttrs(ctx, slog.LevelInfo, "webui: search finished", slog.String("correlation_id", e.CorrelationID), slog.Duration("took", time.Since(e.Started)))
	case SearchFailed:
		g.l.LogAttrs(ctx, slog.LevelWarn, "webui: search failed", slog.String("correlation_id", e.CorrelationID), slog.String("page", e.Page))
	case NavEntriesFailed:
		g.l.LogAttrs(ctx, slog.LevelWarn, "webui: nav entries failed", slog.String("correlation_id", e.CorrelationID), slog.String("page", e.Page))
	}
}

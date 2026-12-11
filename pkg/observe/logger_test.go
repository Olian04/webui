package observe_test

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/Olian04/webui/pkg/observe"
)

func TestLoggerWritesEveryEventWithItsIDsAtTheLevelItIsWorth(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer
	o := observe.Logger(slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug})))
	now, c, s := time.Now(), "id1", "sp1"
	down := errors.New("db down")
	var levels []string
	for _, e := range []struct {
		e     observe.Event
		level string
	}{
		{observe.RequestStarted{CorrelationID: c, OperationID: s}, "DEBUG"},
		{observe.RequestFinished{CorrelationID: c, OperationID: s, Page: "/p", Method: "GET", Status: 200, Started: now}, "INFO"},
		{observe.RequestFinished{CorrelationID: c, OperationID: s, Page: "/p", Method: "GET", Status: 502, Started: now}, "ERROR"},
		{observe.LoadStarted{CorrelationID: c, OperationID: s}, "DEBUG"},
		{observe.LoadFinished{CorrelationID: c, OperationID: s, Started: now}, "DEBUG"},
		{observe.LoadFailed{CorrelationID: c, OperationID: s, Started: now, Err: down}, "ERROR"},
		{observe.LoadFailed{CorrelationID: c, OperationID: s, Started: now, Err: context.Canceled}, "DEBUG"}, // a visitor who left
		{observe.ActionStarted{CorrelationID: c, OperationID: s}, "DEBUG"},
		{observe.ActionFinished{CorrelationID: c, OperationID: s, Result: observe.ActionDenied, Started: now}, "INFO"},
		{observe.ActionFailed{CorrelationID: c, OperationID: s, Started: now, Err: down}, "ERROR"},
		{observe.ExportStarted{CorrelationID: c, OperationID: s}, "DEBUG"},
		{observe.ExportFinished{CorrelationID: c, OperationID: s, Started: now}, "INFO"},
		{observe.ExportFailed{CorrelationID: c, OperationID: s, Started: now, Err: down}, "ERROR"},
		{observe.SearchStarted{CorrelationID: c, OperationID: s}, "DEBUG"},
		{observe.SearchFinished{CorrelationID: c, OperationID: s, Started: now}, "INFO"},
		{observe.SearchPageStarted{CorrelationID: c, OperationID: s}, "DEBUG"},
		{observe.SearchPageFinished{CorrelationID: c, OperationID: s, Started: now}, "DEBUG"},
		{observe.SearchPageFailed{CorrelationID: c, OperationID: s, Started: now, Err: down}, "WARN"},
		{observe.NavEntriesStarted{CorrelationID: c, OperationID: s}, "DEBUG"},
		{observe.NavEntriesFinished{CorrelationID: c, OperationID: s, Started: now}, "DEBUG"},
		{observe.NavEntriesFailed{CorrelationID: c, OperationID: s, Started: now, Err: down}, "WARN"},
	} {
		o.Observe(e.e)
		levels = append(levels, e.level)
	}
	lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
	if len(lines) != 21 {
		t.Fatalf("want 21 lines, got %d:\n%s", len(lines), buf.String())
	}
	for i, l := range lines {
		for _, want := range []string{"correlation_id=id1", "operation_id=sp1", "level=" + levels[i]} {
			if !strings.Contains(l, want) {
				t.Errorf("line %d lacks %s: %s", i, want, l)
			}
		}
	}
	if !strings.Contains(lines[5], `err="db down"`) {
		t.Errorf("no error: %s", lines[5])
	}
}

func TestLoggerOfNilIsTheDefaultLogger(t *testing.T) {
	t.Parallel()

	observe.Logger(nil).Observe(observe.NavEntriesFinished{}) // does not panic
}

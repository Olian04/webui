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

func TestLoggerWritesEveryEventWithItsCorrelationIDAtTheLevelItIsWorth(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer
	o := observe.Logger(slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug})))
	now := time.Now()
	for _, e := range []observe.Event{
		observe.RequestStarted{CorrelationID: "id1"},
		observe.RequestFinished{CorrelationID: "id1", Page: "/p", Method: "GET", Status: 200, Started: now},
		observe.RequestFinished{CorrelationID: "id1", Page: "/p", Method: "GET", Status: 502, Started: now},
		observe.LoadFinished{CorrelationID: "id1", Page: "/p", Kind: observe.LoadForm, Started: now},
		observe.LoadFinished{CorrelationID: "id1", Page: "/p", Kind: observe.LoadTable, Started: now, Err: errors.New("db down")},
		observe.LoadFinished{CorrelationID: "id1", Page: "/p", Kind: observe.LoadList, Started: now, Err: context.Canceled},
		observe.ActionFinished{CorrelationID: "id1", Page: "/p", Result: observe.ActionDenied},
		observe.ExportFinished{CorrelationID: "id1", Page: "/p", Format: observe.ExportCSV},
		observe.SearchFinished{CorrelationID: "id1", Started: now},
		observe.SearchFailed{CorrelationID: "id1", Page: "/p"},
		observe.NavEntriesFailed{CorrelationID: "id1", Page: "/p"},
	} {
		o.Observe(e)
	}
	lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
	if len(lines) != 11 {
		t.Fatalf("want 11 lines, got %d:\n%s", len(lines), buf.String())
	}
	for _, l := range lines {
		if !strings.Contains(l, "correlation_id=id1") {
			t.Errorf("no correlation id: %s", l)
		}
	}
	want := []string{"DEBUG", "INFO", "ERROR", "DEBUG", "ERROR", "DEBUG", "INFO", "INFO", "INFO", "WARN", "WARN"}
	for i, l := range lines {
		if !strings.Contains(l, "level="+want[i]) {
			t.Errorf("line %d: want %s: %s", i, want[i], l)
		}
	}
	if !strings.Contains(lines[4], "err=\"db down\"") {
		t.Errorf("no error: %s", lines[4])
	}
}

func TestLoggerOfNilIsTheDefaultLogger(t *testing.T) {
	t.Parallel()

	observe.Logger(nil).Observe(observe.NavEntriesFailed{}) // does not panic
}

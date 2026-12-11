package correlation_test

import (
	"bytes"
	"context"
	"log/slog"
	"regexp"
	"strings"
	"testing"

	"github.com/Olian04/webui/internal/correlation"
)

func TestNewIsAVersion4UUIDAndNeverRepeats(t *testing.T) {
	re := regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)
	seen := map[string]bool{}
	for range 1000 {
		id := correlation.New()
		if !re.MatchString(id) || seen[id] {
			t.Fatalf("bad or repeated id %q", id)
		}
		seen[id] = true
	}
}

func TestTheContextCarriesIt(t *testing.T) {
	if got := correlation.From(context.Background()); got != "" {
		t.Fatalf("got %q", got)
	}
	if got := correlation.From(correlation.With(context.Background(), "x")); got != "x" {
		t.Fatalf("got %q", got)
	}
}

func TestTheLoggerHandlerAddsTheIDOfTheContextAndNothingWithoutOne(t *testing.T) {
	var buf bytes.Buffer
	l := slog.New(correlation.Handler(slog.NewTextHandler(&buf, nil))).With("a", 1).WithGroup("g")
	l.ErrorContext(correlation.With(context.Background(), "abc"), "with")
	l.Error("without")
	out := buf.String()
	if strings.Count(out, "correlation_id=abc") != 1 || strings.Count(out, "correlation_id") != 1 || !strings.Contains(out, "a=1") {
		t.Fatalf("unexpected:\n%s", out)
	}
}

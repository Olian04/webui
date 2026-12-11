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

func TestTheIdentifiersAreInTheFormOfTheW3CTraceContextAndNeverRepeat(t *testing.T) {
	for name, c := range map[string]struct {
		make func() string
		re   *regexp.Regexp
	}{
		"request":   {correlation.New, regexp.MustCompile(`^[0-9a-f]{32}$`)},
		"operation": {correlation.NewOperation, regexp.MustCompile(`^[0-9a-f]{16}$`)},
	} {
		seen := map[string]bool{}
		for range 1000 {
			id := c.make()
			if !c.re.MatchString(id) || strings.Trim(id, "0") == "" || seen[id] {
				t.Fatalf("%s: bad, all zero or repeated id %q", name, id)
			}
			seen[id] = true
		}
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

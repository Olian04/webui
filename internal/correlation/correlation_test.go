package correlation_test

import (
	"context"
	"regexp"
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

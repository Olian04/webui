package webui

import (
	"testing"
	"time"

	"github.com/Olian04/webui/internal/ir"
	"github.com/Olian04/webui/test/util/assert"
)

// events is an Observer that keeps what it is told.
type events struct{ got []Event }

func (e *events) Observe(ev Event) { e.got = append(e.got, ev) }

// Every name that the runtime tells an Observer is one that a public type has, and says as String: a kind, a result or a format that was
// added to the runtime and not here would be left unobserved without a word.
func TestEveryNameTheRuntimeTellsAnObserverIsOneThatTheEventsHave(t *testing.T) {
	t.Parallel()

	for _, name := range ir.LoadKinds {
		assert.Equal(t, loadKinds[name].String(), name) // the type that stands for it says the same name
	}
	assert.Equal(t, len(loadKinds), len(ir.LoadKinds))
	for _, name := range ir.Results {
		assert.Equal(t, actionResults[name].String(), name)
	}
	assert.Equal(t, len(actionResults), len(ir.Results))
	assert.Equal(t, ExportCSV.String(), ir.FormatCSV)
	assert.Equal(t, ExportJSON.String(), ir.FormatJSON)
	assert.Equal(t, len(ir.Formats), 2)

	var got events
	o := observerOf(&got)
	for _, name := range ir.LoadKinds {
		o.Load("/p", name, time.Time{}, nil)
	}
	for _, name := range ir.Results {
		o.Action("/p", name)
	}
	for _, name := range ir.Formats {
		o.Export("/p", name)
	}
	assert.Equal(t, len(got.got), len(ir.LoadKinds)+len(ir.Results)+len(ir.Formats)) // none was dropped

	// What a name is not one of is not told, and is not made into a kind it is not.
	o.Load("/p", "nothing", time.Time{}, nil)
	assert.Equal(t, len(got.got), len(ir.LoadKinds)+len(ir.Results)+len(ir.Formats))
}

func TestAnAppWithNoObserverHasNoneTold(t *testing.T) {
	t.Parallel()

	assert.True(t, observerOf(nil) == nil)
}

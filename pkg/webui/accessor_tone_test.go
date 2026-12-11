package webui

import (
	"testing"

	"github.com/Olian04/webui/internal/ir"
	"github.com/Olian04/webui/test/util/assert"
)

// The public tones are converted to the IR's by their type, so they must have its values: one that was added to the one and not the other, or in another order, would be drawn as another tone.
func TestTheTonesHaveTheValuesOfTheIRs(t *testing.T) {
	t.Parallel()

	assert.Equal(t, ir.Tone(ToneNeutral), ir.ToneNeutral)
	assert.Equal(t, ir.Tone(ToneOK), ir.ToneOK)
	assert.Equal(t, ir.Tone(ToneWarning), ir.ToneWarning)
	assert.Equal(t, ir.Tone(ToneCritical), ir.ToneCritical)
	assert.Equal(t, ToneNeutral, Tone(0)) // the zero value is the default
	assert.Equal(t, CardsGrid, CardLayout(0))
}

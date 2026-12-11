package render

import (
	"testing"

	"github.com/Olian04/webui/internal/ir"
	c "github.com/Olian04/webui/internal/render/templates/components"
)

// The IR's tones are converted to the components' by their type, so each must have the value that the other has.
func TestTheTonesOfTheIRAreThoseOfTheComponents(t *testing.T) {
	t.Parallel()

	for tone, comp := range map[ir.Tone]c.Tone{ir.ToneNeutral: c.ToneNeutral, ir.ToneOK: c.ToneOK, ir.ToneWarning: c.ToneWarning, ir.ToneCritical: c.ToneCritical} {
		if c.Tone(tone) != comp {
			t.Errorf("ir tone %d is not component tone %d", tone, comp)
		}
	}
}

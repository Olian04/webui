package webui

import (
	"errors"
	"testing"

	"github.com/Olian04/webui/test/util/assert"
)

type switchModel struct{ On bool }

// What a field says to a value that it was not offered has a name.
func TestAValueThatIsNotAChoiceIsNamed(t *testing.T) {
	t.Parallel()

	var m switchModel
	on := lowerBool(Bool[switchModel]{Label: "On", Load: func(m switchModel) bool { return m.On }, Store: func(m *switchModel, v bool) { m.On = v }}, "f")
	assert.True(t, errors.Is(on.Set(&m, "maybe"), errNotAChoice))
	assert.NoError(t, on.Set(&m, boolYes))

	type optional struct{ On *bool }
	opt := lowerOptionalBool(OptionalBool[optional]{Label: "On", Load: func(m optional) *bool { return m.On }, Store: func(m *optional, v *bool) { m.On = v }}, "f")
	var o optional
	assert.True(t, errors.Is(opt.Set(&o, "maybe"), errNotAChoice))
}

func TestAMomentThatIsNotOneIsNamed(t *testing.T) {
	t.Parallel()

	_, _, err := pickedMoment("not a moment")
	assert.True(t, errors.Is(err, errNotDateTime))
}

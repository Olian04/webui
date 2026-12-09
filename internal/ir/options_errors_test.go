package ir

import (
	"context"
	"errors"
	"testing"

	"github.com/Olian04/webui/test/util/assert"
)

// Options that a field reads when a request is answered are refused for a reason that has a name, with the label of the field in the words.
func TestOptionsThatAreRefusedAreNamed(t *testing.T) {
	t.Parallel()

	for name, tc := range map[string]struct {
		choices []Choice
		want    error
	}{
		"a choice with no value":           {[]Choice{{Value: "a"}, {Value: ""}}, errOptionNoValue},
		"a value with a control character": {[]Choice{{Value: "a" + ListSep + "b"}}, errOptionControl},
		"a value that is listed twice":     {[]Choice{{Value: "a"}, {Value: "a"}}, errOptionDuplicate},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			f := Field{Label: "Colour", ChoicesFor: func(context.Context) ([]Choice, error) { return tc.choices, nil }}
			_, err := f.resolved(context.Background())
			assert.True(t, errors.Is(err, tc.want))
		})
	}
}

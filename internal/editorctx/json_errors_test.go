package editorctx

import (
	"errors"
	"testing"

	"github.com/Olian04/webui/test/util/assert"
)

// A JSON text with more after its value is refused for a reason that has a name.
func TestMoreAfterTheFirstJSONValueIsNamed(t *testing.T) {
	t.Parallel()

	var v map[string]any
	assert.NoError(t, decodeJSON([]byte(`{"a": 1}`), &v))
	assert.True(t, errors.Is(decodeJSON([]byte(`{"a": 1} {"b": 2}`), &v), errTrailingJSON))
}

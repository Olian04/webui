package render

import (
	"errors"
	"testing"

	"github.com/Olian04/webui/test/util/assert"
)

// A script that would end the inline script that carries it is refused for a reason that has a name.
func TestAPrefsScriptThatEndsItsOwnTagIsNamed(t *testing.T) {
	t.Parallel()

	read := func(body string) func(string) ([]byte, error) {
		return func(string) ([]byte, error) { return []byte(body), nil }
	}
	var r Renderer
	assert.NoError(t, r.readPrefs(read("window.x = 1")))
	assert.True(t, errors.Is(r.readPrefs(read("a</SCRIPT>b")), errPrefsScriptTag))
}

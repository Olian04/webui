package runtime

import (
	"errors"
	"testing"

	"github.com/Olian04/webui/internal/ir"
	"github.com/Olian04/webui/test/util/assert"
)

// An address for a page that is not in the program is refused with a name, so that a caller does not read the words to tell it from an address that could not be built.
func TestAnAddressForAPageThatIsNotMountedIsNamed(t *testing.T) {
	t.Parallel()

	p, err := NewProgram(&ir.App{}, "")
	assert.NoError(t, err)
	_, err = p.open("/never-mounted", nil, "")
	assert.True(t, errors.Is(err, errNotMounted))
}

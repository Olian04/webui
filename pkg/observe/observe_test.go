package observe

import (
	"testing"

	"github.com/Olian04/webui/test/util/assert"
)

// Each kind, result and format says the name that a metric labels it by, and one that is not in the set says so and does not panic.
func TestTheSetsSayTheirNames(t *testing.T) {
	t.Parallel()

	assert.Equal(t, LoadForm.String(), "form")
	assert.Equal(t, LoadExport.String(), "export")
	assert.Equal(t, len(loadKindNames), int(LoadExport)+1) // every constant has a name
	assert.Equal(t, ActionSuccess.String(), "success")
	assert.Equal(t, ActionError.String(), "error")
	assert.Equal(t, len(actionResultNames), int(ActionError)+1)
	assert.Equal(t, ExportCSV.String(), "csv")
	assert.Equal(t, ExportJSON.String(), "json")
	assert.Equal(t, LoadKind(200).String(), "LoadKind(200)")
	assert.Equal(t, ActionResult(200).String(), "ActionResult(200)")
	assert.Equal(t, ExportFormat(200).String(), "ExportFormat(200)")
}

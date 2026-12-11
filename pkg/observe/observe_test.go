package observe

import (
	"testing"

	"github.com/Olian04/webui/test/util/assert"
	"go/ast"
	"go/parser"
	"go/token"
	"regexp"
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

// Every event is named <Subject><Outcome>, from the words that the package says: an event that is added with any other name is refused here.
func TestEveryEventIsNamedSubjectOutcome(t *testing.T) {
	t.Parallel()

	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "observe.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	var events []string
	for _, d := range f.Decls {
		if fn, ok := d.(*ast.FuncDecl); ok && fn.Name.Name == "event" && fn.Recv != nil {
			events = append(events, fn.Recv.List[0].Type.(*ast.Ident).Name)
		}
	}
	if len(events) != 8 {
		t.Fatalf("expected the 8 events, found %d: %v", len(events), events)
	}
	re := regexp.MustCompile(`^(Request|Load|Action|Export|Search|NavEntries)(Started|Finished|Failed)$`)
	seen := map[string]bool{}
	for _, name := range events {
		if !re.MatchString(name) {
			t.Errorf("event %s is not <Subject><Outcome>: Subject is Request, Load, Action, Export, Search or NavEntries, and Outcome is Started, Finished or Failed", name)
		}
		seen[name] = true
	}
	for _, name := range []string{"RequestStarted", "RequestFinished", "LoadFinished", "ActionFinished", "ExportFinished", "SearchFinished", "SearchFailed", "NavEntriesFailed"} {
		if !seen[name] {
			t.Errorf("event %s is missing", name)
		}
	}
}

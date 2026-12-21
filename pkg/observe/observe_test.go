package observe

import (
	"testing"

	"github.com/Olian04/webui/test/util/assert"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"regexp"
)

// Each kind, result and format says the name that a metric labels it by, and one that is not in the set says so and does not panic.
func TestTheSetsSayTheirNames(t *testing.T) {
	t.Parallel()

	assert.Equal(t, LoadForm.String(), "form")
	assert.Equal(t, LoadExport.String(), "export")
	assert.Equal(t, LoadFeed.String(), "feed")
	assert.Equal(t, len(loadKindNames), int(LoadFeed)+1) // every constant has a name
	assert.Equal(t, ActionSuccess.String(), "success")
	assert.Equal(t, ActionDenied.String(), "denied")
	assert.Equal(t, len(actionResultNames), int(ActionDenied)+1)
	assert.Equal(t, ExportCSV.String(), "csv")
	assert.Equal(t, ExportJSON.String(), "json")
	assert.Equal(t, LoadKind(200).String(), "LoadKind(200)")
	assert.Equal(t, ActionResult(200).String(), "ActionResult(200)")
	assert.Equal(t, ExportFormat(200).String(), "ExportFormat(200)")
}

// Every event is named <Subject><Outcome>, from the words that the package says, and has the fields that its Outcome has: an event that is added with any other is refused here.
func TestEveryEventIsNamedSubjectOutcomeAndHasItsOutcomesFields(t *testing.T) {
	t.Parallel()

	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "observe.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	fields := map[string]map[string]string{} // type name -> field name -> type
	for _, d := range f.Decls {
		g, ok := d.(*ast.GenDecl)
		if !ok {
			continue
		}
		for _, sp := range g.Specs {
			ts, ok := sp.(*ast.TypeSpec)
			if !ok {
				continue
			}
			st, ok := ts.Type.(*ast.StructType)
			if !ok {
				continue
			}
			m := map[string]string{}
			for _, fl := range st.Fields.List {
				for _, n := range fl.Names {
					m[n.Name] = types.ExprString(fl.Type)
				}
			}
			fields[ts.Name.Name] = m
		}
	}
	var events []string
	for _, d := range f.Decls {
		if fn, ok := d.(*ast.FuncDecl); ok && fn.Name.Name == "event" && fn.Recv != nil {
			events = append(events, fn.Recv.List[0].Type.(*ast.Ident).Name)
		}
	}
	if len(events) != 19 {
		t.Fatalf("expected the 19 events, found %d: %v", len(events), events)
	}
	re := regexp.MustCompile(`^(Request|Load|Action|Export|Search|SearchPage|NavEntries)(Started|Finished|Failed)$`)
	have := map[string]bool{}
	for _, name := range events {
		have[name] = true
	}
	for _, name := range events {
		m := re.FindStringSubmatch(name)
		if m == nil {
			t.Errorf("event %s is not <Subject><Outcome>: Subject is Request, Load, Action, Export, Search, SearchPage or NavEntries, and Outcome is Started, Finished or Failed", name)
			continue
		}
		subject, outcome := m[1], m[2]
		want := map[string]string{"CorrelationID": "string", "OperationID": "string"}
		switch outcome {
		case "Finished":
			want["Started"] = "time.Time"
		case "Failed":
			want["Started"], want["Err"] = "time.Time", "error"
		}
		for field, typ := range want {
			if fields[name][field] != typ {
				t.Errorf("event %s has no %s %s", name, typ, field)
			}
		}
		if outcome != "Started" && !have[subject+"Started"] {
			t.Errorf("event %s has no %sStarted to end", name, subject)
		}
		if outcome == "Started" && !have[subject+"Finished"] {
			t.Errorf("event %s is never finished: no %sFinished", name, subject)
		}
	}
}

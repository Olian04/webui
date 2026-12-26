package webui

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Olian04/webui/internal/render/assets"
	"github.com/Olian04/webui/test/util/assert"
)

// An Editor and a Diff are drawn with the code editor, which a program imports to have, so that one without either does not link it: this test binary has not imported
// it, and the app is refused when it is compiled, with the import as the fix.
func TestAnEditorOrADiffWithoutTheCodeEditorIsACompileError(t *testing.T) {
	t.Parallel()

	assert.False(t, assets.EditorInstalled())
	type doc struct{ Text string }
	text := String[doc]{Label: "Text", Load: func(d doc) string { return d.Text }}
	load := func(context.Context) (doc, Loaded) { return doc{}, Ready() }
	for name, body := range map[string]View{
		"an Editor": Editor[doc]{Title: "Doc", Load: load, Content: Code[doc]{Label: text.Label, Load: text.Load}},
		"a Diff":    Diff[doc]{Title: "Doc", Load: load, Original: text, Modified: String[doc]{Label: "New", Load: text.Load}},
	} {
		_, err := App{Pages: Pages{Page[None]{Path: "/e", View: body}}}.Compile("/admin")
		assert.Error(t, err)
		assert.True(t, errors.Is(err, ErrUnavailable))
		assert.True(t, errors.Is(err, ErrEditorNotInstalled))
		assert.Contains(t, err.Error(), name+" is drawn with the code editor, which this program does not carry")
		assert.True(t, strings.Contains(err.Error(), `import _ "github.com/Olian04/webui/pkg/codeeditor"`))
	}
}

// A Document whose code block names a language is coloured by the server, whether or not the program carries the editor: the page links no editor that is not there, and the
// block has its colour in the markup, with its copy button. It is not refused, as an Editor is.
func TestAMarkdownWithACodeBlockIsColouredWhenTheProgramHasNoEditor(t *testing.T) {
	t.Parallel()

	type doc struct{ Text string }
	h, err := App{Pages: Pages{Page[None]{Path: "/m", View: Document[doc]{
		Title: "Notes",
		Load: func(context.Context) (doc, Loaded) {
			return doc{Text: "Run it:\n\n```go\nfmt.Println(1)\n```\n"}, Ready()
		},
		Content: Markdown[doc]{Label: "Text", Load: func(d doc) string { return d.Text }},
	}}}}.Compile("/admin")
	assert.NoError(t, err)

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/admin/m", nil))
	body := rec.Body.String()
	assert.Equal(t, rec.Code, http.StatusOK)
	assert.Contains(t, body, `<code class="language-go">`)
	assert.Contains(t, body, `<span class="nf">Println</span>`)
	assert.Contains(t, body, `data-copy-code=`)
	assert.False(t, strings.Contains(body, "/monaco/"))
	assert.False(t, strings.Contains(body, "webui-code"))
}

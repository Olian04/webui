package webui_test

import (
	"context"
	"errors"
	"net/http"
	"regexp"
	"strings"
	"testing"

	"github.com/Olian04/webui/pkg/lang"
	"github.com/Olian04/webui/pkg/webui"
	"github.com/Olian04/webui/test/util/assert"
	"github.com/Olian04/webui/test/util/page"
)

// snippetCode is a Code with a Store over the model of the editor tests: edited in a form, in the code editor.
func snippetCode(edit func(*webui.Code[snippet])) webui.Code[snippet] {
	c := webui.Code[snippet]{
		Label: "Snippet", Language: lang.JSON, Rows: 6,
		Load:     func(s snippet) string { return s.Text },
		Store:    func(s *snippet, v string) { s.Text = v },
		Required: true,
		Rules:    webui.StringRules{MaxLen: 40},
	}
	if edit != nil {
		edit(&c)
	}
	return c
}

func codeForm(saved *string, guard func(context.Context, snippet) error, fields ...webui.Accessor[snippet]) http.Handler {
	return editorApp(webui.Form[snippet]{
		Title: "Snippets", Load: loadSnippet, Fields: fields,
		Submit: webui.Action[snippet]{Guard: guard, Run: func(_ context.Context, s snippet) (webui.Outcome, error) {
			if saved != nil {
				*saved = s.Text
			}
			return webui.Success("Saved"), nil
		}},
	})
}

func TestACodeWithAStoreIsTheCodeEditorInsideItsFieldAndSavesLikeAField(t *testing.T) {
	t.Parallel()

	var saved string
	h := codeForm(&saved, nil, snippetCode(nil))

	body := serve(h, http.MethodGet, "/admin/e").Body.String()
	p := page.Parse(t, body)
	area := page.One(t, "the text area", p.ByAttr("name", "f0"))
	assert.Equal(t, area.Attr("maxlength"), "40")
	assert.True(t, area.Has("required"))
	assert.Equal(t, len(p.ByAttr("data-language", "json")), 1)
	assert.Contains(t, body, `class="code-body code-field" style="--code-rows:6;"`) // the height of the editor, and the class that script finds its panel by
	assert.Contains(t, body, `<script type="module" src="/admin/_webui/monaco/code-`)

	// A line break is one character, as in any text area, however the browser sent it.
	assert.Equal(t, post(h, "/admin/e", formValues("f0", "{\r\n}")).Code, http.StatusSeeOther)
	assert.Equal(t, saved, "{\n}")

	// What is refused is shown back as it was typed, under the field.
	rec := post(h, "/admin/e", formValues("f0", strings.Repeat("x", 41)))
	assert.Equal(t, rec.Code, http.StatusUnprocessableEntity)
	refused := page.Parse(t, rec.Body.String())
	typed, _ := refused.Field("f0")
	assert.Equal(t, typed.Value, strings.Repeat("x", 41))
	assert.Contains(t, refused.Root().Text(), "Must be at most 40 characters.")
	assert.Equal(t, saved, "{\n}")
	rec = post(h, "/admin/e", formValues("f0", ""))
	assert.Equal(t, rec.Code, http.StatusUnprocessableEntity) // Required
}

// An Editor and a Code that is edited draw one textarea, with one function, so that what script is handed cannot differ.
func TestACodeFieldAndAnEditorHandTheScriptTheSameTextarea(t *testing.T) {
	t.Parallel()

	start := regexp.MustCompile(`<textarea[^>]*>`)
	code := start.FindString(serve(codeForm(nil, nil, snippetCode(nil)), http.MethodGet, "/admin/e").Body.String())
	editor := start.FindString(serve(editorApp(webui.Editor[snippet]{
		Title: "Snippets", Load: loadSnippet, Language: lang.JSON,
		Content: webui.String[snippet]{Label: "Snippet", Load: func(s snippet) string { return s.Text }, Store: func(s *snippet, v string) { s.Text = v }, Required: true, Rules: webui.StringRules{MaxLen: 40}},
		Submit:  webui.Action[snippet]{Run: func(context.Context, snippet) (webui.Outcome, error) { return webui.Success("Saved"), nil }},
	}), http.MethodGet, "/admin/e").Body.String())
	assert.True(t, code != "")
	assert.Equal(t, code, editor)
}

func TestACodeInAFormThatTheGuardRefusesIsReadAsColouredCodeAndLoadsNoEditor(t *testing.T) {
	t.Parallel()

	h := codeForm(nil, func(context.Context, snippet) error { return errors.New("read only for you") }, snippetCode(nil))
	body := serve(h, http.MethodGet, "/admin/e").Body.String()
	p := page.Parse(t, body)
	_, editable := p.Field("f0")
	assert.False(t, editable)
	assert.Contains(t, body, `<div class="hl-state" style="--rows:2;--cols:`) // read as a cell's code is, with Rows (6) lines as what is too tall
	assert.Contains(t, body, `;--tall-at:6;">`)
	assert.Contains(t, body, `<pre class="hl" tabindex="0">`)
	assert.False(t, strings.Contains(body, "monaco")) // no editor is sent to someone who cannot edit
}

func TestTheRowsOfACodeAreTheLinesAboveWhichWhatIsReadIsASummaryAndTheLeastWhatIsEditedIsHigh(t *testing.T) {
	t.Parallel()

	read := func(rows int) string {
		return serve(codeForm(nil, nil, webui.Code[snippet]{Label: "Snippet", Language: lang.JSON, Rows: rows, Load: func(s snippet) string { return s.Text }}), http.MethodGet, "/admin/e").Body.String()
	}
	assert.Contains(t, read(0), `;--tall-at:8;">`) // the default, which is a placeholder
	assert.Contains(t, read(3), `;--tall-at:3;">`)
	assert.Contains(t, serve(codeForm(nil, nil, snippetCode(func(c *webui.Code[snippet]) { c.Rows = 0 })), http.MethodGet, "/admin/e").Body.String(), `code-field" style="--code-rows:8;"`)
}

func TestACodeThatIsEditedIsAPageThatTakesALargeBody(t *testing.T) {
	t.Parallel()

	var saved string
	h := codeForm(&saved, nil, snippetCode(func(c *webui.Code[snippet]) { c.Rules = webui.StringRules{} }))
	big := strings.Repeat("x", 2<<20)
	assert.Equal(t, post(h, "/admin/e", formValues("f0", big)).Code, http.StatusSeeOther)
	assert.Equal(t, len(saved), len(big))
}

func TestACodeThatCannotBeEditedIsACompileErrorThatSaysWhy(t *testing.T) {
	t.Parallel()

	form := func(c webui.Code[snippet]) webui.View {
		return webui.Form[snippet]{
			Title: "F", Load: loadSnippet, Fields: []webui.Accessor[snippet]{c},
			Submit: webui.Action[snippet]{Run: func(context.Context, snippet) (webui.Outcome, error) { return webui.Success("Saved"), nil }},
		}
	}
	read := func(c webui.Code[snippet]) webui.Code[snippet] {
		c.Store, c.Required, c.Rules = nil, false, webui.StringRules{}
		return c
	}
	ts := map[string]string{"typescript/env.d.ts": "declare const x: 1;"}
	cases := []struct {
		name  string
		body  webui.View
		names []string
	}{
		{"a language the editor does not highlight", form(snippetCode(func(c *webui.Code[snippet]) { c.Language = lang.PromQL })), []string{"Language", "code editor"}},
		{"rows below none", form(snippetCode(func(c *webui.Code[snippet]) { c.Rows = -1 })), []string{"Rows"}},
		{"a pattern", form(snippetCode(func(c *webui.Code[snippet]) {
			c.Rules = webui.StringRules{Pattern: &webui.PatternRule{Expr: `[a-z]+`, Message: "words"}}
		})), []string{"Pattern"}},
		{"a text rule", form(snippetCode(func(c *webui.Code[snippet]) { c.Rules = webui.StringRules{Contains: "x"} })), []string{"text rule"}},
		{"a context for a language that takes none", form(snippetCode(func(c *webui.Code[snippet]) { c.Language, c.Context = lang.Go, ctxFiles(ts) })), []string{"Context", `"go"`}},
		{"a context that is not read", form(snippetCode(func(c *webui.Code[snippet]) { c.Language, c.Context = lang.JSON, ctxFiles(ts) })), []string{"Context", `"json"`}},
		{"a context with no store", form(read(snippetCode(func(c *webui.Code[snippet]) { c.Language, c.Context = lang.TypeScript, ctxFiles(ts) }))), []string{"Context", "Store"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) { refuses(t, editorErrors(t, tc.body), tc.names...) })
	}

	// A Code that only reads keeps the server's rule for its language, and is refused for what only an edited one has.
	refuses(t, editorErrors(t, form(webui.Code[snippet]{Label: "S", Load: func(s snippet) string { return s.Text }, Language: lang.Redis})), "Language", "not coloured by the server")
	refuses(t, editorErrors(t, form(webui.Code[snippet]{Label: "S", Load: func(s snippet) string { return s.Text }, Required: true})), "Required", "Store")
	refuses(t, editorErrors(t, form(webui.Code[snippet]{Label: "S", Load: func(s snippet) string { return s.Text }, Rules: webui.StringRules{MaxLen: 3}})), "Rules", "Store")

	// A language that only the editor highlights is the editor's, so a Code that is edited takes it.
	if _, err := (webui.App{Pages: webui.Pages{webui.Page[webui.NoArgs]{Path: "/e", View: form(snippetCode(func(c *webui.Code[snippet]) { c.Language = lang.Redis }))}}}).Compile("/admin"); err != nil {
		t.Errorf("Compile error = %v, want none", err)
	}
}

// The server colours what only reads. A language that only the editor highlights has no lexer there, so a visitor who may not edit is shown it plain, and the page still stands.
func TestACodeInALanguageOnlyTheEditorHighlightsIsReadPlainByAVisitorWhoCannotEdit(t *testing.T) {
	t.Parallel()

	h := codeForm(nil, func(context.Context, snippet) error { return errors.New("read only for you") }, snippetCode(func(c *webui.Code[snippet]) { c.Language = lang.Redis }))
	rec := serve(h, http.MethodGet, "/admin/e")
	assert.Equal(t, rec.Code, http.StatusOK)
	assert.Contains(t, rec.Body.String(), `<pre class="hl" tabindex="0">`)
	assert.Contains(t, rec.Body.String(), `&#34;a&#34;`) // the text, escaped, and not coloured
}

// Code, edited or read, opens from a button, and the dialog it opens is where the code is: once, in its place. Read code opens in the dialog of a table cell's code, and an editor in a large modal.
func TestCodeThatIsEditedOrReadHasADialogThatHoldsItOnce(t *testing.T) {
	t.Parallel()

	two := func(c webui.Code[snippet]) []webui.Accessor[snippet] { return []webui.Accessor[snippet]{c} }
	read := webui.Code[snippet]{Label: "Snippet", Language: lang.JSON, Load: func(s snippet) string { return s.Text }}

	// A field that is read.
	body := serve(codeForm(nil, nil, two(read)...), http.MethodGet, "/admin/e").Body.String()
	assert.Contains(t, body, `<button class="hl-open" type="button" commandfor="p-f0-code" command="show-modal"`)                    // the summary button of a cell's code
	assert.Contains(t, body, `<dialog id="p-f0-code" class="preview-dialog code-dialog raise" closedby="any" aria-label="Snippet">`) // and its dialog
	assert.Equal(t, strings.Count(body, `<span class="nt">&#34;a&#34;</span>`), 1)                                                   // not a second copy for the dialog
	assert.False(t, strings.Contains(body, `code-expand`))                                                                           // the expand button is the editor's

	// A field that is edited: the editor is in the dialog, and so is the textarea that the form posts.
	body = serve(codeForm(nil, nil, snippetCode(nil)), http.MethodGet, "/admin/e").Body.String()
	dialog := body[strings.Index(body, `<dialog id="p-f0-full"`):strings.Index(body, `</dialog>`)]
	assert.Contains(t, dialog, `data-code-editor`)
	assert.Contains(t, dialog, `<textarea class="code-text" id="p-f0" name="f0"`)
	assert.Equal(t, strings.Count(body, `<dialog `), 1)
	i := strings.Index(body, `<button class="code-expand"`)
	assert.Contains(t, body[i:i+strings.Index(body[i:], "</button>")], "#webui-expand") // the expand of the large modal, for an editor

	// An Editor panel is drawn by the same function, so it has the same.
	body = serve(editorApp(webui.Editor[snippet]{
		Title: "Snippets", Load: loadSnippet, Language: lang.JSON, Content: snippetView,
	}), http.MethodGet, "/admin/e").Body.String()
	assert.Contains(t, body, `command="show-modal"`)
	assert.Contains(t, body, `<dialog id="p-f0-full" class="code-full"`)
}

func TestCodeInAnItemHasItsDialogAndAnIdThatIsUnique(t *testing.T) {
	t.Parallel()

	h := webui.App{Pages: webui.Pages{webui.Page[webui.NoArgs]{Path: "/j", View: webui.Cards[cmd]{
		Headline: cmdName, Meta: []webui.Accessor[cmd]{cmdCommand, cmdQuery},
		Loader: webui.RowsLoader[cmd]{Load: func(context.Context) ([]cmd, webui.Loaded) { return cmds[:2], webui.Ready() }},
	}}}}.MustCompile("/admin")
	body := serve(h, http.MethodGet, "/admin/j").Body.String()
	assert.Equal(t, strings.Count(body, `<dialog id="code-p-i`), 4) // two items, two facts each
	assert.Equal(t, strings.Count(body, `<dialog id="code-p-i0f0"`), 1)
	assert.Equal(t, strings.Count(body, `<dialog id="code-p-i1f1"`), 1)
	assert.Contains(t, body, `;--tall-at:8;">`) // an item has the cell's rule, with Rows lines as what is too tall
	assert.False(t, strings.Contains(body, `code-expand`))
}

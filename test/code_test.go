package webui_test

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/Olian04/webui/pkg/lang"
	"github.com/Olian04/webui/pkg/webui"
	"github.com/Olian04/webui/test/util/assert"
)

type cmd struct {
	Name    string
	Command string
	Query   string
}

var (
	cmdName    = webui.String[cmd]{Label: "Name", Load: func(j cmd) string { return j.Name }}
	cmdCommand = webui.Code[cmd]{Label: "Command", Language: lang.Shell, Load: func(j cmd) string { return j.Command }}
	cmdQuery   = webui.Code[cmd]{Label: "Query", Language: lang.SQL, Load: func(j cmd) string { return j.Query }}
)

var cmds = []cmd{
	{Name: "restart", Command: `systemctl restart collector --now # "<b>now</b>"`, Query: "SELECT 1"},
	{Name: "archive", Command: "tar -czf a.tgz /var/lib/collector", Query: "SELECT a FROM t WHERE b = 'x'"},
	{Name: "bare", Command: "", Query: "DELETE FROM t"},
}

func cmdsApp(cols ...webui.Accessor[cmd]) http.Handler {
	return webui.App{Pages: webui.Pages{webui.Page[webui.NoArgs]{Path: "/j", View: webui.Table[cmd]{
		Title: "Jobs", Columns: cols, Export: true,
		Loader: webui.RowsLoader[cmd]{Load: func(context.Context) ([]cmd, webui.Loaded) { return cmds, webui.Ready() }},
	}}}}.MustCompile("/admin")
}

func TestACodeColumnIsColouredOnTheServerAndItsMarkupIsText(t *testing.T) {
	t.Parallel()

	body := serve(cmdsApp(cmdName, cmdCommand, cmdQuery), http.MethodGet, "/admin/j").Body.String()
	assert.Contains(t, body, `<dialog id="code-p-r0c2" class="preview-dialog code-dialog raise"`) // the code is the content of a dialog, once
	assert.Contains(t, body, `<span class="k">SELECT</span>`)                                     // coloured, in the first paint
	assert.Contains(t, body, `&lt;b&gt;now&lt;/b&gt;`)                                            // what the model holds is text
	assert.False(t, strings.Contains(body, `<b>now</b>`))                                         // and never markup
	assert.Equal(t, strings.Count(body, `<dialog `), 5)                                           // the empty command has none
}

func TestACodeColumnSortsFiltersAndExportsAsTheText(t *testing.T) {
	t.Parallel()

	h := cmdsApp(cmdName, cmdCommand, cmdQuery)
	all := records(t, serve(h, http.MethodGet, "/admin/j?jobs.export=csv&jobs.sort=query").Body.String())
	assert.Equal(t, all[0][2], "Query")
	assert.Equal(t, all[1][2], "DELETE FROM t") // by the text: D before S
	assert.Equal(t, all[2][1], "systemctl restart collector --now # \"<b>now</b>\"")
	for _, row := range all {
		for _, cell := range row {
			assert.False(t, strings.Contains(cell, "<span")) // never the markup
		}
	}
	got := records(t, serve(h, http.MethodGet, "/admin/j?jobs.export=csv&jobs.filter.query=where").Body.String())
	assert.Equal(t, len(got), 2) // the header, and the one query that has the word
	assert.Equal(t, got[1][0], "archive")
}

func TestACodeIsCheckedWhenTheAppCompiles(t *testing.T) {
	t.Parallel()

	view := func(c webui.Accessor[cmd]) webui.View {
		return webui.Table[cmd]{Columns: []webui.Accessor[cmd]{c}, Loader: webui.RowsLoader[cmd]{Load: func(context.Context) ([]cmd, webui.Loaded) { return nil, webui.Ready() }}}
	}
	table := func(c webui.Accessor[cmd]) string { return editorErrors(t, view(c)) }
	accepted := func(c webui.Accessor[cmd]) {
		t.Helper()
		if _, err := (webui.App{Pages: webui.Pages{webui.Page[webui.NoArgs]{Path: "/e", View: view(c)}}}).Compile("/admin"); err != nil {
			t.Errorf("Compile error = %v, want none", err)
		}
	}
	load := func(j cmd) string { return j.Command }
	refuses(t, table(webui.Code[cmd]{Load: load}), "Table.Columns[0]", "Label")
	refuses(t, table(webui.Code[cmd]{Label: "Command"}), "Table.Columns[0]", "Load")
	refuses(t, table(webui.Code[cmd]{Label: "Command", Load: load, Language: lang.Language(9999)}), "9999", "not a language of package lang")
	// Redis is a language the code editor highlights and the server has no lexer for, and nothing close enough to use.
	refuses(t, table(webui.Code[cmd]{Label: "Command", Load: load, Language: lang.Redis}), "Language", "\"redis\"", "not coloured by the server")
	accepted(webui.Code[cmd]{Label: "Command", Load: load, Language: lang.Less})   // coloured as CSS, a relative
	accepted(webui.Code[cmd]{Label: "Command", Load: load, Language: lang.PromQL}) // a language the editor lacks and the server has
	accepted(webui.Code[cmd]{Label: "Command", Load: load})                        // plain text

	refuses(t, editorErrors(t, webui.Cards[cmd]{
		Headline: webui.Code[cmd]{Label: "Command", Load: load, Language: lang.Shell},
		Loader:   webui.RowsLoader[cmd]{Load: func(context.Context) ([]cmd, webui.Loaded) { return nil, webui.Ready() }},
	}), "Headline", "Code")
}

func TestACodeInAReadOnlyFormIsColouredAndShowsEveryLine(t *testing.T) {
	t.Parallel()

	h := editorApp(webui.Form[cmd]{
		Load: func(context.Context) (cmd, webui.Loaded) {
			return cmd{Command: "echo a\necho b\necho c\necho d"}, webui.Ready()
		},
		Fields: []webui.Accessor[cmd]{cmdCommand},
	})
	body := serve(h, http.MethodGet, "/admin/e").Body.String()
	assert.Contains(t, body, `<pre class="hl" tabindex="0">`)
	assert.Contains(t, body, `;--tall-at:8;">`)         // a field that is read has the rule of a cell's code, with Rows lines as what is too tall (four lines fit)
	assert.Equal(t, strings.Count(body, `<dialog `), 1) // the code is in a dialog that is drawn in its place and opens over the page: once
	assert.Equal(t, strings.Count(body, `<span class="nb">echo</span> a`), 1)
	assert.Contains(t, body, "</span> d") // a form is not a cell: nothing is cut
	assert.Contains(t, body, `<span class="nb">echo</span>`)
	assert.Contains(t, body, "<span class=\"nb\">echo</span> a\n<span class=\"nb\">echo</span> b") // the lines are as they were written
}

func TestACodeCellHasItsSizeForTheStylesheetAndItsCodeInADialogThatAButtonOpens(t *testing.T) {
	t.Parallel()

	body := serve(cmdsApp(cmdName, cmdCommand), http.MethodGet, "/admin/j").Body.String()
	// The stylesheet says from these whether the code fits the column: lines, and characters in the longest.
	assert.Contains(t, body, `style="--rows:1;--cols:`)
	assert.Contains(t, body, `;--tall-at:3;">`) // three lines is too tall for a cell
	assert.Contains(t, body, `<button class="hl-open" type="button" commandfor="code-p-r0c1" command="show-modal" aria-haspopup="dialog">`)
	assert.Contains(t, body, `1 line · 48 bytes`)                     // what the button says when the code does not fit
	assert.Contains(t, body, `<dialog id="code-p-r0c1"`)              // and the dialog that it opens, whose code is the only copy
	assert.Equal(t, strings.Count(body, `<pre class="hl"`), 2)        // and the empty command has none
	assert.False(t, strings.Contains(body, "data-inspect-code"))      // no script is needed
	assert.Equal(t, strings.Count(body, `commandfor="code-p-r`), 2*2) // a button and a Close for each dialog
	assert.Equal(t, strings.Count(body, `command="show-modal"`), 2)
}

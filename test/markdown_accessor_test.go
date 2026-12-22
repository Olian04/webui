package webui_test

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/Olian04/webui/pkg/webui"
	"github.com/Olian04/webui/test/util/assert"
)

type memo struct {
	Name string
	Text string
}

var (
	memoName = webui.String[memo]{Label: "Name", Load: func(n memo) string { return n.Name }}
	memoText = webui.Markdown[memo]{Label: "Text", Load: func(n memo) string { return n.Text }}
)

var memos = []memo{
	{Name: "deploy", Text: "## Steps\n\n- **stop** the collector\n- see [the config](/config)\n\n<script>alert(1)</script>"},
	{Name: "bare", Text: ""},
	{Name: "alpha", Text: "Zed *last*"},
}

func memosTable(cols ...webui.Accessor[memo]) http.Handler {
	return webui.App{Pages: webui.Pages{webui.Page[webui.NoArgs]{Path: "/n", View: webui.Table[memo]{
		Title: "Memos", Columns: cols, Export: true,
		Loader: webui.RowsLoader[memo]{Load: func(context.Context) ([]memo, webui.Loaded) { return memos, webui.Ready() }},
	}}}}.MustCompile("/admin")
}

func memoForm(text webui.Accessor[memo]) http.Handler {
	return editorApp(webui.Form[memo]{
		Load:   func(context.Context) (memo, webui.Loaded) { return memos[0], webui.Ready() },
		Fields: []webui.Accessor[memo]{memoName, text},
	})
}

func TestAMarkdownInAReadOnlyFormIsSetAsMarkupAndNothingInItRuns(t *testing.T) {
	t.Parallel()

	body := serve(memoForm(memoText), http.MethodGet, "/admin/e").Body.String()
	assert.Contains(t, body, `<div class="md">`)
	assert.Contains(t, body, `<h2`)
	assert.Contains(t, body, `<strong>stop</strong>`)
	assert.Contains(t, body, `href="/admin/config"`)            // a link to a path in the app is given the mount prefix
	assert.False(t, strings.Contains(body, `<script>alert(1)`)) // raw HTML is never rendered
	assert.False(t, strings.Contains(body, `<textarea`))        // it only reads
}

func TestAnEmptyMarkdownInAFormSaysSo(t *testing.T) {
	t.Parallel()

	h := editorApp(webui.Form[memo]{
		Load:   func(context.Context) (memo, webui.Loaded) { return memos[1], webui.Ready() },
		Fields: []webui.Accessor[memo]{memoText},
	})
	body := serve(h, http.MethodGet, "/admin/e").Body.String()
	assert.Contains(t, body, `<span class="sr-only">empty</span>`)
	assert.False(t, strings.Contains(body, `<div class="md">`))
}

func TestAMarkdownColumnIsItsTextAndSortsFiltersAndExportsAsTheText(t *testing.T) {
	t.Parallel()

	h := memosTable(memoName, memoText)
	body := serve(h, http.MethodGet, "/admin/n").Body.String()
	assert.False(t, strings.Contains(body, `<strong>stop</strong>`)) // a cell is not set as markup
	assert.Contains(t, body, `**stop** the collector`)               // it is the text
	assert.False(t, strings.Contains(body, `<script>alert(1)`))      // as text, so escaped

	all := records(t, serve(h, http.MethodGet, "/admin/n?memos.export=csv&memos.sort=text").Body.String())
	assert.Equal(t, all[0][1], "Text")
	assert.Equal(t, all[1][1], "")                           // by the text: empty first
	assert.True(t, strings.HasPrefix(all[2][1], "## Steps")) // then by the characters: # before Z
	assert.Equal(t, all[3][1], "Zed *last*")
	got := records(t, serve(h, http.MethodGet, "/admin/n?memos.export=csv&memos.filter.text=zed").Body.String())
	assert.Equal(t, len(got), 2) // the header, and the one text that has the word
	assert.Equal(t, got[1][0], "alpha")
}

func TestAMarkdownIsCheckedWhenTheAppCompiles(t *testing.T) {
	t.Parallel()

	loadMemos := webui.RowsLoader[memo]{Load: func(context.Context) ([]memo, webui.Loaded) { return nil, webui.Ready() }}
	good := webui.Markdown[memo]{Label: "Text", Load: memoText.Load}

	refuses(t, editorErrors(t, webui.Form[memo]{
		Load:   func(context.Context) (memo, webui.Loaded) { return memo{}, webui.Ready() },
		Fields: []webui.Accessor[memo]{webui.Markdown[memo]{Label: "Text"}},
	}), "Form.Fields[0]", "Load")
	refuses(t, editorErrors(t, webui.Form[memo]{
		Load:   func(context.Context) (memo, webui.Loaded) { return memo{}, webui.Ready() },
		Fields: []webui.Accessor[memo]{webui.Markdown[memo]{Label: "Text", Load: memoText.Load, TrustedOrigins: []string{"cdn.example.com/x"}}},
	}), "Form.Fields[0].TrustedOrigins[0]", "cdn.example.com/x")

	refuses(t, editorErrors(t, webui.Cards[memo]{Loader: loadMemos, Key: func(n memo) string { return n.Name }, Headline: good}), "Cards.Headline", "Markdown")
	refuses(t, editorErrors(t, webui.Cards[memo]{Loader: loadMemos, Key: func(n memo) string { return n.Name }, Headline: memoName, Meta: []webui.Accessor[memo]{good}}), "Cards.Meta[0]", "Markdown")
	refuses(t, editorErrors(t, webui.Toolbar{Left: []webui.ToolbarItem{webui.Form[memo]{
		Load:   func(context.Context) (memo, webui.Loaded) { return memo{}, webui.Ready() },
		Fields: []webui.Accessor[memo]{good},
	}}}), "Markdown")
	if _, err := (webui.App{Pages: webui.Pages{webui.Page[webui.NoArgs]{Path: "/e", View: webui.Table[memo]{Loader: loadMemos, Columns: []webui.Accessor[memo]{memoName, good}}}}}).Compile("/admin"); err != nil {
		t.Errorf("a Markdown column: Compile error = %v, want none", err)
	}
}

func TestThePolicyHasTheOriginsOfAMarkdownInAForm(t *testing.T) {
	t.Parallel()

	text := webui.Markdown[memo]{Label: "Text", Load: memoText.Load, TrustedOrigins: []string{"https://cdn.example.com"}}
	want := strings.Replace(basePolicy, "img-src 'self' data:", "img-src 'self' data: https://cdn.example.com", 1)
	assert.Equal(t, policyOf(memoForm(text), "/admin/e"), want)
	assert.Equal(t, policyOf(memoForm(memoText), "/admin/e"), basePolicy) // a page whose fields name no origin has the library's policy
}

func TestAPictureInAMarkdownIsDrawnOnlyFromATrustedOrigin(t *testing.T) {
	t.Parallel()

	n := memo{Name: "x", Text: "![a](https://cdn.example.com/a.png) ![b](https://other.example/b.png)"}
	h := editorApp(webui.Form[memo]{
		Load:   func(context.Context) (memo, webui.Loaded) { return n, webui.Ready() },
		Fields: []webui.Accessor[memo]{webui.Markdown[memo]{Label: "Text", Load: func(n memo) string { return n.Text }, TrustedOrigins: []string{"https://cdn.example.com"}}},
	})
	body := serve(h, http.MethodGet, "/admin/e").Body.String()
	assert.Contains(t, body, `<img src="https://cdn.example.com/a.png"`)
	assert.False(t, strings.Contains(body, `<img src="https://other.example`)) // any other origin is a link
}

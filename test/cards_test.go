package webui_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/Olian04/webui/pkg/webui"
	"github.com/Olian04/webui/test/util/assert"
	"github.com/Olian04/webui/test/util/page"
)

// story is one thing of a list: a headline, where it came from, how it did, and a picture.
type story struct {
	ID     string
	Title  string
	Age    string
	Source string
	Points int
	Kind   string
	Image  string
	Link   string
}

type storyArgs struct{ ID string }

var (
	pTitle  = webui.String[story]{Label: "Title", Load: func(p story) string { return p.Title }}
	pLink   = func(p story) string { return p.Link }
	pAge    = webui.String[story]{Label: "Age", Load: func(p story) string { return p.Age }}
	pSource = webui.String[story]{Label: "Source", Load: func(p story) string { return p.Source }}
	pPoints = webui.Int[story]{Label: "Points", Load: func(p story) int { return p.Points }, Format: func(n int) string { return fmt.Sprintf("%d points", n) }}
	pKind   = webui.Select[story, string]{Label: "Kind", Load: func(p story) []string { return []string{p.Kind} }, Options: []webui.Option[string]{
		{Value: "live", Label: "Live", Tone: webui.ToneCritical}, {Value: "news", Label: "News"},
	}}
)

var stories = []story{
	{ID: "a", Title: "Show HN: Wealthfolio", Age: "6h", Source: "wealthfolio.app", Points: 389, Kind: "news", Link: "https://wealthfolio.app/"},
	{ID: "b", Title: "Nginx has moved to GitHub", Age: "3h", Source: "mailman.nginx.org", Points: 100, Kind: "news", Link: "https://mailman.nginx.org/"},
	{ID: "c", Title: "Infinity, realistic AI characters", Age: "2h", Source: "", Points: 71, Kind: "live", Link: "https://example.com/c"},
	{ID: "d", Title: "A thermonuclear secondary", Age: "11h", Source: "blog.example", Points: 482, Kind: "news", Link: "https://example.com/d"},
	{ID: "e", Title: "2M users but no money", Age: "12h", Source: "exercism.org", Points: 217, Kind: "news", Link: "https://example.com/e"},
}

// listLoader serves the stories a page at a time, and notes the windows that it was asked for.
type listLoader struct {
	mu   sync.Mutex
	asks []webui.PagedQuery
}

// loader is the source as a loader that pages size items at a time (the view's default for zero): it notes the window that the panel asked for, and says how many there are.
func (f *listLoader) loader(size int) webui.Loader[story] {
	return webui.PagedLoader[story]{PageSize: size, Load: func(_ context.Context, q webui.PagedQuery) (webui.PagedWindow[story], webui.Loaded) {
		f.mu.Lock()
		f.asks = append(f.asks, q)
		f.mu.Unlock()
		from := min(q.Offset, len(stories))
		return webui.PagedWindow[story]{Items: stories[from:min(from+q.Limit, len(stories))], Total: len(stories)}, webui.Ready()
	}}
}

func (f *listLoader) asked() []webui.PagedQuery {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]webui.PagedQuery(nil), f.asks...)
}

// listPages is the page a list is on, and the page its items open, which has an argument.
func listPages(body webui.View, guard func(context.Context, storyArgs) error) (http.Handler, webui.Page[storyArgs]) {
	detail := webui.Page[storyArgs]{Path: "/story/{id}", Guard: guard, View: webui.Stack{}}
	list := webui.Page[webui.NoArgs]{Path: "/e", View: body}
	return webui.App{Pages: webui.Pages{list, detail}}.MustCompile("/admin"), detail
}

func openStory(detail webui.Page[storyArgs]) webui.Link[story, storyArgs] {
	return webui.Link[story, storyArgs]{Page: detail, Args: func(_ context.Context, p story) storyArgs { return storyArgs{ID: p.ID} }}
}

func TestCardsAreItemsEachWithAHeadlineAndALineOfFacts(t *testing.T) {
	t.Parallel()

	src := &listLoader{}
	h := editorApp(webui.Cards[story]{
		Title: "Latest", Loader: src.loader(3),
		Headline: pTitle, Meta: []webui.Accessor[story]{pAge, pPoints, pSource},
	})
	rec := serve(h, http.MethodGet, "/admin/e")
	assert.Equal(t, rec.Code, http.StatusOK)
	p := page.Parse(t, rec.Body.String())

	assert.Equal(t, len(p.ByRole("heading", "Latest")), 1)
	// PageSize items, and not the one more that was asked for to know there is more, in the order given, each a headline and its facts in order.
	assert.DeepEqual(t, items(p), []string{
		"Show HN: Wealthfolio 6h 389 points wealthfolio.app",
		"Nginx has moved to GitHub 3h 100 points mailman.nginx.org",
		"Infinity, realistic AI characters 2h 71 points", // a fact with no value (this one has no source) is left out
	})
	assert.False(t, strings.Contains(rec.Body.String(), "thermonuclear"))

	// A dot between the facts, and not after the last.
	li := p.ByRole("listitem", "")
	assert.Equal(t, strings.Count(li[0].AllText(), "·"), 2) // between three facts
	assert.Equal(t, strings.Count(li[2].AllText(), "·"), 1)
	assert.Equal(t, len(p.ByRole("script", "")), 0)                  // and nothing that the data brought runs
	assert.Equal(t, strings.Count(rec.Body.String(), "<script>"), 1) // the one that sets the theme
}

func TestASourceIsAskedForThePageOnScreenAndThePagerIsRealLinks(t *testing.T) {
	t.Parallel()

	src := &listLoader{}
	h := editorApp(webui.Cards[story]{Title: "Latest", Loader: src.loader(2), Headline: pTitle})

	p := pageOf(t, h, "/admin/e")
	assert.DeepEqual(t, src.asked(), []webui.PagedQuery{{Offset: 0, Limit: 2}})
	assert.Equal(t, len(items(p)), 2)
	assert.Contains(t, p.Root().Text(), "1–2 of 5")
	next := page.One(t, "the Next link", p.ByRole("link", "Next"))
	assert.Equal(t, next.Attr("href"), "/admin/e?latest.offset=2") // the same page, at the next page, in the address, so a copied link shows the same
	assert.True(t, next.Has("data-in-place"))                      // with script it replaces the panel, and without it is a navigation
	assert.True(t, page.One(t, "the Previous button", p.ByRole("button", "Previous")).Has("disabled"))

	// Following it shows the next two, and asks for them.
	p = pageOf(t, h, "/admin/e?latest.offset=2")
	assert.DeepEqual(t, src.asked()[1:], []webui.PagedQuery{{Offset: 2, Limit: 2}})
	assert.Equal(t, len(items(p)), 2)
	assert.Contains(t, p.Root().Text(), "3–4 of 5")
	assert.Equal(t, page.One(t, "the Next link", p.ByRole("link", "Next")).Attr("href"), "/admin/e?latest.offset=4")
	assert.Equal(t, page.One(t, "the Previous link", p.ByRole("link", "Previous")).Attr("href"), "/admin/e") // the first page carries no offset

	// The fifth is the last there is: a short page, and no Next.
	p = pageOf(t, h, "/admin/e?latest.offset=4")
	assert.Equal(t, len(items(p)), 1)
	assert.Contains(t, p.Root().Text(), "5–5 of 5")
	assert.True(t, page.One(t, "the Next button", p.ByRole("button", "Next")).Has("disabled"))
}

// The address says where the page is, and a hand-edited one that is not a number is the first page; one past the end is an empty page that says so, with a way back.
func TestTheOffsetInTheAddressIsReadAsATableReadsIt(t *testing.T) {
	t.Parallel()

	src := &listLoader{}
	h := editorApp(webui.Cards[story]{Title: "Latest", Loader: src.loader(2), Headline: pTitle})
	for _, raw := range []string{"-5", "0", "x", ""} {
		serve(h, http.MethodGet, "/admin/e?latest.offset="+raw)
	}
	for _, q := range src.asked() {
		assert.Equal(t, q.Offset, 0)
	}

	rows := editorApp(webui.Cards[story]{Title: "Latest", Headline: pTitle, Loader: webui.RowsLoader[story]{PageSize: 2, Load: func(context.Context) ([]story, webui.Loaded) { return stories, webui.Ready() }}})
	p := pageOf(t, rows, "/admin/e?latest.offset=999")
	assert.Equal(t, len(items(p)), 0)
	assert.Contains(t, p.Root().Text(), "This page is past the end.")
	assert.Equal(t, page.One(t, "the way back", p.ByRoleContaining("link", "first page")).Attr("href"), "/admin/e")
}

func TestCardsAreNamedInTheAddressByTheirTitleAndTwoWithNoTitleAreTold(t *testing.T) {
	t.Parallel()

	src := &listLoader{}
	h := editorApp(webui.Stack{
		webui.Cards[story]{Loader: src.loader(1), Headline: pTitle},
		webui.Cards[story]{Loader: src.loader(1), Headline: pTitle},
		webui.Cards[story]{Loader: src.loader(1), Headline: pTitle},
	})
	body := serve(h, http.MethodGet, "/admin/e").Body.String()
	assert.Contains(t, body, `href="/admin/e?cards.offset=1"`)
	assert.Contains(t, body, `href="/admin/e?cards-2.offset=1"`)
	assert.Contains(t, body, `href="/admin/e?cards-3.offset=1"`)

	// The state of one is not another's.
	asked := len(src.asked())
	serve(h, http.MethodGet, "/admin/e?cards-2.offset=3")
	var got []int
	for _, q := range src.asked()[asked:] {
		got = append(got, q.Offset)
	}
	slices.Sort(got)                         // the panels of a page load at the same time, so the order they asked in is not fixed
	assert.DeepEqual(t, got, []int{0, 0, 3}) // the first and the third at their first page, and the second at the page the address names
}

func TestCardsRefreshAsAPanelOfTheirOwn(t *testing.T) {
	t.Parallel()

	src := &listLoader{}
	h := editorApp(webui.Stack{
		webui.Cards[story]{Title: "First", Loader: src.loader(1), Headline: pTitle},
		webui.Cards[story]{Title: "Second", Loader: src.loader(2), Headline: pTitle},
	})
	req := httptest.NewRequest(http.MethodGet, "/admin/e?second.offset=2", nil)
	req.Header.Set("X-Webui-View", "p.1")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	assert.Equal(t, rec.Code, http.StatusOK)
	body := rec.Body.String()
	assert.True(t, page.IsFragment(body))
	p := page.Parse(t, body)
	assert.Equal(t, len(items(p)), 2)
	assert.Contains(t, p.Root().Text(), "3–4 of 5")
	assert.Equal(t, len(p.ByRole("heading", "First")), 0)
	assert.Equal(t, page.One(t, "the panel", p.Views()).Attr("data-view"), "p.1")
}

func TestFailingCardsLoadFailsThePanelAndNotThePage(t *testing.T) {
	t.Parallel()

	h := editorApp(webui.Cards[story]{
		Title: "Latest", Headline: pTitle,
		Loader: webui.RowsLoader[story]{Load: func(context.Context) ([]story, webui.Loaded) {
			return nil, webui.Failed(errors.New("store secret-bucket is gone"))
		}},
	})
	rec := serve(h, http.MethodGet, "/admin/e")
	assert.Equal(t, rec.Code, http.StatusOK)
	p := page.Parse(t, rec.Body.String())
	assert.Contains(t, p.Root().Text(), "Could not load")
	assert.False(t, strings.Contains(rec.Body.String(), "secret-bucket"))
	assert.Equal(t, len(p.ByRole("list", "")), 0)
}

func TestCardsWithNoItemsSaySoAndHaveNowhereToGo(t *testing.T) {
	t.Parallel()

	h := editorApp(webui.Cards[story]{
		Title: "Latest", Headline: pTitle,
		Loader: webui.RowsLoader[story]{Load: func(context.Context) ([]story, webui.Loaded) { return nil, webui.Ready() }},
	})
	p := pageOf(t, h, "/admin/e")
	assert.Contains(t, p.Root().Text(), "Nothing here yet")
	assert.Equal(t, len(p.ByRole("list", "")), 0)
	assert.Equal(t, len(p.ByRole("link", "Next")), 0)
}

// A list of something that is still going asks to be asked again, as any panel does.
func TestCardsThatAreNotFinalAreAskedForAgain(t *testing.T) {
	t.Parallel()

	h := editorApp(webui.Cards[story]{
		Title: "Latest", Headline: pTitle,
		Loader: webui.RowsLoader[story]{Load: func(context.Context) ([]story, webui.Loaded) {
			return stories[:1], webui.Ready().RefreshAfter(5 * 1e9)
		}},
	})
	assert.Equal(t, page.One(t, "the panel that is not final", pageOf(t, h, "/admin/e").ByAttr("data-refresh-after", "")).Attr("data-refresh-after"), "5")
}

// ----------------------------------------------------------- headline and links

func TestAnHrefLeadsToAnotherSiteAndALinkLeadsInTheApp(t *testing.T) {
	t.Parallel()

	src := &listLoader{}
	_, detail := listPages(webui.Stack{}, nil)

	external, _ := listPages(webui.Cards[story]{Title: "Latest", Loader: src.loader(1), Headline: pTitle, Open: webui.Href[story]{URL: pLink}}, nil)
	out := itemLinks(pageOf(t, external, "/admin/e"))
	assert.Equal(t, len(out), 1)
	assert.Equal(t, out[0].Href, "https://wealthfolio.app/")
	assert.True(t, out[0].NewTab)
	assert.True(t, strings.HasPrefix(out[0].Name, "Show HN: Wealthfolio") && strings.HasSuffix(out[0].Name, "(opens in a new tab)")) // and a reader is told so

	inApp, _ := listPages(webui.Cards[story]{Title: "Latest", Loader: src.loader(1), Headline: pTitle, Open: openStory(detail)}, nil)
	assert.DeepEqual(t, itemLinks(pageOf(t, inApp, "/admin/e")), []page.Link{{Name: "Show HN: Wealthfolio", Href: "/admin/story/a"}})
}

// An item that leads to a page that refuses the visitor is its headline and nothing more: a link they cannot follow is not offered.
func TestAnItemWhosePageRefusesTheVisitorIsNotALink(t *testing.T) {
	t.Parallel()

	src := &listLoader{}
	_, detail := listPages(webui.Stack{}, nil)
	refuses := func(_ context.Context, a storyArgs) error {
		if a.ID == "b" {
			return errors.New("not for you")
		}
		return nil
	}
	h, _ := listPages(webui.Cards[story]{Title: "Latest", Loader: src.loader(2), Headline: pTitle, Open: openStory(detail)}, refuses)
	p := pageOf(t, h, "/admin/e")
	assert.DeepEqual(t, itemLinks(p), []page.Link{{Name: "Show HN: Wealthfolio", Href: "/admin/story/a"}})
	assert.Contains(t, p.Root().Text(), "Nginx has moved to GitHub") // still there, as text
}

func TestABadgeIsDrawnBesideTheHeadlineAsItIsInACell(t *testing.T) {
	t.Parallel()

	src := &listLoader{}
	h := editorApp(webui.Cards[story]{Title: "Latest", Loader: src.loader(3), Headline: pTitle, Badge: pKind})
	got := items(pageOf(t, h, "/admin/e"))
	assert.Equal(t, len(got), 3)
	live := 0 // the live one says Live in words, and not only in red
	for _, text := range got {
		if strings.Contains(text, "Live") {
			live++
		}
	}
	assert.Equal(t, live, 1)
}

// ------------------------------------------------------------------- pictures

func TestAPictureIsDrawnFromThisSiteOrATrustedOriginAndFromNowhereElse(t *testing.T) {
	t.Parallel()

	for name, tc := range map[string]struct {
		image string
		drawn string // what the picture's address is, or "" when it is not drawn
	}{
		"this site":              {"/uploads/a.png", "/uploads/a.png"},
		"a trusted origin":       {"https://cdn.example.com/a.png?w=40", "https://cdn.example.com/a.png?w=40"},
		"a trusted origin, case": {"https://CDN.example.com/a.png", "https://cdn.example.com/a.png"},
		"another origin":         {"https://evil.example/a.png", ""},
		"not https":              {"http://cdn.example.com/a.png", ""},
		"another site's path":    {"//evil.example/a.png", ""},
		"a script":               {"javascript:alert(1)", ""},
		"a data address":         {"data:image/svg+xml;base64,PHN2Zz4=", ""},
		"a backslash":            {`/\evil.example/a.png`, ""},
		"a user":                 {"https://u:p@cdn.example.com/a.png", ""},
		"a space":                {"/a b.png", ""},
		"nothing":                {"", ""},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			image := tc.image
			h := editorApp(webui.Cards[story]{
				Title: "Latest", Headline: pTitle,
				Loader: webui.RowsLoader[story]{Load: func(context.Context) ([]story, webui.Loaded) {
					return []story{{ID: "a", Title: "X"}}, webui.Ready()
				}},
				Image: webui.Image[story]{Load: func(story) string { return image }, TrustedOrigins: []string{"https://cdn.example.com"}},
			})
			body := serve(h, http.MethodGet, "/admin/e").Body.String()
			p := page.Parse(t, body)
			pictures := p.ByRole("presentation", "") // a picture that is decoration: the headline beside it says what the item is
			if tc.drawn == "" {
				assert.Equal(t, len(pictures), 0)
				assert.False(t, strings.Contains(body, "evil.example"))
				assert.DeepEqual(t, items(p), []string{"X"}) // the item is still there, with no picture, as one that has none
				return
			}
			assert.Equal(t, len(pictures), 1)
			assert.Equal(t, pictures[0].Attr("src"), tc.drawn)
			assert.Equal(t, pictures[0].Attr("loading"), "lazy") // a card that is not in view is not fetched
			assert.Equal(t, pictures[0].Attr("referrerpolicy"), "no-referrer")
		})
	}
}

func TestThePolicyOfAPageThatTrustsAnOriginForPicturesHasItAndNoOtherPageDoes(t *testing.T) {
	t.Parallel()

	src := &listLoader{}
	with := webui.Page[webui.NoArgs]{Path: "/with", View: webui.Stack{
		webui.Cards[story]{Title: "A", Loader: src.loader(0), Headline: pTitle, Image: webui.Image[story]{Load: func(story) string { return "" }, TrustedOrigins: []string{"https://a.example", "https://shared.example"}}},
		webui.Cards[story]{Title: "B", Loader: src.loader(0), Headline: pTitle, Image: webui.Image[story]{Load: func(story) string { return "" }, TrustedOrigins: []string{"https://shared.example", "https://B.example:443"}}},
	}}
	without := webui.Page[webui.NoArgs]{Path: "/without", View: webui.Cards[story]{Title: "C", Loader: src.loader(0), Headline: pTitle}}
	h := webui.App{Pages: webui.Pages{with, without}}.MustCompile("/admin")

	want := strings.Replace(basePolicy, "img-src 'self' data:", "img-src 'self' data: https://a.example https://shared.example https://b.example", 1)
	assert.Equal(t, policyOf(h, "/admin/with"), want)
	assert.Equal(t, policyOf(h, "/admin/without"), basePolicy)
}

// ---------------------------------------------------------------------- cards

func TestCardsAreAGridThatWrapsAndEachHasItsPictureOverItsHeadline(t *testing.T) {
	t.Parallel()

	src := &listLoader{}
	h := editorApp(webui.Cards[story]{
		Title: "Videos", Loader: src.loader(2), Headline: pTitle, Meta: []webui.Accessor[story]{pAge, pSource},
		Image: webui.Image[story]{Load: func(p story) string { return "/img/" + p.ID + ".png" }},
	})
	p := pageOf(t, h, "/admin/e")
	assert.Equal(t, len(items(p)), 2)
	card := p.ByRole("listitem", "")[0]
	picture := page.One(t, "the first card's picture", card.ByRole("presentation", ""))
	assert.Equal(t, picture.Attr("src"), "/img/a.png")
	assert.True(t, picture.Before(page.One(t, "its headline", card.ByText("Wealthfolio"))))                          // the picture first
	assert.Equal(t, page.One(t, "the Next link", p.ByRole("link", "Next")).Attr("href"), "/admin/e?videos.offset=2") // and the pager
}

// Cards and a Tabs make the widget with two views of what is new: only the selected tab is read.
func TestTabsOfCardsAreReadOnlyForTheSelectedTab(t *testing.T) {
	t.Parallel()

	first, second := &listLoader{}, &listLoader{}
	h := editorApp(webui.Tabs{
		{Label: "Hacker News", View: webui.Cards[story]{Title: "Hacker News", Loader: first.loader(0), Headline: pTitle}},
		{Label: "Lobsters", View: webui.Cards[story]{Title: "Lobsters", Loader: second.loader(0), Headline: pTitle}},
	})
	serve(h, http.MethodGet, "/admin/e")
	assert.Equal(t, len(first.asked()), 1)
	assert.Equal(t, len(second.asked()), 0)
	serve(h, http.MethodGet, "/admin/e?tabs.tab=lobsters")
	assert.Equal(t, len(second.asked()), 1)
}

// ------------------------------------------------------------------- validate

func TestCardsThatCannotBeDrawnAreACompileError(t *testing.T) {
	t.Parallel()

	load := (&listLoader{}).loader(0)
	for name, tc := range map[string]struct {
		body  webui.View
		names []string
	}{
		"no load":               {webui.Cards[story]{Headline: pTitle}, []string{"Cards", "Load"}},
		"no headline":           {webui.Cards[story]{Loader: load}, []string{"Cards.Headline"}},
		"a group headline":      {webui.Cards[story]{Loader: load, Headline: webui.Group[story]{pTitle}}, []string{"Cards.Headline", "Group"}},
		"a headline no load":    {webui.Cards[story]{Loader: load, Headline: webui.String[story]{Label: "T"}}, []string{"Cards.Headline", "Load"}},
		"a meta no label":       {webui.Cards[story]{Loader: load, Headline: pTitle, Meta: []webui.Accessor[story]{webui.String[story]{Load: pTitle.Load}}}, []string{"Cards.Meta[0]", "Label"}},
		"a negative page":       {webui.Cards[story]{Loader: (&listLoader{}).loader(-1), Headline: pTitle}, []string{"Cards.Loader.PageSize"}},
		"an href with no url":   {webui.Cards[story]{Loader: load, Headline: pTitle, Open: webui.Href[story]{}}, []string{"Cards.Open", "Href", "URL"}},
		"a url headline":        {webui.Cards[story]{Loader: load, Headline: webui.URL[story]{Label: "T", Load: pLink}}, []string{"Cards.Headline", "URL"}},
		"a badge no load":       {webui.Cards[story]{Loader: load, Headline: pTitle, Badge: webui.Select[story, string]{Label: "K"}}, []string{"Cards.Badge", "Load"}},
		"a badge with a store":  {webui.Cards[story]{Loader: load, Headline: pTitle, Badge: webui.Select[story, string]{Label: "K", Load: pKind.Load, Store: func(*story, []string) {}, Options: pKind.Options}}, []string{"Cards.Badge", "Store"}},
		"a bad origin":          {webui.Cards[story]{Loader: load, Headline: pTitle, Image: webui.Image[story]{Load: func(story) string { return "" }, TrustedOrigins: []string{"http://x.example"}}}, []string{"\"http://x.example\"", "Cards.Image.TrustedOrigins[0]"}},
		"origins and no image":  {webui.Cards[story]{Loader: load, Headline: pTitle, Image: webui.Image[story]{TrustedOrigins: []string{"https://x.example"}}}, []string{"Cards.Image", "TrustedOrigins", "Load"}},
		"an image in a table":   {webui.Table[story]{Loader: webui.RowsLoader[story]{Load: func(context.Context) ([]story, webui.Loaded) { return nil, webui.Ready() }}, Columns: []webui.Accessor[story]{pTitle, webui.Image[story]{Load: func(story) string { return "" }}}}, []string{"Table.Columns[1]", "Image", "Cards.Image"}},
		"an image in a form":    {webui.Form[story]{Load: func(context.Context) (story, webui.Loaded) { return story{}, webui.Ready() }, Fields: []webui.Accessor[story]{webui.Image[story]{Load: func(story) string { return "" }}}}, []string{"Form.Fields[0]", "Image", "Cards.Image"}},
		"cards, no load":        {webui.Cards[story]{Headline: pTitle}, []string{"Cards", "Load"}},
		"cards, a bad headline": {webui.Cards[story]{Loader: load}, []string{"Cards.Headline"}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			refuses(t, editorErrors(t, tc.body), tc.names...)
		})
	}
}

// The link of an Open is checked as any is: it must name a page that is mounted, with the arguments that page takes.
func TestAnOpenIsCheckedLikeAnyLink(t *testing.T) {
	t.Parallel()

	elsewhere := webui.Page[webui.NoArgs]{Path: "/elsewhere", View: webui.Stack{}}
	lost := webui.Link[story, webui.NoArgs]{Page: elsewhere, Args: func(context.Context, story) webui.NoArgs { return webui.NoArgs{} }}
	got := editorErrors(t, webui.Cards[story]{Loader: (&listLoader{}).loader(0), Headline: pTitle, Open: lost})
	refuses(t, got, `"/elsewhere"`)
}

// An Href is a destination that is an address: where the model says, as a link that opens another site in a tab of its own, and only where the address
// may be one. A script in the model is not a link, so the headline is text.
func TestAnHrefIsCheckedAtEveryItemAndALinkThatIsNotOneIsText(t *testing.T) {
	t.Parallel()

	src := &listLoader{}
	h, _ := listPages(webui.Cards[story]{Title: "Latest", Loader: src.loader(5), Headline: pTitle, Open: webui.Href[story]{URL: func(s story) string {
		if s.ID == "b" {
			return "javascript:alert(1)"
		}
		return pLink(s)
	}}}, nil)
	body := serve(h, http.MethodGet, "/admin/e").Body.String()
	assert.Contains(t, body, `href="https://wealthfolio.app/" target="_blank" rel="noopener noreferrer">Show HN: Wealthfolio`)
	assert.False(t, strings.Contains(body, "javascript:"))
	assert.Contains(t, body, "Nginx has moved to GitHub") // still shown, as text
}

// A click on an item's headline can be an Action, as a click on a row can: the headline is a button in a form that posts the item's key, the action is run with the item
// that was found again by that key, and an item that its Guard refuses is text.
func TestAnActionOnAnItemRunsWithTheItemThatTheKeyNames(t *testing.T) {
	t.Parallel()

	var ran []string
	open := webui.Action[story]{
		Guard: func(_ context.Context, s story) error {
			if s.ID == "b" {
				return webui.Disabled("not this one") // not the button of a row: no button for an item that it refuses, whichever error says so
			}
			return nil
		},
		Run: func(_ context.Context, s story) (webui.Outcome, error) {
			ran = append(ran, s.ID)
			return webui.Success("Opened " + s.ID), nil
		},
	}
	src := &listLoader{}
	h := editorApp(webui.Cards[story]{Title: "Latest", Loader: src.loader(5), Headline: pTitle, Open: open, Key: func(s story) string { return s.ID }})
	p := pageOf(t, h, "/admin/e")

	view, _ := p.Field("_view")
	assert.Equal(t, view.Value, "p")
	assert.Equal(t, len(p.ByRole("button", "Show HN: Wealthfolio")), 1)
	assert.True(t, page.One(t, "the headline's button", p.ByRole("button", "Show HN: Wealthfolio")).Attr("value") == "click:0:a")
	for _, f := range fieldsNamed(p, "_act") {
		assert.False(t, f.Value == "click:0:b") // refused: plain text
	}
	assert.Contains(t, p.Root().Text(), "Nginx has moved to GitHub")

	assert.Equal(t, post(h, "/admin/e", formValues("_view", "p", "_act", "click:0:a")).Code, http.StatusSeeOther)
	assert.DeepEqual(t, ran, []string{"a"})

	// What names no item that there is, or posts the Guard's refusal, runs nothing.
	for _, act := range []string{"click:0:nobody", "click:0:b", "row:0:a", "click:0:"} {
		post(h, "/admin/e", formValues("_view", "p", "_act", act))
	}
	assert.DeepEqual(t, ran, []string{"a"})
}

// An item is found again on the page that the address names, which is the page that the visitor saw: one of another page is not there to be acted on.
func TestAnActionOnAnItemOfAnotherPageIsFoundOnThatPage(t *testing.T) {
	t.Parallel()

	var ran []string
	open := webui.Action[story]{Run: func(_ context.Context, s story) (webui.Outcome, error) {
		ran = append(ran, s.ID)
		return webui.Success("Opened " + s.ID), nil
	}}
	h := editorApp(webui.Cards[story]{Title: "Latest", Loader: (&listLoader{}).loader(2), Headline: pTitle, Open: open, Key: func(s story) string { return s.ID }})

	// The second page has c and d, and its form posts to the address of that page.
	p := pageOf(t, h, "/admin/e?latest.offset=2")
	assert.Equal(t, len(p.ByRole("button", "Infinity, realistic AI characters")), 1)
	assert.Equal(t, post(h, "/admin/e?latest.offset=2", formValues("_view", "p", "_act", "click:0:c")).Code, http.StatusSeeOther)
	assert.DeepEqual(t, ran, []string{"c"})

	// An item of the first page is not on the second, and runs nothing from it.
	post(h, "/admin/e?latest.offset=2", formValues("_view", "p", "_act", "click:0:a"))
	assert.DeepEqual(t, ran, []string{"c"})
}

func TestAnActionOnAnItemIsCheckedWhenTheAppCompiles(t *testing.T) {
	t.Parallel()

	load := (&listLoader{}).loader(0)
	run := func(context.Context, story) (webui.Outcome, error) { return webui.Success("done"), nil }
	refuses(t, editorErrors(t, webui.Cards[story]{Loader: load, Headline: pTitle, Open: webui.Action[story]{Run: run}}), "Cards.Open", "Key")
	refuses(t, editorErrors(t, webui.Cards[story]{Loader: load, Headline: pTitle, Open: webui.Action[story]{Run: run}}), "Cards.Open", "Key")
	refuses(t, editorErrors(t, webui.Cards[story]{Loader: load, Headline: pTitle, Key: func(s story) string { return s.ID }, Open: webui.Action[story]{Run: run, Confirm: "Sure?"}}), "Cards.Open", "Confirm")
	refuses(t, editorErrors(t, webui.Cards[story]{Loader: load, Headline: pTitle, Key: func(s story) string { return s.ID }, Open: webui.Action[story]{}}), "Cards.Open", "Run")
}

// A list takes any kind of Loader, as a table does, and asks it for the first items: one more than it shows, to know there are more, from the start, with no sort and no filter.
func TestCardsTakeAnyKindOfLoaderAndAskForTheirPage(t *testing.T) {
	t.Parallel()

	shown := func(body string) int { return len(items(page.Parse(t, body))) }

	// Every item at hand: the library pages them, and says how many there are.
	rows := editorApp(webui.Cards[story]{Title: "Latest", Headline: pTitle, Loader: webui.RowsLoader[story]{PageSize: 2, Load: func(context.Context) ([]story, webui.Loaded) { return stories, webui.Ready() }}})
	body := serve(rows, http.MethodGet, "/admin/e").Body.String()
	assert.Equal(t, shown(body), 2)
	assert.Contains(t, body, "1–2 of 5")
	body = serve(rows, http.MethodGet, "/admin/e?latest.offset=2").Body.String()
	assert.Contains(t, body, "Infinity") // the library found the page in what it holds, and not the first of it again
	assert.Equal(t, shown(body), 2)

	// A source that pages: handed the window of the page, and nothing else of a table's query.
	var asked webui.PagedQuery
	paged := editorApp(webui.Cards[story]{Title: "Latest", Headline: pTitle, Loader: webui.PagedLoader[story]{PageSize: 2, Load: func(_ context.Context, q webui.PagedQuery) (webui.PagedWindow[story], webui.Loaded) {
		asked = q
		return webui.PagedWindow[story]{Items: stories[q.Offset : q.Offset+q.Limit], Total: len(stories)}, webui.Ready()
	}}})
	body = serve(paged, http.MethodGet, "/admin/e?latest.offset=2").Body.String()
	assert.Equal(t, shown(body), 2)
	assert.Contains(t, body, "3–4 of 5")
	assert.DeepEqual(t, asked, webui.PagedQuery{Offset: 2, Limit: 2}) // a window, and no sort or filter

	// A source that pages by a cursor: the first page, of that size, and then the page that the cursor names, with the footer of a table of a feed.
	var after string
	var limit int
	feed := editorApp(webui.Cards[story]{Title: "Latest", Headline: pTitle, Loader: webui.CursorLoader[story]{PageSize: 2, Load: func(_ context.Context, a string, n int) ([]story, string, webui.Loaded) {
		after, limit = a, n
		if a == "" {
			return stories[:n], "next", webui.Ready()
		}
		return stories[n : 2*n], "", webui.Ready()
	}}})
	body = serve(feed, http.MethodGet, "/admin/e").Body.String()
	assert.Equal(t, shown(body), 2)
	assert.Equal(t, after, "")
	assert.Equal(t, limit, 2)
	assert.Contains(t, body, "latest.after=next")
	p := pageOf(t, feed, "/admin/e?latest.after=next&latest.row=3")
	assert.Equal(t, after, "next")
	assert.Contains(t, p.Root().Text(), "Showing rows 3–4")
	assert.Equal(t, len(p.ByRoleContaining("link", "First page")), 1) // a feed's way back
	assert.True(t, page.One(t, "the Next button", p.ByRole("button", "Next")).Has("disabled"))
}

// itemLinks are the links to where an item leads: the links of the items of a page, which are not the pager's.
func itemLinks(p *page.Page) []page.Link {
	var out []page.Link
	for _, li := range p.ByRole("listitem", "") {
		out = append(out, li.Links()...)
	}
	return out
}

// How many a page holds is the loader's. Left zero it is 25, whichever view shows it.
func TestALoaderThatLeavesTheSizeAloneIsPagedBy25InEveryView(t *testing.T) {
	t.Parallel()

	var mu sync.Mutex
	limits := map[int]bool{}
	loader := webui.PagedLoader[story]{Load: func(_ context.Context, q webui.PagedQuery) (webui.PagedWindow[story], webui.Loaded) {
		mu.Lock()
		limits[q.Limit] = true
		mu.Unlock()
		return webui.PagedWindow[story]{Items: stories[:min(q.Limit, len(stories))], Total: len(stories)}, webui.Ready()
	}}
	h := editorApp(webui.Stack{
		webui.Table[story]{Title: "Rows", Loader: loader, Columns: []webui.Accessor[story]{pTitle}},
		webui.Cards[story]{Title: "Cards", Loader: loader, Headline: pTitle},
	})
	assert.Equal(t, serve(h, http.MethodGet, "/admin/e").Code, http.StatusOK)
	assert.DeepEqual(t, limits, map[int]bool{25: true})
}

// A negative size is refused at the loader, of whichever kind, and the message names it.
func TestANegativePageSizeIsRefusedAtTheLoader(t *testing.T) {
	t.Parallel()

	rows := webui.RowsLoader[story]{PageSize: -1, Load: func(context.Context) ([]story, webui.Loaded) { return stories, webui.Ready() }}
	feed := webui.CursorLoader[story]{PageSize: -1, Load: func(context.Context, string, int) ([]story, string, webui.Loaded) { return nil, "", webui.Ready() }}
	for _, l := range []webui.Loader[story]{rows, feed} {
		refuses(t, editorErrors(t, webui.Table[story]{Loader: l, Columns: []webui.Accessor[story]{pTitle}}), "Table.Loader.PageSize", "negative")
		refuses(t, editorErrors(t, webui.Cards[story]{Loader: l, Headline: pTitle}), "Cards.Loader.PageSize", "negative")
	}
}

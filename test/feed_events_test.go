package webui_test

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Olian04/webui/pkg/webui"
	"github.com/Olian04/webui/test/util/assert"
)

// entry is an item of a feed that is read as a social feed is: it has a text, a picture and a moment.
type entry struct {
	ID, Title, Text, Avatar string
	At                      time.Time
}

var (
	entryTitle = webui.String[entry]{Label: "Title", Load: func(p entry) string { return p.Title }}
	entryText  = webui.Markdown[entry]{Label: "Text", Load: func(p entry) string { return p.Text }}
	entryAt    = webui.OptionalTime[entry]{Label: "Posted", Load: func(p entry) *time.Time {
		if p.At.IsZero() {
			return nil
		}
		return &p.At
	}}
)

// day is noon on a day of January 2026, in UTC.
func dayOf(d int) time.Time { return time.Date(2026, time.January, d, 12, 0, 0, 0, time.UTC) }

// entries are given latest first, as a Loader gives them: two on the 3rd, one with no time, one on the 2nd, one on the 1st.
var entries = []entry{
	{ID: "p5", Title: "Fifth", At: dayOf(3).Add(time.Hour)},
	{ID: "p4", Title: "Fourth", At: dayOf(3)},
	{ID: "p3", Title: "Third"},
	{ID: "p2", Title: "Second", At: dayOf(2)},
	{ID: "p1", Title: "First", At: dayOf(1)},
}

func entryFeed(rows []entry) webui.Feed[entry, webui.None] {
	return webui.Feed[entry, webui.None]{
		Title: "Posts", Headline: entryTitle, Key: func(p entry) string { return p.ID }, Time: entryAt,
		Loader: webui.RowsLoader[entry]{PageSize: 2, Load: func(context.Context) ([]entry, webui.Loaded) { return rows, webui.Ready() }},
	}
}

// placesOf is where each title is in the page, so that a test can say which comes first.
func placesOf(body string, titles ...string) []int {
	var at []int
	for _, title := range titles {
		at = append(at, strings.Index(body, ">"+title+"<"))
	}
	return at
}

func TestAFeedThatIsNotNewestAtTopDrawsTheLatestLastAndLoadsEarlierAtItsHead(t *testing.T) {
	t.Parallel()

	f := entryFeed(entries)
	body := serve(editorApp(f), http.MethodGet, "/admin/e").Body.String()
	at := placesOf(body, "Fourth", "Fifth") // the first page is the two latest: the loader gives the latest first
	assert.True(t, at[0] > 0 && at[1] > 0)
	assert.True(t, at[0] < at[1])                                                         // drawn the other way round: the latest is last
	assert.Contains(t, body, `data-feed="bottom"`)                                        // and it is the live end
	assert.True(t, strings.Index(body, "Load earlier") < strings.Index(body, ">Fourth<")) // with the way to older ones at the head

	f.NewestAtTop = true
	body = serve(editorApp(f), http.MethodGet, "/admin/e").Body.String()
	at = placesOf(body, "Fifth", "Fourth")
	assert.True(t, at[0] > 0 && at[0] < at[1]) // as the loader gave them
	assert.Contains(t, body, `data-feed="top"`)
	assert.True(t, strings.Index(body, "Load earlier") > strings.Index(body, ">Fourth<")) // and the way to older ones is at the foot
}

func TestAFeedGrowsByThePagesInItsAddress(t *testing.T) {
	t.Parallel()

	f := entryFeed(entries)
	f.NewestAtTop = true
	h := editorApp(f)

	first := serve(h, http.MethodGet, "/admin/e").Body.String()
	assert.Contains(t, first, "posts.pages=2")
	assert.False(t, strings.Contains(first, ">Third<"))

	second := serve(h, http.MethodGet, "/admin/e?posts.pages=2").Body.String()
	assert.Contains(t, second, ">Third<") // the pages before, and one more
	assert.Contains(t, second, ">Fifth<")
	assert.False(t, strings.Contains(second, ">First<"))
	assert.Contains(t, second, "posts.pages=3")

	last := serve(h, http.MethodGet, "/admin/e?posts.pages=3").Body.String()
	assert.Contains(t, last, ">First<")
	assert.False(t, strings.Contains(last, "Load earlier")) // nothing is left to load

	// An address that makes no sense is the first page.
	for _, bad := range []string{"0", "-4", "many"} {
		body := serve(h, http.MethodGet, "/admin/e?posts.pages="+bad).Body.String()
		assert.False(t, strings.Contains(body, ">Third<"))
	}
}

func TestAFeedOfACursorSourceFollowsTheCursorForEachPageAndNoFurtherThanTheCap(t *testing.T) {
	t.Parallel()

	var calls atomic.Int32
	f := entryFeed(nil)
	f.Loader = webui.CursorLoader[entry]{PageSize: 1, Load: func(_ context.Context, after string, _ int) ([]entry, string, webui.Loaded) {
		calls.Add(1)
		n := 0
		_, _ = fmt.Sscanf(after, "c%d", &n) // the cursor is the number of the last one
		return []entry{{ID: fmt.Sprintf("n%d", n+1), Title: fmt.Sprintf("Number %d", n+1), At: dayOf(1)}}, fmt.Sprintf("c%d", n+1), webui.Ready()
	}}
	h := editorApp(f)

	body := serve(h, http.MethodGet, "/admin/e?posts.pages=3").Body.String()
	assert.Equal(t, calls.Load(), int32(3)) // a call for each page, from the first
	assert.Contains(t, body, ">Number 3<")
	assert.Contains(t, body, "posts.pages=4")

	calls.Store(0)
	body = serve(h, http.MethodGet, "/admin/e?posts.pages=500").Body.String()
	assert.Equal(t, calls.Load(), int32(20))                // the cap
	assert.False(t, strings.Contains(body, "Load earlier")) // at it there is no more to ask for
}

func TestAFeedDrawsADayRuleWhereTheDayChangesAndNotForAnItemThatHasNoTime(t *testing.T) {
	t.Parallel()

	f := entryFeed(entries)
	f.NewestAtTop = true
	f.DaySeparators = true
	f.Loader = webui.RowsLoader[entry]{PageSize: 10, Load: func(context.Context) ([]entry, webui.Loaded) { return entries, webui.Ready() }}
	body := serve(editorApp(f), http.MethodGet, "/admin/e").Body.String()
	assert.Equal(t, strings.Count(body, `role="separator"`), 3) // the 3rd, the 2nd and the 1st: not one for the item with no time, and not a second for the 3rd
	assert.Contains(t, body, `data-day="2026-01-03"`)
	assert.Contains(t, body, "Saturday, 3 January 2026")
	// Each heads its day: before the first item drawn of it.
	assert.True(t, strings.Index(body, `data-day="2026-01-03"`) < strings.Index(body, ">Fifth<"))
	assert.True(t, strings.Index(body, ">Third<") < strings.Index(body, `data-day="2026-01-02"`)) // the item with no time stays with the day it is in
	assert.True(t, strings.Index(body, `data-day="2026-01-02"`) < strings.Index(body, ">Second<"))

	// The other way round, the earliest day is first and heads what follows it.
	f.NewestAtTop = false
	body = serve(editorApp(f), http.MethodGet, "/admin/e").Body.String()
	assert.True(t, strings.Index(body, `data-day="2026-01-01"`) < strings.Index(body, ">First<"))
	assert.True(t, strings.Index(body, ">First<") < strings.Index(body, `data-day="2026-01-02"`))
}

func TestAFeedIsDrawnWithABodyAndAPictureAndOnlyWhatIsSafe(t *testing.T) {
	t.Parallel()

	rows := []entry{
		{ID: "a", Title: "Alpha", Text: "**bold** and [a page](/devices)\n\n<script>alert(1)</script>\n\n[sneaky](javascript:alert(2))", Avatar: "/art/a.png", At: dayOf(1)},
		{ID: "b", Title: "Beta", Text: "plain", Avatar: "https://elsewhere.example/b.png", At: dayOf(1)},
		{ID: "c", Title: "Gamma", Text: "trusted", Avatar: "https://cdn.example.com/c.png", At: dayOf(1)},
	}
	f := entryFeed(rows)
	f.Loader = webui.RowsLoader[entry]{PageSize: 10, Load: func(context.Context) ([]entry, webui.Loaded) { return rows, webui.Ready() }}
	f.NewestAtTop = true
	f.Body = entryText
	f.Image = webui.Image[entry]{Load: func(p entry) string { return p.Avatar }, TrustedOrigins: []string{"https://cdn.example.com"}}
	rec := serve(editorApp(f), http.MethodGet, "/admin/e")
	body := rec.Body.String()

	assert.Contains(t, body, "<strong>bold</strong>")
	assert.Contains(t, body, `href="/admin/devices"`) // a link to a page of the app, under its prefix
	assert.False(t, strings.Contains(body, "<script>alert"))
	assert.False(t, strings.Contains(body, "javascript:"))
	assert.Contains(t, body, `src="/art/a.png"`)
	assert.Contains(t, body, `src="https://cdn.example.com/c.png"`)
	assert.False(t, strings.Contains(body, "elsewhere.example")) // not drawn, and the item has none, as an item with none has not
	assert.Contains(t, rec.Header().Get("Content-Security-Policy"), "https://cdn.example.com")
}

func TestABodyThatIsNotMarkdownOrStringAndADayRuleWithNoTimeAreCompileErrors(t *testing.T) {
	t.Parallel()

	with := func(spoil func(*webui.Feed[entry, webui.None])) webui.View {
		f := entryFeed(entries)
		spoil(&f)
		return f
	}
	for name, tc := range map[string]struct {
		body  webui.View
		names []string
	}{
		"a code body": {with(func(f *webui.Feed[entry, webui.None]) {
			f.Body = webui.Code[entry]{Label: "C", Load: func(p entry) string { return p.Text }}
		}), []string{"Feed.Body"}},
		"a markdown headline": {with(func(f *webui.Feed[entry, webui.None]) { f.Headline = entryText }), []string{"Feed.Headline", "Markdown"}},
		"day rules without a time": {with(func(f *webui.Feed[entry, webui.None]) {
			f.Time = nil
			f.DaySeparators = true
		}), []string{"Feed.DaySeparators", "Time"}},
		"day rules with a time that is a string": {with(func(f *webui.Feed[entry, webui.None]) {
			f.Time = entryTitle
			f.DaySeparators = true
		}), []string{"Feed.DaySeparators", "Time"}},
		"a picture's origin with no load": {with(func(f *webui.Feed[entry, webui.None]) {
			f.Image = webui.Image[entry]{TrustedOrigins: []string{"https://cdn.example.com"}}
		}), []string{"Feed.Image", "Load"}},
		"a body that is a markdown with a bad origin": {with(func(f *webui.Feed[entry, webui.None]) {
			f.Body = webui.Markdown[entry]{Label: "T", Load: entryText.Load, TrustedOrigins: []string{"cdn.example.com/x"}}
		}), []string{"Feed.Body", "TrustedOrigins"}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			refuses(t, editorErrors(t, tc.body), tc.names...)
		})
	}
}

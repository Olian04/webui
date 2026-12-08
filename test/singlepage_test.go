package webui_test

import (
	"context"
	"errors"
	"image"
	"image/color"
	"net/http"
	"strings"
	"testing"

	"github.com/Olian04/webui/pkg/icon/fontawesome"
	"github.com/Olian04/webui/pkg/webui"
	"github.com/Olian04/webui/test/util/assert"
	"github.com/Olian04/webui/test/util/page"
)

// noNav is an app with pages and not one entry in the navigation: the pages are reached by link, and by the address.
func noNav() http.Handler {
	home := webui.Page[webui.NoArgs]{Path: "/devices", View: webui.Stack{}}
	alerts := webui.Page[webui.NoArgs]{Path: "/alerts", View: webui.Stack{}}
	return webui.App{Brand: webui.Brand{Name: "Demo"}, Pages: webui.Pages{home, alerts}}.MustCompile("/admin")
}

// onePage is an app whose one page has an entry in the navigation.
func onePage(guard func(context.Context, webui.NoArgs) error) http.Handler {
	only := webui.Page[webui.NoArgs]{Path: "/devices", Guard: guard, View: webui.Stack{}}
	return webui.App{Brand: webui.Brand{Name: "Demo"}, Pages: webui.Pages{only}, Navigation: []webui.NavItem{webui.NavPage{Page: only, Label: "Devices"}}}.MustCompile("/admin")
}

// Whether an app has a sidebar is the author's to say, by the pages that have an entry: where no page declares one, there is nothing for a sidebar to
// list, and the page has its width. What the sidebar held that is not navigation stays, in the top bar.
func TestAnAppWhosePagesDeclareNoEntryHasNoSidebar(t *testing.T) {
	t.Parallel()

	rec := serve(noNav(), http.MethodGet, "/admin/devices")
	assert.Equal(t, rec.Code, http.StatusOK)
	p := page.Parse(t, rec.Body.String())

	assert.Equal(t, len(p.ByRole("complementary", "")), 0)
	assert.Equal(t, len(p.ByRole("navigation", "Main")), 0)
	assert.Equal(t, len(p.ByRole("main", "")), 1)

	// The first crumb is the brand, which is where it leads back to.
	assert.True(t, strings.HasPrefix(trail(t, p)[0], "Demo"))

	// The theme is one icon button in the top bar, once. It is a switch, named by the theme it turns on.
	assert.Equal(t, len(p.ByAttr("data-pref-toggle", "theme")), 1)
	top := page.One(t, "top bar", p.ByRole("banner", ""))
	toggle := page.One(t, "the theme switch", top.ByRole("switch", "Light theme"))
	assert.Equal(t, toggle.Attr("aria-checked"), "false")
	assert.Equal(t, toggle.Attr("data-pref-toggle"), "theme")
}

// An app with no page at all has no entry to list either.
func TestAnAppWithNoPageHasNoSidebar(t *testing.T) {
	t.Parallel()

	p := pageOf(t, webui.App{}.MustCompile("/admin"), "/admin/")
	assert.Equal(t, len(p.ByRole("complementary", "")), 0)
	assert.Equal(t, len(p.ByAttr("data-pref-toggle", "theme")), 1)
}

// The states that the library answers with, a missing page and a method that the page does not take, are drawn in the same shell as a page is.
func TestTheStatesOfAnAppWithNoEntryHaveNoSidebar(t *testing.T) {
	t.Parallel()

	h := noNav()
	assert.Equal(t, len(pageOf(t, h, "/admin/nowhere").ByRole("complementary", "")), 0)
	assert.Equal(t, len(page.Parse(t, serve(h, http.MethodPost, "/admin/devices").Body.String()).ByRole("complementary", "")), 0)
}

// One page is enough, if it has an entry: the app says it wants a sidebar by giving a page one, and the first example of the README is that.
// The theme is the top bar's, with or without a sidebar, and the sidebar has no switch of its own.
func TestAnAppWithOnePageAndAnEntryHasASidebar(t *testing.T) {
	t.Parallel()

	p := pageOf(t, onePage(nil), "/admin/devices")
	assert.Equal(t, len(p.ByRole("complementary", "")), 1)
	assert.Equal(t, len(sidebarNav(t, p).Links()), 1)
	assert.Equal(t, len(p.ByAttr("data-pref-toggle", "theme")), 1)
	assert.Equal(t, len(page.One(t, "top bar", p.ByRole("banner", "")).ByAttr("data-pref-toggle", "theme")), 1) // the top bar's, and not the sidebar's
	assert.Equal(t, len(p.ByAttr("data-pref", "theme")), 0)
}

// A page that lists its entries from the app's data has an entry too, though it may list none or one: the sidebar is not for the number.
func TestAPageThatListsEntriesGivesTheAppASidebar(t *testing.T) {
	t.Parallel()

	for name, names := range map[string][]string{"none": nil, "one": {"Stockholm"}, "three": siteNames} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			site := webui.Page[siteArgs]{
				Path: "/site/{name}", View: webui.Stack{},
			}
			h := webui.App{Pages: webui.Pages{site}, Navigation: []webui.NavItem{webui.NavPages[siteArgs]{Page: site, Load: siteAddresses(names...), Label: siteLabel, Icon: fontawesome.LocationDot}}}.MustCompile("/admin")
			p := pageOf(t, h, "/admin/site/Stockholm")
			assert.Equal(t, len(p.ByRole("complementary", "")), 1)
			assert.Equal(t, len(sidebarNav(t, p).Links()), len(names))
		})
	}
}

// The declaration decides, and not what a visitor may open of it: a visitor whom the Guard of the only entry refuses sees the sidebar the author gave the
// app, with nothing in its list, and not a page that changes shape with who is looking. (The page itself answers 403, in the same shell.)
func TestTheSidebarDoesNotDependOnWhatTheVisitorMayOpen(t *testing.T) {
	t.Parallel()

	refused := func(context.Context, webui.NoArgs) error { return errors.New("not for you") }
	rec := serve(onePage(refused), http.MethodGet, "/admin/devices")
	assert.Equal(t, rec.Code, http.StatusForbidden)
	p := page.Parse(t, rec.Body.String())
	assert.Equal(t, len(p.ByRole("complementary", "")), 1)
	assert.Equal(t, len(sidebarNav(t, p).Links()), 0)
	assert.Equal(t, len(page.One(t, "top bar", p.ByRole("banner", "")).ByAttr("data-pref-toggle", "theme")), 1)
}

// The mark of the app, which is in the sidebar's brand, is at the head of the top bar when there is no sidebar, so that the app still has its logo on
// screen: the library's own when the app has none, and the app's when it has.
func TestTheMarkOfAnAppWithNoSidebarLeadsTheTopBar(t *testing.T) {
	t.Parallel()

	top := page.One(t, "top bar", pageOf(t, noNav(), "/admin/devices").ByRole("banner", ""))
	mark := top.Children()[0] // what leads the bar is a picture, which is decoration: the app's name is the text beside it
	assert.True(t, mark.Hidden())
	assert.False(t, mark.Has("for")) // and not the button of a drawer
	assert.True(t, mark.Before(page.One(t, "the breadcrumb", top.ByRole("navigation", "Breadcrumb"))))

	img := image.NewNRGBA(image.Rect(0, 0, 8, 8))
	img.SetNRGBA(1, 1, color.NRGBA{R: 255, A: 255})
	only := webui.Page[webui.NoArgs]{Path: "/devices", View: webui.Stack{}}
	h := webui.App{Brand: webui.Brand{Name: "Demo", Logo: img}, Pages: webui.Pages{only}}.MustCompile("/admin")
	own := page.One(t, "top bar", pageOf(t, h, "/admin/devices").ByRole("banner", ""))
	logo := own.ByRole("presentation", "") // a picture that is decoration: the app's name is the text beside it
	assert.Equal(t, len(logo), 1)
	assert.Equal(t, logo[0].Attr("src"), assetURL(t, h, "logo"))
}

// With a sidebar the mark is in the sidebar's brand, and is not drawn twice.
func TestTheMarkOfAnAppWithASidebarIsNotInTheTopBar(t *testing.T) {
	t.Parallel()

	top := page.One(t, "top bar", pageOf(t, onePage(nil), "/admin/devices").ByRole("banner", ""))
	assert.True(t, top.Children()[0].Has("for")) // what leads the bar is the button of the drawer, which has the mark in it, and not a mark of its own
}

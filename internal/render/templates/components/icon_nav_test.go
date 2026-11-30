package components

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/Olian04/webui/test/util/assert"
	"github.com/Olian04/webui/test/util/page"
)

// Icon and NavItem are Go and not templ components, for the cost of a component that has nothing to say that a string does not. What they say is read here as a
// browser reads it: an icon is an element that has the classes of the font and of the caller and is hidden from a reader or says what it is, a link is where
// its address says and is called what its label says, and nothing that is written in a title, a label or an address is anything but text.

func rendered(t *testing.T, render func(context.Context, *bytes.Buffer) error) *page.Page {
	t.Helper()

	var b bytes.Buffer
	assert.NoError(t, render(context.Background(), &b))
	return page.Parse(t, b.String())
}

func drawnIcon(t *testing.T, props IconProps) *page.Page {
	t.Helper()
	return rendered(t, func(ctx context.Context, b *bytes.Buffer) error { return Icon(props).Render(ctx, b) })
}

func classes(e page.El) []string { return strings.Fields(e.Attr("class")) }

func TestAnIconHasTheClassOfAnIconAndTheClassesOfTheCaller(t *testing.T) {
	t.Parallel()

	for name, tc := range map[string]struct {
		props IconProps
		want  []string
	}{
		"the icon":        {IconProps{Name: "house"}, []string{"icon"}},
		"and a class":     {IconProps{Name: "house", Class: "ni"}, []string{"icon", "ni"}},
		"and two":         {IconProps{Name: "house", Class: "ni menu-icon"}, []string{"icon", "ni", "menu-icon"}},
		"spaced out":      {IconProps{Name: "house", Class: "  spaced   out "}, []string{"icon", "spaced", "out"}},
		"a hostile name":  {IconProps{Name: "a<b"}, []string{"icon"}},
		"a hostile class": {IconProps{Name: "house", Class: `x"y <z>`}, []string{"icon", `x"y`, "<z>"}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			icon := page.One(t, "the icon", drawnIcon(t, tc.props).ByAttr("class", ""))
			assert.DeepEqual(t, classes(icon), tc.want)
		})
	}
}

// An icon that the library draws is a reference to its symbol in the app's file of icons, found in the context of the request; a component drawn on its own refers to the page itself.
func TestAnIconIsAReferenceToItsSymbolInTheAppsFileOfIcons(t *testing.T) {
	t.Parallel()

	draw := func(ctx context.Context, props IconProps) page.El {
		var b bytes.Buffer
		assert.NoError(t, Icon(props).Render(ctx, &b))
		return page.One(t, "the use", page.Parse(t, b.String()).ByAttr("href", ""))
	}
	withSet := WithIcons(context.Background(), NewIconSet("/admin/_webui/icons.0a1b2c3d.svg"))
	assert.Equal(t, draw(withSet, IconProps{Name: IconGear}).Attr("href"), "/admin/_webui/icons.0a1b2c3d.svg#webui-gear")
	assert.Equal(t, draw(context.Background(), IconProps{Name: IconGear}).Attr("href"), "#webui-gear")
	// Two apps in one program are two sets, and each icon is drawn from its own.
	other := WithIcons(context.Background(), NewIconSet("/other/_webui/icons.ffffffff.svg"))
	assert.Equal(t, draw(other, IconProps{Name: IconGear}).Attr("href"), "/other/_webui/icons.ffffffff.svg#webui-gear")
	assert.Equal(t, draw(withSet, IconProps{Name: IconGear}).Attr("href"), "/admin/_webui/icons.0a1b2c3d.svg#webui-gear")
}

func TestAnIconIsHiddenFromAReaderUnlessItHasATitle(t *testing.T) {
	t.Parallel()

	hidden := page.One(t, "the icon", drawnIcon(t, IconProps{Name: "house"}).ByAttr("class", ""))
	assert.True(t, hidden.Hidden())

	for _, title := range []string{"Home", `A "quoted" <b> & 'x'`} {
		named := page.One(t, "the icon", drawnIcon(t, IconProps{Name: "house", Class: "ni", Title: title}).ByRole("img", title))
		assert.Equal(t, named.Attr("aria-label"), title)
		assert.Equal(t, named.Children()[0].Text(), title) // the title element, and whatever it holds is text
		assert.False(t, named.Hidden())
	}

	// With no name there is no icon.
	assert.Equal(t, len(drawnIcon(t, IconProps{Class: "ni", Title: "t"}).ByAttr("class", "")), 0)
}

func navOf(t *testing.T, props NavItemProps) page.El {
	t.Helper()

	p := rendered(t, func(ctx context.Context, b *bytes.Buffer) error { return NavItem(props).Render(ctx, b) })
	var links []page.El
	for _, e := range p.ByAttr("href", "") {
		if e.Tag() == "a" { // not the use of an icon, which has an href of its own
			links = append(links, e)
		}
	}
	return page.One(t, "the entry", links)
}

func TestANavItemIsALinkThatIsCalledWhatItsLabelSaysAndLeadsWhereItsAddressSays(t *testing.T) {
	t.Parallel()

	for _, label := range []string{"Devices", `A "q" <b> & 'x'`, "Ünï", ""} {
		entry := navOf(t, NavItemProps{Label: label, Href: "/admin/a?x=1&y=\"2\"", Icon: AppIcon{Sprite: "/admin/_webui/icons.0a1b2c3d.svg", ID: "fa-bell"}})
		assert.Equal(t, entry.Attr("href"), "/admin/a?x=1&y=\"2\"")
		assert.Equal(t, entry.Attr("title"), label)
		assert.Equal(t, entry.Name(), label)
		assert.False(t, entry.Has("aria-current"))
	}
	assert.Equal(t, navOf(t, NavItemProps{Label: "Devices", Href: "/admin/device", Active: true}).Attr("aria-current"), "page")
}

func TestANavItemHasAnIconOrAnEmptyPlaceOfOneAndNeitherIsItsName(t *testing.T) {
	t.Parallel()

	withIcon := navOf(t, NavItemProps{Label: "Devices", Href: "/x", Icon: AppIcon{Sprite: "/admin/_webui/icons.0a1b2c3d.svg", ID: "fa-display"}})
	assert.True(t, len(withIcon.ByAttr("class", "")) > 0) // the icon is drawn
	assert.Equal(t, withIcon.AllText(), "Devices")        // and says nothing

	plain := navOf(t, NavItemProps{Label: "Plain", Href: "/x"})
	assert.Equal(t, plain.AllText(), "Plain") // the place of an icon holds nothing, so that the labels line up
	assert.Equal(t, plain.Name(), "Plain")
}

// An address that a browser would run, and not follow, is not one that an entry leads to.
func TestANavItemDoesNotLeadToAddressThatWouldRunSomething(t *testing.T) {
	t.Parallel()

	for _, href := range []string{"javascript:alert(1)", "data:text/html,<b>", "JaVaScRiPt:x"} {
		entry := navOf(t, NavItemProps{Label: "x", Href: href})
		assert.False(t, strings.HasPrefix(strings.ToLower(entry.Attr("href")), "javascript:"))
		assert.False(t, strings.HasPrefix(strings.ToLower(entry.Attr("href")), "data:"))
	}
}

// An icon that an app named is drawn as a reference to its symbol in the app's file of icons: hidden from a reader, in the class of the place it is in, and not the outline.
func TestAnAppIconIsAReferenceToItsSymbolInTheAppsFile(t *testing.T) {
	t.Parallel()

	icon := AppIcon{Sprite: "/admin/_webui/icons.0a1b2c3d.svg", ID: "fa-house"}
	assert.Equal(t, icon.Markup("ni"), `<svg class="ni" aria-hidden="true" focusable="false"><use href="/admin/_webui/icons.0a1b2c3d.svg#fa-house"/></svg>`)
	assert.Equal(t, icon.Markup("menu-icon"), `<svg class="menu-icon" aria-hidden="true" focusable="false"><use href="/admin/_webui/icons.0a1b2c3d.svg#fa-house"/></svg>`)
	assert.Equal(t, icon.Markup("ni"), icon.Markup("ni")) // made once
	assert.True(t, AppIcon{}.None())
	assert.False(t, icon.None())

	// What is written into the markup is escaped, whatever it is.
	hostile := AppIcon{Sprite: `/a"><script>`, ID: `x"y`}
	assert.False(t, strings.Contains(hostile.Markup(`c"`), `"><script>`))
}

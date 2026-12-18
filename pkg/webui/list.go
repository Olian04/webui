package webui

import (
	"fmt"
	"slices"

	"github.com/Olian04/webui/internal/args"
	"github.com/Olian04/webui/internal/ir"
	"github.com/Olian04/webui/internal/markdown"
)

// List is a panel that lists items of a model, newest first or in whatever order the source gives them: each has a headline, a line of small facts beneath it
// (its age, its author, a count, where it came from), and, when it has them, a picture and a badge. It is for the things a page says "here is what is new" about,
// where a [Table] would be a column of cells and a reader wants the headlines.
//
// It shows the first of what its Loader gives it, and, when there are more, a Show more link that shows PageSize more: a real link, so it works without
// script, which with script replaces the list in place: the list keeps the height it had, scrolls, and is at the first item that was loaded, so that what is around it does not move (without script the page is loaded again and the list is as high as its items, up to the height of the window, and then scrolls). How many are shown is in the address as the panel's name and ".limit", as a table keeps its page. Nothing is kept
// on the server. It only reads: a headline leads to where the item is, with [List.Open], and a list has no row actions.
//
// Its source is a [Loader], as a table's is, and it asks for the first items only: a [RowsLoader] suits a list of what is at hand, and a [PagedLoader] or a [FeedLoader] one that is
// asked for a few.
type List[M any] struct {
	// Title is the panel's heading, and, when it has no ID, names the panel's view state in the address: "latest" for a List titled "Latest", and "list" when it has none.
	Title string

	// ID names the panel's view state in the address ("latest.sort"): the title in lower case with dashes when it is empty, so rewording the title moves every
	// address that has its state; set an ID to keep them where they are. It is lower-case letters, digits and single dashes, and no other panel of the page
	// has it (two panels of one Tabs may, as only one is on screen).
	ID string

	// Description is a description, shown in a popover from an information icon beside the title.
	Description string

	// HeadActions are buttons and links in the panel's head, at the right of its title, for the panel as a whole: an [Action] or a [Link] of [NoArgs], as in a
	// [Toolbar], and with the same Guard, Confirm and Role. They are not a menu: each is drawn, and an app that has more than a few has a Toolbar.
	HeadActions []ToolbarItem

	// Loader is where the items come from, in the order they are shown: a [RowsLoader] hands over every item and the library shows the first of them, a [PagedLoader] is asked for the
	// window of the first items (an Offset of 0 and a Limit of what is on screen plus one, so that the panel can tell whether there are more, with no sort and no filter), and a
	// [FeedLoader] for the first page of that size. A source that has more than it was asked for is not asked again to count. The loader is called on every request that needs
	// the panel's items, and the library keeps nothing between requests: if asking is costly, cache it in your app.
	Loader Loader[M]

	// PageSize is how many items are shown at first, and how many more each Show more adds. Five when it is left zero.
	PageSize int

	// Headline is the item's title: an accessor for text, such as a [String]. It is required. It is text, and the address it leads to is Open's: a [URL],
	// whose text is the same on every row, is not a headline.
	Headline Accessor[M]

	// Open is what a click on an item's headline does: a [Link] to a page of the app, built from the item, an [Href] to an address, such as another site, or an
	// [Action] for what neither can do. A Link or an Href makes the headline a real anchor (an Href opens a tab of its own), and an item whose page refuses
	// the visitor is plain text. An Action is handed the item, and is a POST, so it cannot be opened in a tab and needs Key; an item that its Guard refuses is plain text too,
	// whichever error says so, and a Label, a Role and a Confirm are not drawn, there being no button. Left nil, no item leads anywhere.
	Open Control[M]

	// Key identifies an item, such as by its ID. It is required when Open is an Action, because a request names an item by identity and never by position, and is
	// asked of the items that Load returns, which are found again when the action is posted.
	Key func(M) string

	// Meta are the small facts under the headline, in order, separated by a dot: an item that has no value for one (an empty text) is shown without it.
	Meta []Accessor[M]

	// Image is the URL of the item's picture, when it has one: a path on this site, which the app serves, or an https address from one of TrustedOrigins.
	// Any other address is not drawn, and the item has no picture, as one with none has not: never a broken one. It is decoration, with no text of its own, since the
	// headline names the item. Left nil, no item has one.
	Image func(M) string

	// Badge is a [Select] drawn beside the headline, such as Live or the kind of an item. Left empty, no item has one.
	Badge SelectLike[M]

	// TrustedOrigins are the origins that serve the pictures of Image besides this site, each written as https://host or https://host:port, with nothing after it, as
	// they are for a [Markdown]. The content security policy of a page with a panel that names origins has them in its img-src, and no other page does.
	TrustedOrigins []string
}

// CardLayout is how the cards of a [Cards] are laid out: a closed set, with CardsGrid as the zero value.
type CardLayout uint8

const (
	// CardsGrid wraps the cards into rows, as many to a row as there is room for. It is the default.
	CardsGrid CardLayout = iota

	// CardsScroll puts the cards in one row that scrolls sideways, with each card snapping into place. It can be reached and moved by the keyboard.
	CardsScroll
)

// Cards is a [List] whose items are cards: a picture over a headline, a badge and the line of small facts, in a grid that wraps or a row that scrolls. It has the same
// source, the same Show more, and the same fields, and is for items that are looked at as much as read, such as videos or products.
type Cards[M any] struct {
	// Title, ID, Description, HeadActions, Loader, PageSize, Headline, Open, Key, Meta, Image, Badge and TrustedOrigins are those of a [List].
	Title       string
	ID          string
	Description string

	// HeadActions are buttons and links in the panel's head, at the right of its title, for the panel as a whole: an [Action] or a [Link] of [NoArgs], as in a
	// [Toolbar], and with the same Guard, Confirm and Role. They are not a menu: each is drawn, and an app that has more than a few has a Toolbar.
	HeadActions []ToolbarItem
	Loader      Loader[M]
	PageSize    int

	Headline Accessor[M]
	Open     Control[M]
	Key      func(M) string
	Meta     []Accessor[M]

	Image          func(M) string
	Badge          SelectLike[M]
	TrustedOrigins []string

	// Layout is a grid that wraps, which is the default, or a row that scrolls.
	Layout CardLayout
}

// ASSERT: List and Cards implement View
var (
	_ View = List[struct{}]{}
	_ View = Cards[struct{}]{}
)

// itemsSpec is what a List and a Cards share, so that they are validated and lowered in one place.
type itemsSpec[M any] struct {
	what     string // "List" or "Cards"
	cards    bool
	scroll   bool
	title    string
	id       string
	desc     string
	head     []ToolbarItem
	loader   Loader[M]
	pageSize int

	headline Accessor[M]
	open     Control[M]
	key      func(M) string
	meta     []Accessor[M]
	image    func(M) string
	badge    SelectLike[M]
	origins  []string
	layout   CardLayout
}

func (f List[M]) spec() itemsSpec[M] {
	return itemsSpec[M]{
		what: "List", title: f.Title, id: f.ID, desc: f.Description, head: f.HeadActions, loader: f.Loader, pageSize: f.PageSize,
		headline: f.Headline, open: f.Open, key: f.Key, meta: f.Meta, image: f.Image, badge: f.Badge, origins: f.TrustedOrigins,
	}
}

func (c Cards[M]) spec() itemsSpec[M] {
	return itemsSpec[M]{
		what: "Cards", cards: true, scroll: c.Layout == CardsScroll, layout: c.Layout, title: c.Title, id: c.ID, desc: c.Description, head: c.HeadActions, loader: c.Loader, pageSize: c.PageSize,
		headline: c.Headline, open: c.Open, key: c.Key, meta: c.Meta, image: c.Image, badge: c.Badge, origins: c.TrustedOrigins,
	}
}

func (f List[M]) validateView(v *viewValidator)  { f.spec().validate(v) }
func (c Cards[M]) validateView(v *viewValidator) { c.spec().validate(v) }

func (f List[M]) slot() placed { return placed{view: f} }

func (f List[M]) lowerView(at ir.Pos) ir.Node { return f.spec().lower(at) }
func (c Cards[M]) slot() placed               { return placed{view: c} }

func (c Cards[M]) lowerView(at ir.Pos) ir.Node { return c.spec().lower(at) }

func (s itemsSpec[M]) validate(v *viewValidator) {
	validateHeadActions(v, s.what, s.head)
	v.claimViewID(s.what, s.id)
	if s.loader == nil {
		v.add(ErrMissing, "a "+s.what+" has no Loader", "Set Loader to a RowsLoader, which lists every item, a PagedLoader, or a FeedLoader: the first items are asked of it.")
	} else {
		s.loader.validateLoader(v, s.what+".Loader")
		if sortBy, filterBy, declared := s.loader.handles(); declared && len(sortBy)+len(filterBy) > 0 {
			v.add(ErrConflict, s.what+".Loader lists columns to sort or filter by", "A "+s.what+" has no columns to sort or filter: its PagedLoader is given a window and nothing else. Remove SortBy and FilterBy.")
		}
	}
	if s.headline == nil {
		v.add(ErrNil, s.what+".Headline is nil", "An item has a title: set Headline to an accessor for its text, such as a String.")
	} else {
		checkAccessor[M](v, s.headline, s.what+".Headline", accessorSite{where: s.what + ".Headline", headline: true}, map[string]bool{})
	}
	validateAccessors(v, s.meta, accessorSite{where: s.what + ".Meta"})
	if s.pageSize < 0 {
		v.add(ErrOutOfRange, s.what+".PageSize is negative", "Use a number of items, or leave it zero for the default of five.")
	}
	if s.badge != nil {
		if shape := s.badge.badge(); shape.load {
			checkAccessor[M](v, s.badge, s.what+".Badge", accessorSite{where: s.what + ".Badge"}, map[string]bool{})
			if shape.store {
				v.add(ErrConflict, s.what+".Badge has a Store", "An item only reads: remove Store.")
			}
		} else if shape.any {
			v.add(ErrMissing, s.what+".Badge has no Load", "Set Load to func(M) []V, or remove the Badge: one with no Load has none.")
		}
	}
	if s.open != nil {
		s.open.validateControl(v, s.what+".Open", slotClick)
		if s.open.posts() && s.key == nil {
			v.add(ErrConflict, s.what+".Open is an Action but there is no Key", "Set Key to return a stable identity for an item, such as its ID.")
		}
	}
	for i, o := range s.origins {
		if _, err := markdown.Origin(o); err != nil {
			v.addCause(ErrInvalid, err, fmt.Sprintf("%s.TrustedOrigins[%d], %q, is not an origin: %v", s.what, i, o, err),
				`Write it as "https://example.com", or "https://cdn.example.com:8443" for a port that is not 443.`)
		}
	}
	if len(s.origins) > 0 && s.image == nil {
		v.add(ErrConflict, s.what+" has TrustedOrigins and no Image", "Origins are trusted to serve pictures: set Image, or remove them.")
	}
	switch s.layout {
	case CardsGrid, CardsScroll:
	default:
		v.add(ErrInvalid, fmt.Sprintf("Cards.Layout is the unknown CardLayout(%d)", s.layout), "Use CardsGrid, which wraps, or CardsScroll, a row that scrolls.")
	}
}

// defaultItems is how many items a list shows when it does not say.
const defaultItems = 5

func (s itemsSpec[M]) lower(at ir.Pos) ir.Node {
	n := &ir.Items{
		At: at, Cards: s.cards, Scroll: s.scroll, ID: s.id, Title: s.title, Description: s.desc, PageSize: defaultItems,
		Headline: fieldOf[M](s.headline, "h"),
		Meta:     lowerAccessors(s.meta, "m"),
	}
	n.HeadActions = lowerHeadActions(at, s.head)
	if s.pageSize > 0 {
		n.PageSize = s.pageSize
	}
	n.Load = s.loader.lowerLoader(nil).load
	if s.open != nil {
		n.Click = s.open.lowerControl()
		if s.key != nil {
			n.Key = func(item any) string { return s.key(item.(M)) }
		}
	}
	if s.image != nil {
		f := head("i", "Image", ir.KindString)
		f.Get = func(m any) string { return s.image(m.(M)) }
		n.Image = &f
	}
	if s.badge != nil && s.badge.badge().load {
		f := fieldOf[M](s.badge, "b")
		n.Badge = &f
	}
	for _, o := range s.origins {
		if clean, err := markdown.Origin(o); err == nil && !slices.Contains(n.TrustedOrigins, clean) {
			n.TrustedOrigins = append(n.TrustedOrigins, clean)
		}
	}
	return n
}

// itemsViewID is the name of a list of items's view state when it has no title: what the address calls it.
func itemsViewID(n *ir.Items) string {
	if base := args.Slug(n.Title); base != "" {
		return base
	}
	if n.Cards {
		return "cards"
	}
	return "list"
}

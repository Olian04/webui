package webui

import (
	"fmt"
	"slices"

	"github.com/Olian04/webui/internal/args"
	"github.com/Olian04/webui/internal/ir"
	"github.com/Olian04/webui/internal/markdown"
)

// Cards is a panel of items of a model, each a card: a picture over a headline, a badge and a line of small facts, in a grid that wraps. It is for
// items that are looked at as much as read, such as videos, products or people.
//
// It shows one page of what its Loader gives it, a page of its Loader's PageSize cards (25 when that is left zero), with the footer that a table has: where the reader is, and Previous and Next. A page is a link to the same page of
// the app, so it works without script, which with script replaces the cards in place. Where the page is, is in the address as the panel's name and ".offset" (a CursorLoader's, ".after"), as
// a table keeps its page. Nothing is kept on the server. A headline and the picture lead to where the item is, with [Cards.Open], and a card has the buttons of [Cards.Actions].
//
// Its source is a [Loader], as a table's is: a [RowsLoader] suits items that are at hand, a [PagedLoader] pages by offset and says how many there are, and a [CursorLoader] pages by a
// cursor, which has no total and a footer to match. Cards are sorted and filtered by what they show, as a table is by its columns, and by the same rules: a [RowsLoader] sorts and filters by the headline, every fact and the badge, a [PagedLoader] by the accessors it lists in SortBy and FilterBy, and a [CursorLoader] sorts the page in hand and filters nothing. They are one popover in the panel's head, "Sort and filter", with a number beside it when filters are on.
type Cards[M any] struct {
	// Title is the panel's heading, and, when it has no ID, names the panel's view state in the address: "latest" for Cards titled "Latest", and "cards" when it has none.
	Title string

	// ID names the panel's view state in the address ("latest.offset"): the title in lower case with dashes when it is empty, so rewording the title moves every
	// address that has its state; set an ID to keep them where they are. It is lower-case letters, digits and single dashes, and no other panel of the page
	// has it (two panels of one Tabs may, as only one is on screen).
	ID string

	// Description is a description, shown in a popover from an information icon beside the title.
	Description string

	// HeadActions are buttons and links in the panel's head, at the right of its title, for the panel as a whole: an [Action] or a [Link] of [None], as in a
	// [Toolbar], and with the same Guard, Confirm and Role. They are not a menu: each is drawn, and an app that has more than a few has a Toolbar.
	HeadActions []ToolbarItem

	// Loader is where the items come from, in the order they are shown: a [RowsLoader] hands over every item and the library pages them, a [PagedLoader] is asked for the
	// window of the page on screen (its Offset and a Limit of its PageSize, and the sort and the filters of the accessors it lists in SortBy and FilterBy) and says how many there are if it can, and a [CursorLoader] for the page that starts at
	// the cursor. The loader is called on every request that needs the panel's items, and the library keeps nothing between requests: if asking is costly, cache it in your app.
	Loader Loader[M]

	// Headline is the item's title: an accessor for text, such as a [String]. It is required. It is text, and the address it leads to is Open's: a [URL],
	// whose text is the same on every row, is not a headline.
	Headline Accessor[M]

	// Open is what a click on an item's headline does: a [Link] to a page of the app, built from the item, an [Href] to an address, such as another site, or an
	// [Action] for what neither can do. A Link or an Href makes the headline a real anchor (an Href opens a tab of its own), and an item whose page refuses
	// the visitor is plain text. An Action is handed the item, and is a POST, so it cannot be opened in a tab and needs Key; an item that its Guard refuses is plain text too,
	// whichever error says so, and a Label, a Role and a Confirm are not drawn, there being no button. Left nil, no item leads anywhere.
	Open Control[M]

	// Actions render as a control per item, in a row at the foot of its card, as a table's do in a column of their own: an [Action] is a button that posts, and a [Link] or an
	// [Href] is a button that leads somewhere, such as an "Edit" that opens the item's page. Each needs a Label. An item for whom an action's Guard returns an error has no button
	// for it, and [Disabled] draws it disabled, with its message; an item whose Link leads to a page that refuses the visitor has none for it. They are the controls of
	// [Table.Actions], with the same rules, and an item has them as a row does.
	Actions []Control[M]

	// Key identifies an item, such as by its ID. It is required when Open or one of Actions is an Action, because a request names an item by identity and never by position, and is
	// asked of the items that Load returns, which are found again when the action is posted.
	Key func(M) string

	// Meta are the small facts under the headline, in order, separated by a dot: an item that has no value for one (an empty text) is shown without it.
	Meta []Accessor[M]

	// Image is the item's picture, when it has one: an [Image] whose Load reads the address, a path on this site, which the app serves, or an https address from one of
	// its TrustedOrigins. Any other address is not drawn, and the item has no picture, as one with none has not: never a broken one. It is decoration, with no text of its own, since
	// the headline names the item. Left as it is, no item has one.
	Image Image[M]

	// Badge is a [Select] drawn beside the headline, such as Live or the kind of an item. Left empty, no item has one.
	Badge SelectLike[M]
}

// ASSERT: Cards implements View
var _ View = Cards[struct{}]{}

// itemsSpec is the item model of a panel of items, validated and lowered in one place: what a Cards is, and what a later view of items would share.
type itemsSpec[M any] struct {
	what   string // "Cards"
	title  string
	id     string
	desc   string
	head   []ToolbarItem
	loader Loader[M]

	headline Accessor[M]
	open     Control[M]
	actions  []Control[M]
	key      func(M) string
	meta     []Accessor[M]
	image    Image[M]
	badge    SelectLike[M]

	// sequence is a feed, which is read in order, and steps are what an item of it holds: nil for none, and always nil for cards.
	sequence bool
	steps    stepsLike[M]
	time     Accessor[M]

	// body is the text under an item's head, and newestAtTop and daySeparators are how a feed is laid out; for a feed alone.
	body          Accessor[M]
	newestAtTop   bool
	daySeparators bool
	stepsOpen     bool
}

func (c Cards[M]) spec() itemsSpec[M] {
	return itemsSpec[M]{
		what: "Cards", title: c.Title, id: c.ID, desc: c.Description, head: c.HeadActions, loader: c.Loader,
		headline: c.Headline, open: c.Open, actions: c.Actions, key: c.Key, meta: c.Meta, image: c.Image, badge: c.Badge,
	}
}

func (c Cards[M]) validateView(v *viewValidator) { c.spec().validate(v) }

func (c Cards[M]) slot() placed { return placed{view: c} }

func (c Cards[M]) lowerView(at ir.Pos) ir.Node { return c.spec().lower(at) }

func (s itemsSpec[M]) validate(v *viewValidator) {
	validateHeadActions(v, s.what, s.head)
	v.claimViewID(s.what, s.id)
	if s.loader == nil {
		v.add(ErrMissing, "a "+s.what+" has no Loader", "Set Loader to a RowsLoader, which lists every item, a PagedLoader, or a CursorLoader: the first items are asked of it.")
	} else {
		s.loader.validateLoader(v, s.what+".Loader")
		if sortBy, filterBy, declared := s.loader.handles(); declared {
			validateHandled(v, s.what+".Loader.SortBy", "something that "+s.what+" shows", sortBy, s.queryable())
			validateHandled(v, s.what+".Loader.FilterBy", "something that "+s.what+" shows", filterBy, s.queryable())
		}
	}
	if s.headline == nil {
		v.add(ErrNil, s.what+".Headline is nil", "An item has a title: set Headline to an accessor for its text, such as a String.")
	} else {
		checkAccessor[M](v, s.headline, s.what+".Headline", accessorSite{where: s.what + ".Headline", headline: true}, map[string]bool{})
	}
	validateAccessors(v, s.meta, accessorSite{where: s.what + ".Meta"})
	// What the panel shows is named in the address by its ID, or by its label, for the sort and the filter, so the names must tell it apart.
	names := map[string]string{}
	for _, a := range s.queryable() {
		if name := keyOf(a); name != "" {
			if other, taken := names[name]; taken {
				v.add(ErrDuplicate, fmt.Sprintf("%s: the headline, facts and badge %q and %q have the same name, %q", s.what, other, a.label(), name),
					"Set ID on one of them (or reword a label): what is shown is named by its ID, or by its label in lower case.")
			}
			names[name] = a.label()
		}
	}
	validateBadge[M](v, s.what+".Badge", s.badge)
	if s.sequence && s.key == nil {
		v.add(ErrMissing, "a "+s.what+" has no Key", "Set Key to return a stable identity for an item, such as its ID: a feed is a sequence of things that stay the same ones.")
	}
	if s.time != nil {
		checkAccessor[M](v, s.time, s.what+".Time", accessorSite{where: s.what + ".Time"}, map[string]bool{})
	}
	if s.body != nil {
		switch s.body.(type) {
		case Markdown[M], String[M]:
			checkAccessor[M](v, s.body, s.what+".Body", accessorSite{where: s.what + ".Body"}, map[string]bool{})
		default:
			v.add(ErrInvalid, s.what+".Body is not a Markdown or a String", "A body is a block of text under the head: a Markdown, which is set as markup, or a String.")
		}
	}
	if s.daySeparators && (s.time == nil || s.time.lowerAccessor("w").Display != ir.DisplayTime) {
		v.add(ErrConflict, s.what+".DaySeparators needs a Time", "The day of an item is read from its Time: set Time to a Time or an OptionalTime, or remove DaySeparators.")
	}
	if s.steps != nil {
		s.steps.validateSteps(v, s.what)
	}
	posts := validateRowActions(v, s.what, s.actions)
	if s.open != nil {
		s.open.validateControl(v, s.what+".Open", slotClick)
		if s.open.posts() && s.key == nil {
			v.add(ErrConflict, s.what+".Open is an Action but there is no Key", "Set Key to return a stable identity for an item, such as its ID.")
		}
	}
	if posts && s.key == nil {
		v.add(ErrConflict, "a "+s.what+" declares actions but no Key", "Set Key to return a stable identity for an item, such as its ID.")
	}
	for i, o := range s.image.TrustedOrigins {
		if _, err := markdown.Origin(o); err != nil {
			v.addCause(ErrInvalid, err, fmt.Sprintf("%s.Image.TrustedOrigins[%d], %q, is not an origin: %v", s.what, i, o, err),
				`Write it as "https://example.com", or "https://cdn.example.com:8443" for a port that is not 443.`)
		}
	}
	if len(s.image.TrustedOrigins) > 0 && s.image.Load == nil {
		v.add(ErrConflict, s.what+".Image has TrustedOrigins and no Load", "Origins are trusted to serve pictures: set Load, or remove them.")
	}
}

// validateBadge checks a badge, an optional [Select] drawn beside a headline, at the place that at names. It only reads: an item has no Store.
func validateBadge[M any](v *viewValidator, at string, badge SelectLike[M]) {
	if badge == nil {
		return
	}
	if shape := badge.badge(); shape.load {
		checkAccessor[M](v, badge, at, accessorSite{where: at}, map[string]bool{})
		if shape.store {
			v.add(ErrConflict, at+" has a Store", "An item only reads: remove Store.")
		}
	} else if shape.any {
		v.add(ErrMissing, at+" has no Load", "Set Load to func(M) []V, or remove the Badge: one with no Load has none.")
	}
}

// queryable are the accessors that the panel shows and so can be sorted and filtered by: the headline, the facts and the badge, in the order they are drawn.
func (s itemsSpec[M]) queryable() []Accessor[M] {
	var out []Accessor[M]
	if s.headline != nil {
		out = append(out, s.headline)
	}
	for _, a := range s.meta {
		if a != nil {
			out = append(out, a)
		}
	}
	if s.badge != nil && s.badge.badge().load {
		out = append(out, s.badge)
	}
	return out
}

func (s itemsSpec[M]) lower(at ir.Pos) ir.Node {
	n := &ir.Items{At: at, ID: s.id, Title: s.title, Description: s.desc, Sequence: s.sequence}
	if s.steps != nil {
		n.Steps = s.steps.lowerSteps()
	}
	// What the panel shows is what it is sorted and filtered by, as a table is by its columns, and by the same rules: a loader that does the work itself says which,
	// and a loader that leaves it to the library gets every one.
	fields := make([]ir.Field, 0, len(s.meta)+2)
	fields = append(fields, fieldOf[M](s.headline, "h"))
	fields = append(fields, lowerAccessors(s.meta, "m")...)
	badged := s.badge != nil && s.badge.badge().load
	if badged {
		fields = append(fields, fieldOf[M](s.badge, "b"))
	}
	restrictToLoader(fields, s.loader)
	loading := s.loader.lowerLoader(fields)
	if loading.inMemory {
		// The library holds every item, so a select's choices are the values the items have.
		for i := range fields {
			fields[i].OpenSet = fields[i].Display == ir.DisplaySelect
		}
	}
	n.Headline, n.Meta = fields[0], fields[1:1+len(s.meta)]
	if badged {
		n.Badge = &fields[len(fields)-1]
	}
	n.HeadActions = lowerHeadActions(at, s.head)
	n.PageSize = loading.pageSize
	n.Load, n.Cursor = loading.load, loading.cursor
	if s.open != nil {
		n.Click = s.open.lowerControl()
	}
	n.Actions = lowerRowActions(s.actions)
	if s.key != nil {
		n.Key = func(item any) string { return s.key(item.(M)) }
	}
	if s.time != nil {
		f := fieldOf[M](s.time, "w")
		n.Time = &f
	}
	if s.body != nil {
		f := fieldOf[M](s.body, "bd")
		n.Body = &f
	}
	n.NewestAtTop, n.DaySeparators, n.StepsOpen = s.newestAtTop, s.daySeparators, s.stepsOpen
	if s.image.Load != nil {
		f := s.image.lowerAccessor("i")
		n.Image = &f
	}
	for _, o := range s.image.TrustedOrigins {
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
	if n.Sequence {
		return "feed"
	}
	return "cards"
}

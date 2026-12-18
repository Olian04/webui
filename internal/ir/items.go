package ir

import "context"

// Items is a panel that shows items of a model as cards, each a headline with a line of small facts beneath it, and a picture and a badge when it has
// them, in a grid that wraps. It shows one page of what its source gives, paged as a table is, and it only reads. It is the item model that a later view of items would
// share.
type Items struct {
	At Pos
	Headed

	// ID names this panel's view state in the address: "<ID>.offset" is where its page starts, or, for a Feed, "<ID>.after", "<ID>.row" and "<ID>.back" are the cursor
	// and the way back, as a table's are.
	ID string

	Title       string
	Description string

	// PageSize is how many items a page shows.
	PageSize int

	// Feed says the items come from a source that hands them out a page at a time by a cursor, as a table's Feed does.
	Feed bool

	// Load returns a page of items, in the order they are shown: the window of the Query's Offset and Limit, or, for a Feed, the page that starts at its After.
	// It has no sort and no filter.
	Load func(ctx context.Context, q Query) (Window, error)

	// Headline is the item's title. A DisplayLink headline is a link to elsewhere.
	Headline Field

	// Click is what a click on the item's headline does: lead to a page or an address, or run an Action, which is a POST to the page naming the item by Key.
	// nil means items do not lead anywhere.
	Click *Control

	// Key identifies an item for an Action; nil when the list declares none.
	Key func(item any) string

	// Meta are the small facts under the headline, in order.
	Meta []Field

	// Image is the address of the item's picture, as the field's Get returns it; nil for none. Badge is a select, drawn beside the headline.
	Image *Field
	Badge *Field

	// TrustedOrigins are the origins a picture may be fetched from besides this site, each as markdown.Origin writes it.
	TrustedOrigins []string
}

// Pos reports the node's position in the view tree.
func (i *Items) Pos() Pos { return i.At }

func (i *Items) Children() []Node { return nil }

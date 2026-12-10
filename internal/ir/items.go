package ir

import "context"

// Items is a panel that shows a list of items of a model, each as a headline with a line of small facts beneath it, and a picture and a badge when it has
// them: a list, which is a column of them, or cards, which are a grid or a row that scrolls. It shows the first of what its source gives and says there
// is more when there is, and it only reads.
type Items struct {
	At Pos
	Headed

	// ID names this panel's view state in the address: "<ID>.limit" is how many it shows.
	ID string

	// Cards says each item is a card, and Scroll that the cards are in a row that scrolls and not a grid that wraps.
	Cards, Scroll bool

	Title       string
	Description string

	// PageSize is how many items it shows at first, and how many more each Show more adds.
	PageSize int

	// Load returns the first items, in the order they are shown: the window of the Query's Offset and Limit, which is one more than is shown, to know whether there are more.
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

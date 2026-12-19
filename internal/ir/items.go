package ir

import (
	"context"
)

// Items is a panel that shows items of a model as cards, each a headline with a line of small facts beneath it, and a picture and a badge when it has
// them, in a grid that wraps. It shows one page of what its source gives, paged as a table is, and it leads or acts through Click and Actions. It is the item model that a later view of items would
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

	// Load returns a page of items, in the order they are shown: the window of the Query's Offset and Limit, or, for a Feed, the page that starts at its After. A Query
	// may also sort, and filter, by the fields that are Queryable and have not turned it off, as a table's does by its columns.
	Load func(ctx context.Context, q Query) (Window, error)

	// Headline is the item's title. A DisplayLink headline is a link to elsewhere.
	Headline Field

	// Click is what a click on the item's headline does: lead to a page or an address, or run an Action, which is a POST to the page naming the item by Key.
	// nil means items do not lead anywhere.
	Click *Control

	// Actions are the controls of each item, in a row at the foot of its card: a button that posts, or a link drawn as one, as a table's Actions are for each row. A POST names
	// the one it runs by its position here, and the item by Key.
	Actions []*Control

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

// Queryable are the fields that the panel can be sorted and filtered by, in the order they are drawn: the headline, the facts, and the badge. They are what an item shows, so
// they are what a query can ask of it, as a table's columns are.
func (i *Items) Queryable() []Field {
	out := make([]Field, 0, len(i.Meta)+2)
	out = append(out, i.Headline)
	out = append(out, i.Meta...)
	if i.Badge != nil {
		out = append(out, *i.Badge)
	}
	return out
}

// ReadsOptions is whether a select of it reads its choices from the application, so that [Items.Resolved] calls it.
func (i *Items) ReadsOptions() bool { return ReadsChoices(i.Queryable()) }

// Resolved is the panel with the choices of its fields read, for the request being answered: a copy when a field reads them, and the panel itself when none does.
func (i *Items) Resolved(ctx context.Context) (*Items, error) {
	fields := i.Queryable()
	resolved, err := ResolveChoices(ctx, fields)
	if err != nil {
		return nil, err
	}
	if len(resolved) == 0 || &resolved[0] == &fields[0] {
		return i, nil
	}
	out := *i
	out.Headline = resolved[0]
	out.Meta = append([]Field(nil), resolved[1:1+len(i.Meta)]...)
	if i.Badge != nil {
		b := resolved[len(resolved)-1]
		out.Badge = &b
	}
	return &out, nil
}

package runtime

import (
	"context"
	"strconv"

	"github.com/Olian04/webui/internal/args"
	"github.com/Olian04/webui/internal/ir"
)

// pageOf is the page that the address asks of a view that has a Loader: its window, and nothing of what is in it. A page of a view that the source pages by offset starts at
// the view's offset; a page of a cursor source has a cursor, and no offset. A table and a list of cards page the same way, so what the address says of a page is read here, once.
func pageOf(id string, size int, cursor bool, raw map[string]string) ir.Query {
	if cursor {
		// The first page has no cursor, and starts at row 1. Past it, which row the page starts at and the way back are what the address says; without them they are not known.
		q := ir.Query{Limit: size, Start: 1}
		if after := raw[args.ViewKey(id, "after")]; after != "" && len(after) <= maxCursor {
			q.After = after
			q.Start = 0
			if row, err := strconv.Atoi(raw[args.RowKey(id)]); err == nil && row > 0 {
				q.Start = row
			}
			q.Back = args.DecodeTrail(id, raw[args.BackKey(id)])
		}
		return q
	}
	q := ir.Query{Limit: size}
	if off, err := strconv.Atoi(raw[args.ViewKey(id, "offset")]); err == nil && off > 0 {
		q.Offset = off
	}
	return q
}

// maxCursor bounds a cursor source's cursor in the address. It is whatever the source made it,
// and comes back from the address, which is the visitor's to edit, so it is kept
// short; a longer one is a first page, as is one the source does not know.
const maxCursor = 2048

// nextCursor is the cursor of the page after a window of a cursor source, or "" when there is none. One too long for the address is no page, and is logged: the source made it, and the address
// has to carry it.
func (p *Program) nextCursor(ctx context.Context, page *ir.Page, next string) string {
	if len(next) > maxCursor {
		p.log.ErrorContext(ctx, "webui: a cursor source's cursor is too long for the address, so there is no next page", "page", page.PathTemplate, "length", len(next))
		return ""
	}
	return next
}

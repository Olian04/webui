package webui

import (
	"context"
	"fmt"
	"slices"

	"github.com/Olian04/webui/internal/ir"
	"github.com/Olian04/webui/internal/markdown"
)

// Document is a panel that shows one text of a model, set as markdown: headings,
// emphasis, lists, links, quotes and code, and the tables, task lists, strikethrough
// and bare links of GitHub's flavour. It is for text the application has, such as a
// runbook, release notes or a README, and it only reads: the accessor has no Store.
//
// The text is not trusted any more than any other text of the model. Raw HTML in it is
// never rendered, a link goes only to an http or https address, a mailto, or a path in the
// application and is otherwise left as its text. A path, such as /device/dev_1, is an
// address in the application whatever it is mounted at, so it is given the prefix of
// [App.Compile] and opens in the same tab; any other link opens in a tab of its own.
//
// An image is not drawn, since the page would refuse a picture from elsewhere and a
// picture is a way for a text to make the visitor's browser fetch from it: it is a link
// to the picture, named by its alt text. TrustedOrigins are the exception: a picture
// from one of them is drawn in the text.
//
// It needs no script. A fenced code block that names a language is coloured by the server, as the
// page is built (chroma, in the markup of the page), so it is coloured in the first paint, without script
// and in a program that has not imported the code editor. A block that names no language, or one that
// chroma has no lexer for, is plain text in a monospace block. Every block has its button that copies
// it, which only script shows. The colours are the editor's own, in both themes.
type Document[M any] struct {
	// Title is the panel's heading.
	Title string

	// Description is a description, shown in a popover from an information icon beside the
	// title.
	Description string

	// HeadActions are buttons and links in the panel's head, at the right of its title, for the panel as a whole: an [Action] or a [Link] of [NoArgs], as in a
	// [Toolbar], and with the same Guard, Confirm and Role. They are not a menu: each is drawn, and an app that has more than a few has a Toolbar.
	HeadActions []ToolbarItem

	// Load returns the model that holds the text.
	Load func(ctx context.Context) (M, Loaded)

	// Content is the markdown. Its Label names the text to a screen reader.
	Content String[M]

	// TrustedOrigins are the origins the author trusts to serve pictures for this text,
	// each written as https://host or https://host:port, with nothing after it: no path, no
	// user, no wildcard, and a host in ASCII. A picture in the text from one of them is drawn
	// where it is written, and the page, and only this page, lets the browser fetch from
	// them: the content security policy of a page with a Document that names origins has them
	// in its img-src, and no other page does. A picture from any other origin is a link.
	//
	// Trusting an origin is a decision that its owner may see who reads the text, and may
	// choose what it shows: name only the ones that serve what you control.
	TrustedOrigins []string
}

// ASSERT: Document implements View
var _ View = Document[struct{}]{}

func (m Document[M]) validateView(v *viewValidator) {
	validateHeadActions(v, "Document", m.HeadActions)
	needLoad(v, "a Document", m.Load != nil)
	validateAccessors(v, []Accessor[M]{m.Content}, accessorSite{where: "Document.Content", uniqueLbl: true})
	if m.Content.Store != nil {
		v.add(ErrConflict, "a Document has a Store", "A Document only reads: remove Store, or use an Editor to change the text.")
	}
	for i, o := range m.TrustedOrigins {
		if _, err := markdown.Origin(o); err != nil {
			v.addCause(ErrInvalid, err, fmt.Sprintf("Document.TrustedOrigins[%d], %q, is not an origin: %v", i, o, err),
				`Write it as "https://example.com", or "https://cdn.example.com:8443" for a port that is not 443.`)
		}
	}
}

// origins are the trusted origins as the renderer and the content security policy take
// them: each in its one written form, once.
func (m Document[M]) origins() []string {
	var out []string
	for _, o := range m.TrustedOrigins {
		if n, err := markdown.Origin(o); err == nil && !slices.Contains(out, n) {
			out = append(out, n)
		}
	}
	return out
}

func (m Document[M]) slot() placed { return placed{view: m} }

func (m Document[M]) lowerView(at ir.Pos) ir.Node {
	n := &ir.Document{
		At: at, Title: m.Title, Description: m.Description,
		Load:    eraseLoad(m.Load),
		Content: fieldOf[M](m.Content, "m"),

		TrustedOrigins: m.origins(),
	}
	n.HeadActions = lowerHeadActions(at, m.HeadActions)
	return n
}

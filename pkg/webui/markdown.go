package webui

import (
	"fmt"
	"slices"

	"github.com/Olian04/webui/internal/ir"
	"github.com/Olian04/webui/internal/markdown"
)

// Markdown projects a string field of M that is markdown, and shows it set as text: headings, emphasis, lists, links, quotes and code, and the tables, task lists, strikethrough and bare
// links of GitHub's flavour, as a [Document] does for the text of a whole panel. It is a field's text where a field is read: in a [Form], as a block, so it needs no input and only reads; and it is the Content of a [Document], the panel that is only this text.
// It is the accessor for a text that a person wrote with a little structure, such as a description, a note or a changelog, that a [String] would show as one run of characters.
//
// It has the rules of a [Document]'s text, since it is held to what any other text of the model is. Raw HTML is never rendered; a link goes only to an http or https address, a mailto, or
// a path in the application, which is given the prefix of [App.Compile]; an image is not drawn but is a link to the picture, named by its alt text, unless its origin is one of
// TrustedOrigins, which are the only place the origins of a picture are named. The content security policy of a page with a field that names origins has them in its img-src, and no other page does. A fenced code
// block that names a language is coloured by the server, with a button that copies it.
//
// It only reads: there is no Store, and a text that has to be edited is an [Editor]. It is text everywhere else: in a column of a [Table] it is the text as the author wrote it, cut to its
// first lines as a [String] with Multiline is, and it sorts, filters, searches and is written to a file as that text, never as markup. It is a block, so it is refused where a line is
// shown: a headline, the facts and badge of [Cards], a toolbar, and the text of an [Editor] or a [Diff].
type Markdown[M any] struct {
	// Label is the field's label, and the column header. In a table it also names the column in the address.
	Label string

	// ID is the column's identity, which outlives its label: wherever the column has to be named apart from its text (a saved link to the table sorted or filtered by it, and what a
	// source is asked about it) the ID names it, and the label in lower case with dashes does when there is none. It is lower-case letters, digits and single dashes, and no other column of
	// the table has it. It does nothing outside a table.
	ID string

	// Load reads the markdown from the model. An empty string is shown as a dash.
	Load func(M) string

	// TrustedOrigins are the origins the author trusts to serve pictures for this text, each written as https://host or https://host:port, with nothing after it: no path, no user, no
	// wildcard, and a host in ASCII. A picture in the text from one of them is drawn where it is written, and the page, and only this page, lets the browser fetch from them. A picture from
	// any other origin is a link. Trusting an origin is a decision that its owner may see who reads the text, and may choose what it shows: name only the ones that serve what you control.
	TrustedOrigins []string

	// Help is a line or two that tells the visitor what the field is for, in the popover beside the label where there is one. It is text, not markup.
	Help string
}

func (a Markdown[M]) label() string { return a.Label }

func (a Markdown[M]) meta() accessorMeta { return accessorMeta{Help: a.Help, ID: a.ID} }

// ASSERT: Markdown implements Accessor
var _ Accessor[struct{}] = Markdown[struct{}]{}

// markdownSites are the places that read a field as a block: a form, and a column of a table, which shows the text.
var markdownSites = []string{"Form.Fields", "Table.Columns", "Document.Content", "Feed.Body", "Feed.StepDetail"}

func (a Markdown[M]) validateAccessor(v *viewValidator, at string, site accessorSite, seen map[string]bool) {
	if !slices.Contains(markdownSites, site.where) {
		v.add(ErrMisplaced, at+" is a Markdown", "A Markdown is a block of text, for a field of a Form, a column of a Table, the Content of a Document, or the Body and StepDetail of a Feed. A headline, a fact or a badge is one line: use a String.")
		return
	}
	validateValue(v, at, site, seen, a.Label, a.Load == nil, "func(M) string, returning the markdown")
	for i, o := range a.TrustedOrigins {
		if _, err := markdown.Origin(o); err != nil {
			v.addCause(ErrInvalid, err, fmt.Sprintf("%s.TrustedOrigins[%d], %q, is not an origin: %v", at, i, o, err),
				`Write it as "https://example.com", or "https://cdn.example.com:8443" for a port that is not 443.`)
		}
	}
}

// origins are the trusted origins as the renderer and the content security policy take them: each in its one written form, once.
func (a Markdown[M]) origins() []string {
	var out []string
	for _, o := range a.TrustedOrigins {
		if n, err := markdown.Origin(o); err == nil && !slices.Contains(out, n) {
			out = append(out, n)
		}
	}
	return out
}

func (a Markdown[M]) lowerAccessor(name string) ir.Field {
	f := head(name, a.Label, ir.KindString)
	f.Display = ir.DisplayMarkdown
	f.Multiline = true // a table cell shows the text, cut to its first lines
	f.Origins = a.origins()
	f.Get = func(m any) string { return a.Load(m.(M)) }
	return f
}

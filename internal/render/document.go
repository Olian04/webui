package render

import (
	"github.com/Olian04/webui/internal/ir"
	"github.com/Olian04/webui/internal/markdown"
	c "github.com/Olian04/webui/internal/render/templates/components"
)

// LoadedDocument is a document panel with its model loaded. The runtime fills it.
type LoadedDocument struct {
	Node *ir.Document

	// Result is the rendered text.
	Result markdown.Result

	Failed bool // Load failed: the panel says so, the page stands

	// Retry is where a failed panel leads on to try again: the address of the page.
	Retry string

	// Refusal is what the Load said the visitor may be told, when it was a refusal and not a failure.
	Refusal *ir.Refusal
}

// LoadedDocument renders the text of a document panel. A link in it to a path in the app is
// given the prefix the app is mounted at.
func (r *Renderer) LoadedDocument(n *ir.Document, source string) LoadedDocument {
	return LoadedDocument{Node: n, Result: markdown.Render(source, markdown.Options{
		Prefix: r.prefix, TrustedOrigins: n.TrustedOrigins,
		CopyIcon: r.icons.Markup(c.IconProps{Name: c.IconCopy}), CopiedIcon: r.icons.Markup(c.IconProps{Name: c.IconCopied}),
	})}
}

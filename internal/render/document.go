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
	return LoadedDocument{Node: n, Result: markdown.Render(source, r.markdownOptions(n.Content.Origins))}
}

// markdownHTML is the text of a DisplayMarkdown field set as markup, which markdown leaves nothing in that could run.
func (r *Renderer) markdownHTML(f ir.Field, text string) string {
	return markdown.Render(text, r.markdownOptions(f.Origins)).HTML
}

// markdownOptions is what a text is rendered against in this application: its mount prefix for a link to a path in it, the buttons of a code block, and the origins that may serve a picture.
func (r *Renderer) markdownOptions(origins []string) markdown.Options {
	return markdown.Options{
		Prefix: r.prefix, TrustedOrigins: origins,
		CopyIcon: r.icons.Markup(c.IconProps{Name: c.IconCopy}), CopiedIcon: r.icons.Markup(c.IconProps{Name: c.IconCopied}),
	}
}

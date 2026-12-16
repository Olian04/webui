package webui

import (
	"github.com/Olian04/webui/internal/langs"
	"github.com/Olian04/webui/pkg/lang"
)

// editorID is the id that the code editor knows the language by, which is "plaintext" for the zero value. A language with none is refused by validateLanguage before this is asked.
func editorID(l lang.Language) string {
	id, _ := langs.MonacoID(l)
	return id
}

// editorService is the language service that covers a language, or "". There are four, each
// an optional package of its own under pkg/codeeditor, because each carries a worker of
// up to several megabytes: JSON, CSS (with SCSS and Less), HTML (with Handlebars and
// Razor), and TypeScript (with JavaScript). Every other language is highlighted only.
func editorService(l lang.Language) string {
	switch l {
	case lang.JSON:
		return "json"
	case lang.CSS, lang.SCSS, lang.Less:
		return "css"
	case lang.HTML, lang.Handlebars, lang.Razor:
		return "html"
	case lang.TypeScript, lang.JavaScript:
		return "ts"
	}
	return ""
}

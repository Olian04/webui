// Package langs is what each highlighter calls a [lang.Language]: the id of Monaco's language for the code editor, and the name of chroma's lexer for the server. They are tables
// that internal/langs/gen writes, so a language that one of them lacks is a language with no name there, and is refused where that highlighter is asked for it.
package langs

import "github.com/Olian04/webui/pkg/lang"

// MonacoID is the id of the editor's language, and whether the editor highlights the language.
func MonacoID(l lang.Language) (string, bool) {
	if !l.Valid() || monaco[l] == "" {
		return "", false
	}
	return monaco[l], true
}

// ChromaName is the name of the server's lexer for the language, and whether the server colours it.
func ChromaName(l lang.Language) (string, bool) {
	if !l.Valid() || chroma[l] == "" {
		return "", false
	}
	return chroma[l], true
}

// Approximated is whether the editor highlights the language with a relative's grammar (Terraform with HCL's), because Monaco has none of its own. Its colours are right for most of
// what is written in it, and not for what the relative lacks.
func Approximated(l lang.Language) bool {
	return l.Valid() && approximated[l]
}

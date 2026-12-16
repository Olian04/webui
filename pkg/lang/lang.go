// Package lang names the languages of code that the library can show: a constant for each (lang.Go, lang.JSON, lang.YAML, lang.TOML...) and a way to find one by the name it goes
// by in a fence or a configuration file, [ByName]. A [Language] is what an [github.com/Olian04/webui/pkg/webui.Editor], a Diff and a Code take as the language of their text.
//
// There are two highlighters, and a language is the union of what they know: the code editor (Monaco) colours an Editor or a Diff in the browser, and the server (chroma) colours a
// Markdown code block and a Code on the page it sends. Most languages are in both; some are in only one, and one that the highlighter of its use lacks is refused when the app is
// compiled, with the name of the field. A Language is an integer, so that a name is not a string that can be misspelt, and so that what it is called by each highlighter is a
// table and not a convention: the integers are assigned when the package is generated, and change when a highlighter is upgraded, so a program names a language by its constant,
// or by [Language.String] and [ByName], and does not store the integer. The zero value is plain text.
//
// The editor highlights a few languages that Monaco lacks with grammars of this repository's own (TOML, diff, Makefile, nginx, HTTP, TeX, Haskell), and a few of chroma's with a close relative's
// grammar (Terraform as HCL, Vue as HTML); see the design decisions for which.
//
// ByName is a generated switch that costs a program nothing until it calls it, as the lookup of an icon by name does.
package lang

import "strconv"

// Language is a language of code. The zero value is plain text.
type Language uint16

// String is the language's canonical name, which [ByName] finds again, and which is Monaco's own id for a language that the editor highlights.
func (l Language) String() string {
	if int(l) < count {
		return names[l]
	}
	return "Language(" + strconv.Itoa(int(l)) + ")"
}

// Valid is whether the language is one of the constants of this package, and not a number that was made into a Language.
func (l Language) Valid() bool { return int(l) < count }

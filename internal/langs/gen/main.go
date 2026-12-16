// Command gen writes pkg/lang and the tables of internal/langs: a language for each one that Monaco highlights, and for each one that chroma has a lexer for, joined where they
// are the same language. Run it with `make generate`. Monaco's languages are in monaco.json, which tools/monaco/build.mjs writes from the pinned package; chroma's are the
// lexers of the module the library is built against.
//
// A language is Monaco's when Monaco knows it, and then its constant, canonical name and Monaco id are Monaco's. A language only chroma has is named by chroma. The names that
// ByName finds are the canonical name, and every alias of either, in lower case. A name that two languages claim is kept by the one that has it as a name of higher rank
// (a canonical name, then a name of the language's own in either, then an alias), and a claim of the same rank by two is an error that says which two: the answer is an entry
// of the tables below.
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"go/format"
	"os"
	"path/filepath"
	"runtime/debug"
	"sort"
	"strconv"
	"strings"
	"unicode"

	"github.com/alecthomas/chroma/v2/lexers"
)

// constNames is the constant of a Monaco language whose id is not its constant in the way pascal makes it, which is the name it has always had in package lang.
var constNames = map[string]string{
	"plaintext": "PlainText", "cpp": "CPP", "csharp": "CSharp", "fsharp": "FSharp", "qsharp": "QSharp", "objective-c": "ObjectiveC",
	"sql": "SQL", "json": "JSON", "yaml": "YAML", "html": "HTML", "css": "CSS", "scss": "SCSS", "xml": "XML", "php": "PHP", "hcl": "HCL", "mdx": "MDX",
	"ini": "INI", "csp": "CSP", "ecl": "ECL", "pgsql": "PostgreSQL", "mysql": "MySQL", "msdax": "MSDAX", "st": "StructuredText", "sb": "SmallBasic",
	"pla": "PLA", "vb": "VisualBasic", "wgsl": "WGSL", "azcli": "AzureCLI", "bat": "Batch", "systemverilog": "SystemVerilog", "graphql": "GraphQL",
	"restructuredtext": "ReStructuredText", "powerquery": "PowerQuery", "powershell": "PowerShell", "javascript": "JavaScript",
	"coffeescript": "CoffeeScript", "typescript": "TypeScript", "typespec": "TypeSpec", "protobuf": "Protobuf", "freemarker2": "Freemarker", "postiats": "ATS", "m3": "Modula3",
	"cameligo": "CameLIGO", "pascaligo": "PascaLIGO", "lexon": "Lexon", "redis": "Redis", "redshift": "Redshift", "sophia": "Sophia",
	"toml": "TOML", "http": "HTTP", "tex": "TeX",
}

// chromaOf is the lexer of a Monaco language whose id, or one of whose names, is not the name of its lexer: chroma's name for it.
var chromaOf = map[string]string{
	"csharp": "C#", "cpp": "C++", "bat": "Batchfile", "dockerfile": "Docker", "shell": "Bash", "pgsql": "PostgreSQL SQL dialect",
	"protobuf": "Protocol Buffer", "vb": "VB.net", "pascal": "ObjectPascal", "msdax": "Dax", "wgsl": "WebGPU Shading Language",
	"restructuredtext": "reStructuredText", "objective-c": "Objective-C",
	"nginx": "Nginx configuration file",
}

// notChromas are the Monaco languages that look like a chroma lexer by an alias and are not it: Monaco's st is IEC structured text, and not Smalltalk.
var notChromas = map[string]bool{"st": true}

// noConstant are the chroma lexers that get no Language: esoteric, toy, vendor- or game-specific languages, which an app will not put in a column or an editor, and for which a constant would be a
// public symbol and a row in every name table. A Markdown fence that names one is still coloured, by chroma's own names (internal/markdown). Adding a name here is cheap and removing one is a
// breaking change, so it is a short list of languages that nobody is expected to miss.
var noConstant = map[string]bool{
	"Brainfuck": true, "HolyC": true, "Snobol": true, "MorrowindScript": true, "Lateralus": true, "lox": true, "Ring": true, "Turing": true, "Whiley": true, "WDTE": true,
	"Newspeak": true, "Natural": true, "RPGLE": true, "OnesEnterprise": true, "microcad": true, "Plutus Core": true, "Spade": true, "stas": true, "ucode": true, "Tal": true,
	"HLB": true, "Jungle": true, "Kakoune": true, "MCFunction": true, "SNBT": true, "TradingView": true, "MonkeyC": true, "SourcePawn": true, "Igor": true, "Io": true,
	"Pony": true, "PSL": true, "Hexdump": true, "Z80 Assembly": true, "NDISASM": true, "VHS": true, "Markless": true, "Gemtext": true, "Zed": true, "Ragel": true,
	"Promela": true, "OpenSCAD": true, "POVRay": true, "LilyPond": true, "MiniZinc": true, "AMPL": true, "Alloy": true, "Rexx": true, "QBasic": true, "BlitzBasic": true,
	"AutoIt": true, "AutoHotkey": true, "ChaiScript": true, "CFEngine3": true, "cfstatement": true, "Termcap": true, "Terminfo": true, "TypoScript": true,
	"TypoScriptCssData": true, "TypoScriptHtmlData": true, "Dylan": true, "Forth": true, "Factor": true, "APL": true, "BQN": true, "J": true,
}

// editedAs is the Monaco language that an editor highlights a chroma-only language with: a close relative, whose grammar is right for the syntax the two share and wrong for what only the
// language has (a keyword that only one has is not coloured). It is a table, and not a rule, so that each approximation is somebody's decision and is listed in the docs, and each line says why
// the relative is close and what it will miss. The target must be a language that the editor registers. An approximation is highlighted as its relative and is given none of its language
// service, which pkg/webui chooses by the constant of the language and not by the id. The generated tables carry a comment at each one.
var editedAs = map[string]string{
	// Configuration in the shape of INI: sections and key = value. Terraform is HCL's own dialect (blocks and expressions are shared; the interpolation syntax is not new).
	"Terraform": "hcl",
	"SYSTEMD":   "ini", "Desktop file": "ini", "properties": "ini", "PacmanConf": "ini", "Xorg": "ini", "PkgConfig": "ini", "ISCdhcpd": "ini", "Gemfile.lock": "ini",
	// Python and its dialects; what only the dialect has (Cython's cdef, GDScript's signal) is plain.
	"Python 2": "python", "Cython": "python", "GDScript": "python", "GDScript3": "python", "Mojo": "python",
	// HTML with a template language inside it: the markup is coloured, the template's tags and expressions are plain text.
	"vue": "html", "Svelte": "html", "Angular2": "html", "ERB": "html", "Django/Jinja": "html", "Go HTML Template": "html", "PHTML": "html", "Smarty": "html",
	"Mako": "html", "Cheetah": "html", "Mason": "html", "Myghty": "html", "Genshi HTML": "html",
	"YAML+Jinja": "yaml", "DTD": "xml",
	// Shells: the Bourne family's grammar, so fish's and tcsh's own control words (set, end, foreach) are plain.
	"Bash Session": "shell", "Fish": "shell", "Tcsh": "shell",
	// SQL with procedural or dialect parts: the statements are coloured, the dialect's own extensions are not.
	"PL/pgSQL": "pgsql", "Transact-SQL": "sql", "Cassandra CQL": "sql", "Materialize SQL dialect": "sql",
	// Scripting languages with a C or JavaScript-like surface; typed as TypeScript is the nearest, and the editor's TypeScript service is not given to them.
	"ActionScript": "typescript", "ActionScript 3": "typescript", "Haxe": "typescript",
	// Java-like and C#-like languages.
	"Groovy": "java", "Ceylon": "java", "Vala": "csharp",
	// The ML family, with F# as the nearest the editor has.
	"OCaml": "fsharp", "ReasonML": "fsharp", "Standard ML": "fsharp",
	// Haskell-like: the layout, the type signatures and the comments are shared.
	"Elm": "haskell", "Idris": "haskell", "Agda": "haskell", "Lean4": "haskell",
	// The Lisps, as Scheme.
	"Common Lisp": "scheme", "EmacsLisp": "scheme", "Racket": "scheme", "Janet": "scheme", "Fennel": "scheme", "Hy": "scheme",
	"Modula-2": "pascal", "Sass": "scss",
	// Interface definition languages with protobuf's shape.
	"Thrift": "proto", "Cap'n Proto": "proto", "Protocol Buffer Text Format": "proto",
	// Shader and systems languages with a C++ surface.
	"GLSL": "cpp", "HLSL": "cpp", "Metal": "cpp", "Arduino": "cpp", "Beef": "cpp", "C3": "cpp",
	// Server configuration in nginx's shape: directives, blocks and values.
	"ApacheConf": "nginx", "SquidConf": "nginx", "Lighttpd configuration file": "nginx", "Caddyfile": "nginx", "Caddyfile Directives": "nginx",
}

// servedAs is the chroma lexer that the server colours a Monaco-only language with, as editedAs is for the other side, for the same reasons: a close relative, right for what they share.
// A Monaco-only language that is not here has no honest relative, and is refused where the server is asked for it.
var servedAs = map[string]string{
	"apex": "Java", "azcli": "Bash", "cameligo": "OCaml", "freemarker2": "HTML", "less": "CSS", "liquid": "Django/Jinja", "m3": "Modula-2", "mdx": "markdown", "mips": "GAS",
	"pascaligo": "ObjectPascal", "postiats": "OCaml", "pug": "HTML", "qsharp": "C#", "razor": "HTML", "redshift": "PostgreSQL SQL dialect", "sb": "VB.net", "st": "ObjectPascal",
	"typespec": "TypeScript",
}

// errGen is what every error of the generator is.
var errGen = errors.New("langs")

type language struct {
	Const, Name    string // the constant, and the canonical name
	Monaco, Chroma string // Monaco's id and chroma's name, "" when the highlighter has none
	EditorApprox   bool   // Monaco is the id of a relative's grammar, from editedAs
	ServerApprox   bool   // Chroma is the name of a relative's lexer, from servedAs
	names          []ranked
}

type ranked struct {
	name string
	rank int
}

const (
	rankCanonical = iota
	rankOwn
	rankAlias
)

func main() {
	root := flag.String("root", ".", "the repository")
	check := flag.Bool("check", false, "say whether the files are current, and write none")
	flag.Parse()
	files, err := generate(filepath.Join(*root, "internal/langs/gen/monaco.json"))
	if err != nil {
		fmt.Fprintln(os.Stderr, "langs:", err)
		os.Exit(1)
	}
	for name, content := range files {
		path := filepath.Join(*root, name)
		if *check {
			if have, _ := os.ReadFile(path); !bytes.Equal(have, content) { //nolint:gosec // G304: a name of the table above
				fmt.Fprintln(os.Stderr, "langs:", name, "is out of date; run make generate")
				os.Exit(1)
			}
			continue
		}
		if err := os.WriteFile(path, content, 0o644); err != nil { //nolint:gosec // G306: source files of the repository
			fmt.Fprintln(os.Stderr, "langs:", err)
			os.Exit(1)
		}
	}
}

type monacoFile struct {
	Version   string `json:"version"`
	Languages []struct {
		ID      string   `json:"id"`
		Aliases []string `json:"aliases"`
	} `json:"languages"`
}

// generate is the content of each file, by its path from the root.
func generate(monacoPath string) (map[string][]byte, error) {
	raw, err := os.ReadFile(monacoPath) //nolint:gosec // G304: the generator's own input
	if err != nil {
		return nil, err
	}
	var mf monacoFile
	if err := json.Unmarshal(raw, &mf); err != nil {
		return nil, err
	}

	type lexer struct {
		name    string
		aliases []string
		used    bool
	}
	var chroma []*lexer
	for _, l := range lexers.GlobalLexerRegistry.Lexers {
		c := l.Config()
		chroma = append(chroma, &lexer{name: c.Name, aliases: c.Aliases})
	}
	sort.Slice(chroma, func(i, j int) bool { return chroma[i].name < chroma[j].name })
	byName := map[string]*lexer{}
	for _, l := range chroma {
		byName[l.name] = l
	}

	monacoIDs := map[string]bool{}
	for _, m := range mf.Languages {
		monacoIDs[m.ID] = true
	}
	var langs []*language
	claim := func(l *language, c *lexer) error {
		if c.used {
			return fmt.Errorf("%w: chroma's %q is the lexer of two Monaco languages, one of them %q", errGen, c.name, l.Monaco)
		}
		c.used = true
		l.Chroma = c.name
		return nil
	}
	for _, m := range mf.Languages {
		l := &language{Monaco: m.ID, Name: m.ID, Const: constName(m.ID)}
		for _, a := range m.Aliases {
			l.add(a, rankOwn)
		}
		var found *lexer
		for _, c := range chroma { // the lexer that is called what the language is
			if strings.ToLower(c.name) == m.ID {
				found = c
			}
		}
		if want, ok := chromaOf[m.ID]; ok && want != "" {
			if found = byName[want]; found == nil {
				return nil, fmt.Errorf("%w: chromaOf says the lexer of %q is %q, and chroma has none", errGen, m.ID, want)
			}
		}
		if found == nil && !notChromas[m.ID] { // the lexer that has one of the language's names as its name
			for _, c := range chroma {
				for _, a := range m.Aliases {
					if !c.used && strings.EqualFold(c.name, a) {
						found = c
					}
				}
			}
		}
		if found == nil && !notChromas[m.ID] { // the one lexer that has the id as an alias
			var hits []*lexer
			for _, c := range chroma {
				for _, a := range c.aliases {
					if strings.ToLower(a) == m.ID && !c.used {
						hits = append(hits, c)
						break
					}
				}
			}
			switch len(hits) {
			case 1:
				found = hits[0]
			case 0:
			default:
				return nil, fmt.Errorf("%w: Monaco's %q is an alias of %d chroma lexers; name the one in chromaOf", errGen, m.ID, len(hits))
			}
		}
		if found != nil {
			if err := claim(l, found); err != nil {
				return nil, err
			}
		} else if to, ok := servedAs[m.ID]; ok {
			if byName[to] == nil {
				return nil, fmt.Errorf("%w: servedAs says %q is coloured as %q, and chroma has no such lexer", errGen, m.ID, to)
			}
			l.Chroma, l.ServerApprox = to, true
		}
		langs = append(langs, l)
	}
	for id := range servedAs {
		if !monacoIDs[id] {
			return nil, fmt.Errorf("%w: servedAs names %q, and Monaco has no such language", errGen, id)
		}
	}
	for name := range noConstant {
		switch c := byName[name]; {
		case c == nil:
			return nil, fmt.Errorf("%w: noConstant names %q, and chroma has no such lexer", errGen, name)
		case c.used:
			return nil, fmt.Errorf("%w: noConstant names %q, which is the lexer of a Monaco language", errGen, name)
		case editedAs[name] != "":
			return nil, fmt.Errorf("%w: %q is in both noConstant and editedAs", errGen, name)
		}
	}
	for _, c := range chroma {
		if c.used || noConstant[c.name] {
			continue
		}
		l := &language{Chroma: c.name, Const: pascal(c.name), Name: canonical(c.name, c.aliases)}
		if id, ok := editedAs[c.name]; ok {
			if !monacoIDs[id] {
				return nil, fmt.Errorf("%w: editedAs says %q is edited as %q, and Monaco has no such language", errGen, c.name, id)
			}
			l.Monaco, l.EditorApprox = id, true
		}
		langs = append(langs, l)
	}
	for name := range editedAs {
		if c := byName[name]; c == nil || c.used {
			return nil, fmt.Errorf("%w: editedAs names %q, which is not a chroma-only lexer", errGen, name)
		}
	}
	// What each is called, besides its canonical name: the names of chroma's lexer for it.
	for _, l := range langs {
		l.add(l.Name, rankCanonical)
		if l.Chroma != "" && !l.ServerApprox { // a relative's names are the relative's
			c := byName[l.Chroma]
			l.add(c.name, rankOwn)
			for _, a := range c.aliases {
				l.add(a, rankAlias)
			}
		}
	}

	// PlainText is the zero value; the rest are in the order of their constants.
	sort.Slice(langs, func(i, j int) bool {
		if (langs[i].Monaco == "plaintext") != (langs[j].Monaco == "plaintext") {
			return langs[i].Monaco == "plaintext"
		}
		return langs[i].Const < langs[j].Const
	})
	seen := map[string]string{}
	for _, l := range langs {
		if other, ok := seen[l.Const]; ok {
			return nil, fmt.Errorf("%w: the constant %s is both %q and %q; name one in constNames", errGen, l.Const, other, l.Name)
		}
		seen[l.Const] = l.Name
	}
	owner, err := owners(langs)
	if err != nil {
		return nil, err
	}

	version := "unknown"
	if info, ok := debug.ReadBuildInfo(); ok {
		for _, d := range info.Deps {
			if d.Path == "github.com/alecthomas/chroma/v2" {
				version = d.Version
			}
		}
	}
	head := fmt.Sprintf("// Code generated by internal/langs/gen from monaco-editor %s and chroma %s; DO NOT EDIT.\n\n", mf.Version, version)

	var lang bytes.Buffer
	lang.WriteString(head + "package lang\n\nimport \"strings\"\n\n")
	lang.WriteString("// The languages: every one that the code editor highlights, and every one that the server can colour. A language that one of them lacks is refused where it is asked of that one,\n// when the app is compiled.\nconst (\n")
	for i, l := range langs {
		if i == 0 {
			fmt.Fprintf(&lang, "\t%s Language = iota\n", l.Const)
			continue
		}
		fmt.Fprintf(&lang, "\t%s%s\n", l.Const, l.note())
	}
	lang.WriteString(")\n\n// count is the number of languages.\nconst count = " + strconv.Itoa(len(langs)) + "\n\n")
	lang.WriteString("// names is the canonical name of each language, by the language.\nvar names = [count]string{\n")
	for _, l := range langs {
		fmt.Fprintf(&lang, "\t%s: %s,\n", l.Const, strconv.Quote(l.Name))
	}
	lang.WriteString("}\n\n")
	lang.WriteString("// ByName is the language with the name, ignoring case, and whether there is one. A name is a language's canonical name (what String gives), or an alias that it goes by in a\n// fence or a configuration file (\"golang\", \"js\", \"yml\", \"sh\"). It returns no language for a name that has none, and never a substitute, since a typo in a configuration should\n// be found. See the package documentation for what calling it costs.\nfunc ByName(name string) (Language, bool) {\n\tswitch strings.ToLower(name) {\n")
	var keys []string
	for k := range owner {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		fmt.Fprintf(&lang, "\tcase %s:\n\t\treturn %s, true\n", strconv.Quote(k), owner[k].Const)
	}
	lang.WriteString("\t}\n\treturn 0, false\n}\n")

	var tables bytes.Buffer
	tables.WriteString(head + "package langs\n\nimport \"github.com/Olian04/webui/pkg/lang\"\n\n")
	fmt.Fprintf(&tables, "// count is the number of languages there are.\nconst count = %d\n\n", len(langs))
	for _, t := range []struct{ name, doc string }{{"monaco", "Monaco's id for each language, by the language, and \"\" for one that Monaco does not highlight"}, {"chroma", "the name of chroma's lexer for each language, by the language, and \"\" for one that chroma has none for"}} {
		fmt.Fprintf(&tables, "// %s is %s.\nvar %s = [count]string{\n", t.name, t.doc, t.name)
		for _, l := range langs {
			v, approx, as := l.Monaco, l.EditorApprox, "edited"
			if t.name == "chroma" {
				v, approx, as = l.Chroma, l.ServerApprox, "coloured"
			}
			if v == "" {
				continue
			}
			note := ""
			if approx {
				note = fmt.Sprintf(" // an approximation: %s is %s as %s", l.Name, as, v)
			}
			fmt.Fprintf(&tables, "\tlang.%s: %s,%s\n", l.Const, strconv.Quote(v), note)
		}
		tables.WriteString("}\n\n")
	}

	for _, t := range []struct{ name, doc string }{{"editorApproximated", "the languages that the editor highlights with a relative's grammar, and not their own"}, {"serverApproximated", "the languages that the server colours with a relative's lexer, and not their own"}} {
		fmt.Fprintf(&tables, "// %s is %s.\nvar %s = [count]bool{\n", t.name, t.doc, t.name)
		for _, l := range langs {
			if (t.name == "editorApproximated" && l.EditorApprox) || (t.name == "serverApproximated" && l.ServerApprox) {
				fmt.Fprintf(&tables, "\tlang.%s: true,\n", l.Const)
			}
		}
		tables.WriteString("}\n\n")
	}

	out := map[string][]byte{}
	for name, src := range map[string][]byte{"pkg/lang/lang_gen.go": lang.Bytes(), "internal/langs/langs_gen.go": tables.Bytes()} {
		formatted, err := format.Source(src)
		if err != nil {
			return nil, fmt.Errorf("%w: %s: %w", errGen, name, err)
		}
		out[name] = formatted
	}
	return out, nil
}

// note is the comment that says a language is approximated, and as what, for the generated tables and constants.
func (l *language) note() string {
	var n []string
	if l.EditorApprox {
		n = append(n, "the editor highlights it as "+l.Monaco)
	}
	if l.ServerApprox {
		n = append(n, "the server colours it as "+l.Chroma)
	}
	if len(n) == 0 {
		return ""
	}
	return " // " + strings.Join(n, "; ")
}

func (l *language) add(name string, rank int) {
	name = strings.ToLower(strings.TrimSpace(name))
	if name != "" {
		l.names = append(l.names, ranked{name, rank})
	}
}

// owners is the language each name finds. The best-ranked claim wins, and two claims of one rank are an error.
func owners(langs []*language) (map[string]*language, error) {
	best := map[string]*language{}
	bestRank := map[string]int{}
	for _, l := range langs {
		for _, n := range l.names {
			cur, taken := best[n.name]
			switch {
			case !taken || n.rank < bestRank[n.name]:
				best[n.name], bestRank[n.name] = l, n.rank
			case cur != l && n.rank == bestRank[n.name]:
				return nil, fmt.Errorf("%w: the name %q is claimed by %s and %s at the same rank; give it to one in the generator", errGen, n.name, cur.Const, l.Const)
			}
		}
	}
	return best, nil
}

// constName is the constant of a Monaco language.
func constName(id string) string {
	if c, ok := constNames[id]; ok {
		return c
	}
	return pascal(id)
}

// pascal is a name as the name of a constant: its words, each beginning with a capital, and nothing that is not a letter or a digit.
func pascal(name string) string {
	var b strings.Builder
	up := true
	for _, r := range name {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) {
			up = true
			continue
		}
		if up {
			r = unicode.ToUpper(r)
			up = false
		}
		b.WriteRune(r)
	}
	s := b.String()
	if s == "" || unicode.IsDigit([]rune(s)[0]) {
		s = "L" + s
	}
	return s
}

// canonical is the name of a language that only chroma has: its name in lower case when that is one word, else its first alias.
func canonical(name string, aliases []string) string {
	lower := strings.ToLower(name)
	simple := lower != ""
	for _, r := range lower {
		if (r < 'a' || r > 'z') && (r < '0' || r > '9') && r != '-' && r != '.' {
			simple = false
		}
	}
	switch {
	case simple:
		return lower
	case len(aliases) > 0:
		return strings.ToLower(aliases[0])
	}
	return strings.ReplaceAll(lower, " ", "-")
}

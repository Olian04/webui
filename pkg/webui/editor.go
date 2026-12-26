package webui

import (
	"context"
	"fmt"
	"io/fs"

	"github.com/Olian04/webui/internal/editorctx"
	"github.com/Olian04/webui/internal/ir"
	"github.com/Olian04/webui/internal/render/assets"
	"github.com/Olian04/webui/pkg/lang"
)

// Editor is a panel that shows one text of a model in a code editor: with syntax
// highlighting for the language of its Content, line numbers, search, and what a code editor has.
// With a Store on its Content it edits the text and saves it, like a [Form]; without
// one it is a viewer of the text, with the same highlighting and no way to change it.
//
// The editor is Monaco, which is the editor of VS Code, and a page that has one loads
// it. A program carries it by importing pkg/codeeditor for its effect (the language services below
// import it themselves), and an app that has an Editor or a [Diff] without it is refused when it is
// compiled. Everything still works without script: an editor is then a plain text box with a
// Save button, and a viewer is the text in a monospace block.
//
// A language service (diagnostics, completion and the like) is available for a few
// languages, and only to an editor that can be edited: a viewer never loads one. Each
// is an optional import, since each is a worker of its own that most applications do
// not want in the program: pkg/codeeditor/json, pkg/codeeditor/css, pkg/codeeditor/html and
// pkg/codeeditor/typescript. Without the import the editor highlights and nothing more.
type Editor[M any] struct {
	// Title is the panel's heading.
	Title string

	// Description is a description, shown in a popover from an information icon beside the
	// title.
	Description string

	// HeadActions are buttons and links in the panel's head, at the right of its title, for the panel as a whole: an [Action] or a [Link] of [None], as in a
	// [Toolbar], and with the same Guard, Confirm and Role. They are not a menu: each is drawn, and an app that has more than a few has a Toolbar.
	HeadActions []ToolbarItem

	// Load returns the model the editor shows. On submit it is loaded again, and the
	// text is applied to it, as with a [Form].
	Load func(ctx context.Context) (M, Loaded)

	// Content is the text, and what it is written in: Load reads it, and Store, if there is
	// one, writes what was saved. Without Store the editor is a viewer. Its Label names the editor to a
	// screen reader and to a [FieldError], its Rules apply to what is saved (use MaxLen to bound it), and
	// its Language is the language of the text, such as lang.JSON (in [github.com/Olian04/webui/pkg/lang]),
	// which is plain text when left out. Its Context is what the editor's language service is given besides the
	// text, for the languages that can use it: TypeScript and JavaScript, and JSON. It is one folder, such
	// as an embedded one, with a directory for each language it gives context to, and an
	// editor reads only the directory named for its own Language:
	//
	//	typescript/tsconfig.json   compiler options, as a tsconfig.json has them
	//	typescript/*.d.ts          declarations, at any depth: globals the text may use, and
	//	                           the types of libraries, such as
	//	                           typescript/node_modules/@types/foo/index.d.ts
	//	javascript/...             the same, for a JavaScript editor
	//	json/schema.json           the schema the text must satisfy
	//	json/*.json                other schemas, for schema.json to refer to
	//
	// The service then checks the text against them: a name an environment file declares
	// is known, a type from a library is completed, and a value that breaks the schema is
	// marked. Only compilerOptions of tsconfig.json is read, and only the options that
	// change what is an error; anything the editor would ignore is a compile error, and so
	// is any file it would not read. A folder embedded with //go:embed is the usual source,
	// and fs.Sub narrows a larger one to what an editor takes.
	//
	// Like the service itself, Context goes only to an editor that can be edited, and only
	// to a visitor who may edit it. The files are not in the page: it names them by
	// address, which carries a key that only such a page gives out (see [App.Secret]), so
	// a browser keeps them, and a visitor who cannot edit is not handed them. The page
	// fetches every file of its language's directory when an editor mounts, so a folder
	// of a hundred libraries costs a slow editor.
	//
	// A page's TypeScript service is one program, so the editors of one page share their
	// Context: two of them may not give one file two texts. JSON schemas are each their
	// own editor's.
	//
	// An Editor is as tall as the window, so Rows is refused, and it has no label beside
	// which a Help is shown, so that is refused too.
	Content Code[M]

	// Submit is what saving does, as a [Form]'s is: its Guard decides who may save, and
	// a visitor it refuses sees the text as a viewer does. It is required with a Store
	// and an error without one.
	Submit Action[M]
}

// ASSERT: Editor implements View
var _ View = Editor[struct{}]{}

func (e Editor[M]) editable() bool { return e.Content.Store != nil }

func (e Editor[M]) validateView(v *viewValidator) {
	validateHeadActions(v, "Editor", e.HeadActions)
	needEditor(v, "an Editor")
	needLoad(v, "an Editor", e.Load != nil)
	e.Content.validateAccessor(v, "Editor.Content", accessorSite{where: "Editor.Content", uniqueLbl: true, editor: true}, map[string]bool{})
	switch {
	case e.editable() && e.Submit.Run == nil:
		v.add(ErrMissing, "an Editor with a Store has no Submit.Run", "Set Submit.Run to say what saving does, or remove Content.Store to make it a viewer.")
	case !e.editable() && (e.Submit.Run != nil || e.Submit.Guard != nil || e.Submit.Label != ""):
		v.add(ErrConflict, "Editor.Submit is set but Content has no Store", "A viewer saves nothing: set Content.Store to make it an editor, or remove Submit.")
	case e.editable():
		validateAction(v, "Editor.Submit", e.Submit, false)
	}
}

func (e Editor[M]) slot() placed { return placed{view: e} }

func (e Editor[M]) lowerView(at ir.Pos) ir.Node {
	f := Form[M]{Title: e.Title, Description: e.Description, Load: e.Load, Fields: []Accessor[M]{e.Content}, Submit: e.Submit, HeadActions: e.HeadActions}
	out := f.lowerView(at).(*ir.Form)
	out.Editor = e.Content.editor()
	out.Fields[0].Code = nil // the panel is the editor: the field is not one besides it
	return out
}

// validateContext checks the Context of an Editor or of a Code that is edited, and notes the files it gives the page's language service. where is the field as an error names it, such as
// "Editor.Context", and noStore says what lacks a Store, such as "Content".
func validateContext(v *viewValidator, where, noStore string, fsys fs.FS, language lang.Language, editable bool) {
	if fsys == nil {
		return
	}
	dir := editorctx.Dir(editorID(language))
	switch {
	case !editable:
		v.add(ErrConflict, where+" is set but "+noStore+" has no Store",
			"Only what is edited loads a language service, so nothing would read the context: add a Store to make it an editor, or remove Context.")
		return
	case dir == "":
		v.add(ErrConflict, fmt.Sprintf("%s is set but the language %q takes none", where, editorID(language)),
			"Context is for TypeScript, JavaScript and JSON; remove it, or change Language.")
		return
	}
	ctx, problems := editorctx.Read(fsys, dir)
	for _, p := range problems {
		v.add(ErrInvalid, where+": "+p.Detail, p.Fix)
	}
	if ctx == nil {
		return
	}
	if v.contexts == nil {
		v.contexts = map[string]string{}
	}
	if dir == "json" {
		return // a schema is matched to its own editor, so editors never share one
	}
	if ctx.Compiler != nil {
		if v.compilers == nil {
			v.compilers = map[string]string{}
		}
		opts := fmt.Sprint(ctx.Compiler)
		if had, ok := v.compilers[dir]; ok && had != opts {
			v.add(ErrConflict, fmt.Sprintf("two editors on this page give the %s service different compiler options in their Context", dir),
				"A page has one service for a language, so its editors share one set of options: use the same tsconfig.json in both, or put the editors on different pages.")
		}
		v.compilers[dir] = opts
	}
	for _, f := range ctx.Files {
		key := dir + f.Path
		if had, ok := v.contexts[key]; ok && had != f.Name {
			v.add(ErrConflict, fmt.Sprintf("two editors on this page give %s/%s a different text in their Context", dir, f.Path[1:]),
				"A page has one TypeScript service, so its editors share their context: use the same file in both, or put the editors on different pages.")
		}
		v.contexts[key] = f.Name
	}
}

func lowerContext(fsys fs.FS, language lang.Language) *editorctx.Context {
	if fsys == nil {
		return nil
	}
	ctx, _ := editorctx.Read(fsys, editorctx.Dir(editorID(language))) // checked by validate
	return ctx
}

// needEditor checks that the program carries the code editor, which an Editor and a Diff are drawn with: it is the files of pkg/codeeditor, which a program imports to have them, so
// that one with no editor or diff does not link a few megabytes that it never serves.
func needEditor(v *viewValidator, what string) {
	if !assets.EditorInstalled() {
		v.addCause(ErrUnavailable, assets.ErrEditorNotInstalled, what+" is drawn with the code editor, which this program does not carry",
			`Import it for its effect, in the program: import _ "github.com/Olian04/webui/pkg/codeeditor". The language services (pkg/codeeditor/json, css, html and typescript) import it themselves.`)
	}
}

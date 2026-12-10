package render

import (
	"context"
	"maps"
	"strings"

	"github.com/Olian04/webui/internal/args"
	"github.com/Olian04/webui/internal/ir"
)

// ThumbKey is the address parameter that asks for the small picture of a stored file: the view of the form, and the field that holds the file. Its value is the
// file's Version, so that an address names one file and the answer to it never changes.
func ThumbKey(at ir.Pos, field string) string { return args.ViewKey(ViewID(at), "thumb."+field) }

// thumbCacheKey is what a picture is kept under: which page, view and field it is of, and which file, by its Version.
func thumbCacheKey(page *ir.Page, at ir.Pos, field, version string) string {
	return strings.Join([]string{page.PathTemplate, ViewID(at), field, version}, "\x00")
}

// ThumbPicture is the small picture of the file that a field holds, as a PNG, nil when it has none. It is made when it is first asked for and kept after: the
// file is opened once, and not again for as long as the picture is kept. A file whose Version is not set, or in a field that takes no image, has none.
func (r *Renderer) ThumbPicture(ctx context.Context, page *ir.Page, form *ir.Form, f ir.Field, file *ir.StoredFile) []byte {
	if file == nil || file.Open == nil || f.File == nil {
		return nil
	}
	if !f.File.MayBeImage() || file.Version == "" {
		r.warnOnce(page, form.At, f.Name, !f.File.MayBeImage())
		return nil
	}
	return r.thumbs.Picture(ctx, thumbCacheKey(page, form.At, f.Name, file.Version), file.Open)
}

// warnOnce says once for a field that its file has an Open that is not used, and why.
func (r *Renderer) warnOnce(page *ir.Page, at ir.Pos, field string, noImage bool) {
	if r.app.Logger == nil {
		return
	}
	key := thumbCacheKey(page, at, field, "")
	if _, seen := r.warned.LoadOrStore(key, true); seen {
		return
	}
	why := "its FileInfo has an Open and no Version, so it has no picture"
	if noImage {
		why = "its Accept takes no image, so it has no picture"
	}
	r.app.Logger.Warn("webui: a file is not shown as a picture", "page", page.PathTemplate, "view", ViewID(at), "field", field, "why", why)
}

// thumbHref is where the picture of the file that a field holds is served: this page, with the picture asked for.
func (r *Renderer) thumbHref(v LoadedForm, f ir.Field, file *ir.StoredFile) string {
	query := maps.Clone(v.Query)
	if query == nil {
		query = map[string]string{}
	}
	query[ThumbKey(v.Node.At, f.Name)] = file.Version
	return r.PageHref(v.Page, v.Path, query)
}

// Thumb is the picture that an address asks for: the file that the field holds now must be the one the address names, by its Version, or there is none.
func (r *Renderer) Thumb(ctx context.Context, page *ir.Page, form *ir.Form, f ir.Field, file *ir.StoredFile, version string) []byte {
	if file == nil || file.Version != version {
		return nil
	}
	return r.ThumbPicture(ctx, page, form, f, file)
}

package runtime

import (
	"net/http"
	"slices"
	"strconv"

	"github.com/Olian04/webui/internal/ir"
	"github.com/Olian04/webui/internal/render"
)

// thumbAsk is the small picture of a stored file that a request asks for: the form and the field that holds the file, and the Version of the file that the address names.
type thumbAsk struct {
	form    *ir.Form
	field   ir.Field
	version string
}

// thumbOf is the picture that a request asks for, if it does. A form that has no such field ignores the parameter, as any parameter for a panel the page does not have is.
func thumbOf(r *http.Request, panels map[string]ir.Node) *thumbAsk {
	query := r.URL.Query()
	if len(query) == 0 {
		return nil
	}
	ids := make([]string, 0, len(panels))
	for id := range panels {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	for _, id := range ids {
		form, ok := panels[id].(*ir.Form)
		if !ok {
			continue
		}
		for f := range ir.Flatten(form.Fields) {
			if f.File == nil {
				continue
			}
			if value, asked := query[render.ThumbKey(form.At, f.Name)]; asked {
				return &thumbAsk{form, f, value[0]}
			}
		}
	}
	return nil
}

// thumb answers a request for the small picture of a stored file, as a PNG. The page's Guard has already run, so it is the same visitor who may see the page, and the form's Load
// runs again: the file that the field holds now must be the one that the address names, by its Version, and the picture is the cache's, made again when it is gone.
// The address names one file, so the answer to it never changes and the browser may keep it.
func (p *Program) thumb(w http.ResponseWriter, r *http.Request, page *ir.Page, ask *thumbAsk) {
	ctx := r.Context()
	model, ok, _ := loaded(p, ctx, page, formKind(ask.form), "form", ask.form.At, func() (any, error) { return ask.form.Load(ctx) })
	if !ok || ask.field.File.Stored == nil {
		http.NotFound(w, r)
		return
	}
	png := p.render.Thumb(ctx, page, ask.form, ask.field, ask.field.File.Stored(model), ask.version)
	if png == nil {
		http.NotFound(w, r)
		return
	}
	h := w.Header()
	h.Set("Content-Type", "image/png")
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Cache-Control", "private, max-age=31536000, immutable")
	h.Set("Content-Length", strconv.Itoa(len(png)))
	_, _ = w.Write(png)
}

package webui_test

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/Olian04/webui/pkg/webui"
	"github.com/Olian04/webui/test/util/assert"
	"github.com/Olian04/webui/test/util/page"
)

func storyKey(s story) string { return s.ID }

// A card's buttons are a table's row actions: a button that posts for an action, and a link drawn as one for an address, at the foot of each card, each named for its item for a reader.
func TestACardHasTheButtonsOfItsActionsAtItsFoot(t *testing.T) {
	t.Parallel()

	var ran []string
	h := editorApp(webui.Cards[story]{
		Title: "Latest", Loader: (&listLoader{}).loader(2), Headline: pTitle, Key: storyKey,
		Actions: []webui.Control[story]{
			webui.Href[story]{Label: "Read", URL: pLink},
			webui.Action[story]{Label: "Save", Run: func(_ context.Context, s story) (webui.Outcome, error) {
				ran = append(ran, s.ID)
				return webui.Success("Saved " + s.ID), nil
			}},
		},
	})
	p := pageOf(t, h, "/admin/e")

	assert.Equal(t, len(p.ByRole("button", "Save Show HN: Wealthfolio")), 1)
	assert.Equal(t, len(p.ByRole("button", "Save Nginx has moved to GitHub")), 1)
	var reads []string
	for _, l := range p.Links() {
		if strings.HasPrefix(l.Name, "Read ") {
			reads = append(reads, l.Name+" "+l.Href)
		}
	}
	assert.DeepEqual(t, reads, []string{"Read Show HN: Wealthfolio https://wealthfolio.app/", "Read Nginx has moved to GitHub https://mailman.nginx.org/"})

	// A button posts its position and the item's key, and the item that the key names is the one it runs with.
	save := page.One(t, "the button of the second card", p.ByRole("button", "Save Nginx has moved to GitHub")).Attr("value")
	assert.Equal(t, save, "row:1:b")
	assert.Equal(t, post(h, "/admin/e", formValues("_view", "p", "_act", save)).Code, http.StatusSeeOther)
	assert.DeepEqual(t, ran, []string{"b"})

	// What names no action, a link, or an item that is not on the page runs nothing.
	for _, act := range []string{"row:2:b", "row:0:b", "row:1:nobody", "row:1:c", "row:1:", "row:-1:b"} {
		post(h, "/admin/e", formValues("_view", "p", "_act", act))
	}
	assert.DeepEqual(t, ran, []string{"b"})
}

// An action's Guard decides who has its button, as a table's does: an error leaves it out, and Disabled draws it disabled with the reason. The POST is held to the same Guard.
func TestTheGuardOfACardsActionDecidesItsButtonAndTheirPost(t *testing.T) {
	t.Parallel()

	var ran []string
	act := webui.Action[story]{
		Label: "Save",
		Guard: func(_ context.Context, s story) error {
			switch s.ID {
			case "a":
				return errors.New("not for you")
			case "b":
				return webui.Disabled("already saved")
			}
			return nil
		},
		Run: func(_ context.Context, s story) (webui.Outcome, error) {
			ran = append(ran, s.ID)
			return webui.Success("Saved"), nil
		},
	}
	h := editorApp(webui.Cards[story]{Title: "Latest", Loader: (&listLoader{}).loader(3), Headline: pTitle, Key: storyKey, Actions: []webui.Control[story]{act}})
	p := pageOf(t, h, "/admin/e")

	assert.Equal(t, len(p.ByRole("button", "Save Show HN: Wealthfolio")), 0) // refused: no button
	disabled := page.One(t, "the disabled button", p.ByRole("button", "Save Nginx has moved to GitHub"))
	assert.True(t, disabled.Has("disabled"))
	assert.Equal(t, len(p.ByRole("button", "Save Infinity, realistic AI characters")), 1)

	for _, key := range []string{"a", "b"} {
		post(h, "/admin/e", formValues("_view", "p", "_act", "row:0:"+key))
	}
	assert.Equal(t, len(ran), 0)
	post(h, "/admin/e", formValues("_view", "p", "_act", "row:0:c"))
	assert.DeepEqual(t, ran, []string{"c"})
}

// An item is found again on the page that the address names, by its key and never by its position.
func TestACardsActionIsRunOnTheItemOfThePageThatTheAddressNames(t *testing.T) {
	t.Parallel()

	var ran []string
	act := webui.Action[story]{Label: "Save", Run: func(_ context.Context, s story) (webui.Outcome, error) {
		ran = append(ran, s.ID)
		return webui.Success("Saved"), nil
	}}
	h := editorApp(webui.Cards[story]{Title: "Latest", Loader: (&listLoader{}).loader(2), Headline: pTitle, Key: storyKey, Actions: []webui.Control[story]{act}})

	post(h, "/admin/e?latest.offset=2", formValues("_view", "p", "_act", "row:0:c"))
	post(h, "/admin/e?latest.offset=2", formValues("_view", "p", "_act", "row:0:a")) // of the first page
	assert.DeepEqual(t, ran, []string{"c"})
}

// A link of an item's actions is drawn when the visitor may open its page, as the click on a row is.
func TestALinkInACardsActionsIsLeftOutForAPageThatRefusesTheVisitor(t *testing.T) {
	t.Parallel()

	_, detail := listPages(webui.Stack{}, nil)
	refuses := func(_ context.Context, a storyArgs) error {
		if a.ID == "b" {
			return errors.New("not for you")
		}
		return nil
	}
	h, _ := listPages(webui.Cards[story]{
		Title: "Latest", Loader: (&listLoader{}).loader(2), Headline: pTitle,
		Actions: []webui.Control[story]{openStoryLabelled(detail, "Edit")},
	}, refuses)
	p := pageOf(t, h, "/admin/e")
	assert.Equal(t, len(p.ByRoleContaining("link", "Edit Show HN: Wealthfolio")), 1)
	assert.Equal(t, len(p.ByRoleContaining("link", "Edit Nginx")), 0)
}

// The picture leads where the headline does: a link around it that is not a stop of its own, or, for an action, the face of a button of the same form.
func TestThePictureOfACardLeadsWhereItsHeadlineDoes(t *testing.T) {
	t.Parallel()

	image := webui.Image[story]{Load: func(s story) string { return "/art/" + s.ID + ".png" }}
	src := &listLoader{}

	linked, _ := listPages(webui.Cards[story]{Title: "Latest", Loader: src.loader(1), Headline: pTitle, Image: image, Open: webui.Href[story]{URL: pLink}}, nil)
	body := pageBody(t, linked, "/admin/e")
	assert.Contains(t, body, `<a class="item-img-link" href="https://wealthfolio.app/" tabindex="-1" aria-hidden="true" target="_blank" rel="noopener noreferrer">`)

	open := webui.Action[story]{Run: func(context.Context, story) (webui.Outcome, error) { return webui.Success("Opened"), nil }}
	acts := editorApp(webui.Cards[story]{Title: "Latest", Loader: src.loader(1), Headline: pTitle, Image: image, Key: storyKey, Open: open})
	body = pageBody(t, acts, "/admin/e")
	assert.Contains(t, body, `<button class="item-img-link" type="submit" name="_act" value="click:0:a" tabindex="-1" aria-hidden="true">`)

	// A card that leads nowhere has a plain picture.
	plain := editorApp(webui.Cards[story]{Title: "Latest", Loader: src.loader(1), Headline: pTitle, Image: image})
	assert.False(t, strings.Contains(pageBody(t, plain, "/admin/e"), "item-img-link"))
}

func TestACardsActionsAreCheckedWhenTheAppCompiles(t *testing.T) {
	t.Parallel()

	load := (&listLoader{}).loader(0)
	run := func(context.Context, story) (webui.Outcome, error) { return webui.Success("done"), nil }
	refuses(t, editorErrors(t, webui.Cards[story]{Loader: load, Headline: pTitle, Actions: []webui.Control[story]{webui.Action[story]{Label: "Save", Run: run}}}), "Cards", "Key")
	refuses(t, editorErrors(t, webui.Cards[story]{Loader: load, Headline: pTitle, Key: storyKey, Actions: []webui.Control[story]{nil}}), "Cards.Actions[0]", "nil")
	refuses(t, editorErrors(t, webui.Cards[story]{Loader: load, Headline: pTitle, Key: storyKey, Actions: []webui.Control[story]{webui.Action[story]{Run: run}}}), "Cards.Actions[0]", "Label")
}

// pageBody is the markup that a GET of target is answered with.
func pageBody(t *testing.T, h http.Handler, target string) string {
	t.Helper()

	rec := serve(h, http.MethodGet, target)
	assert.Equal(t, rec.Code, http.StatusOK)
	return rec.Body.String()
}

// openStoryLabelled is a link to the story's page, as a button with a label.
func openStoryLabelled(detail webui.Page[storyArgs], label string) webui.Link[story, storyArgs] {
	l := openStory(detail)
	l.Label = label
	return l
}

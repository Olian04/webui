package main

import (
	"strings"
	"testing"

	"github.com/Olian04/webui/test/util/assert"
)

func TestTheAlertFeedIsTheNewestFirstWithAPictureATextAndARulePerDay(t *testing.T) {
	h := handler(t)
	body := get(h, "/admin/alert-feed").Body.String()

	assert.Equal(t, strings.Count(body, `class="item item-feed"`), 10) // a page
	assert.Contains(t, body, `data-feed="top"`)                       // the newest is on top
	assert.Contains(t, body, `class="feed-avatar"`)                   // the device's picture, from this site
	assert.Contains(t, body, `class="md"`)                            // and a text with markup
	assert.True(t, strings.Count(body, `role="separator"`) >= 1)
	assert.Contains(t, body, "alert-feed.pages=2") // and the way to the earlier ones
	assert.Contains(t, body, "data-refresh-after") // while a new alert arrives on its own

	more := get(h, "/admin/alert-feed?alert-feed.pages=7").Body.String()
	assert.Equal(t, strings.Count(more, `class="item item-feed"`), 66) // all there are
	assert.False(t, strings.Contains(more, `class="feed-more"`))
}

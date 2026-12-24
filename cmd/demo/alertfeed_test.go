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
	assert.Contains(t, body, `data-feed="top"`)                        // the newest is on top
	assert.Contains(t, body, `class="feed-avatar"`)                    // the device's picture, from this site
	assert.Contains(t, body, `class="md"`)                             // and a text with markup
	assert.True(t, strings.Count(body, `role="separator"`) >= 1)
	assert.Contains(t, body, "alert-feed.pages=2") // and the way to the earlier ones
	assert.Contains(t, body, "data-refresh-after") // while a new alert arrives on its own

	more := get(h, "/admin/alert-feed?alert-feed.pages=7").Body.String()
	// All there are: 66 to begin with, and one more for each half minute that the demo has been up, which is how long a slow run may take.
	assert.True(t, strings.Count(more, `class="item item-feed"`) >= 66)
	assert.False(t, strings.Contains(more, `class="feed-more"`))
}

func TestTheFeedExamplesAreFourFeedsSetUpFourWays(t *testing.T) {
	h := handler(t)
	chat := get(h, "/admin/feed-examples").Body.String()
	assert.Contains(t, chat, `data-feed="bottom"`) // a chat: the newest is last
	assert.Contains(t, chat, `role="separator"`)   // with a rule for each day

	for tab, want := range map[string]string{"social": `data-feed="top"`, "audit-trail": `tone-bad`, "releases": `class="step-detail"`} {
		assert.Contains(t, get(h, "/admin/feed-examples?tabs.tab="+tab).Body.String(), want)
	}
}

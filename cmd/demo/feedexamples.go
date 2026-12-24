package main

import (
	"context"
	"fmt"
	"time"

	"github.com/Olian04/webui/pkg/webui"
)

// Feed examples: the same view set up four ways, one to a tab. Each shows what a few fields and two flags make of it: a chat (newest last, a text that keeps its line breaks, a rule for
// each day), a social feed (newest on top, a text with markup, a picture, a button on each), an audit trail (no text and no picture, a badge and facts) and a release timeline (newest last,
// with a text and steps, whose output is markup). Their data is generated, and fixed from the moment the demo started.

var feedStart = time.Now().UTC()

// hoursAgo is a moment this many hours before the demo started.
func hoursAgo(h float64) time.Time { return feedStart.Add(-time.Duration(h * float64(time.Hour))) }

func hhmm(t time.Time) string { return t.Format("15:04") }

// FeedExamples is the page.
var FeedExamples = webui.Page[webui.None]{
	Path: "/feed-examples",
	View: webui.Tabs{
		{Label: "Chat", View: ChatFeed},
		{Label: "Social", View: SocialFeed},
		{Label: "Audit trail", View: AuditFeed},
		{Label: "Releases", View: ReleaseFeed},
	},
}

// ---- a chat: the newest is last and in view, "Load earlier" is at the head, the text keeps its line breaks, and a rule heads each day.

type ChatMessage struct {
	ID, From, Text string
	At             time.Time
}

var chatMessages = func() []ChatMessage { // the latest first, as a Loader gives them
	people := []string{"Ada", "Linus", "Grace", "Ken"}
	lines := []string{
		"Did the ingest recover?\nI see events again from berlin.",
		"Yes. The sink was restarted at 09:10.",
		"Good. I'll write it up.",
		"Can someone look at the lisbon edge? Heartbeat is late again.",
		"On it.\nIt is the uplink, not the device.",
		"Thanks!",
	}
	var out []ChatMessage
	for i := 0; i < 36; i++ {
		out = append(out, ChatMessage{ID: fmt.Sprintf("m%02d", 36-i), From: people[(i*3)%len(people)], Text: lines[(i*5)%len(lines)], At: hoursAgo(float64(i)*2.3 + 0.2)})
	}
	return out
}()

var ChatFeed = webui.Feed[ChatMessage, webui.None]{
	Title:       "Chat",
	Description: "NewestAtTop left alone: the newest message is last and in view, \"Load earlier\" is at the head, Body is a String that keeps its line breaks, and DaySeparators rule each day.",
	Loader: webui.RowsLoader[ChatMessage]{PageSize: 12, Load: func(context.Context) ([]ChatMessage, webui.Loaded) {
		return chatMessages, webui.Ready()
	}},
	Headline:      webui.String[ChatMessage]{Label: "From", Load: func(m ChatMessage) string { return m.From }},
	Body:          webui.String[ChatMessage]{Label: "Message", Load: func(m ChatMessage) string { return m.Text }},
	Time:          webui.Time[ChatMessage]{Label: "Sent", Load: func(m ChatMessage) time.Time { return m.At }, Format: hhmm},
	Image:         webui.Image[ChatMessage]{Load: func(m ChatMessage) string { return "/art/" + slug(m.From) + ".png" }},
	DaySeparators: true,
	Key:           func(m ChatMessage) string { return m.ID },
}

// ---- a social feed: the newest is on top, the text has markup, a picture beside each, and a button.

type SocialPost struct {
	ID, Author, Text string
	At               time.Time
	Boosts           int
}

var socialPosts = func() []SocialPost {
	authors := []string{"Ada Lovelace", "Grace Hopper", "Ken Thompson", "Barbara Liskov"}
	texts := []string{
		"Shipped **v4.2** of the collector. Read the [notes](/handbook/runbook) before you upgrade.",
		"Reminder: the *on-call handover* is at 09:00.\n\n- bring the pager\n- read the incident log",
		"The `ingest.lag` panel was wrong for a week. It is fixed, and I wrote down why.",
		"Quiet night. Nothing paged. Thank you, everyone.",
	}
	var out []SocialPost
	for i := 0; i < 30; i++ {
		out = append(out, SocialPost{ID: fmt.Sprintf("s%02d", 30-i), Author: authors[(i*3)%len(authors)], Text: texts[(i*5)%len(texts)], At: hoursAgo(float64(i)*7 + 0.5), Boosts: (i * 7) % 13})
	}
	return out
}()

var SocialFeed = webui.Feed[SocialPost, webui.None]{
	Title:       "Social",
	Description: "NewestAtTop: the newest post is on top and \"Load earlier\" is at the foot. Body is a Markdown, Image the author's picture, and a button acts on each post.",
	Loader: webui.CursorLoader[SocialPost]{PageSize: 6, Load: func(_ context.Context, after string, limit int) ([]SocialPost, string, webui.Loaded) {
		from := 0
		for i, p := range socialPosts {
			if p.ID == after {
				from = i + 1
			}
		}
		to := min(from+limit, len(socialPosts))
		next := ""
		if to < len(socialPosts) {
			next = socialPosts[to-1].ID
		}
		return socialPosts[from:to], next, webui.Ready()
	}},
	Headline: webui.String[SocialPost]{Label: "Author", Load: func(p SocialPost) string { return p.Author }},
	Body:     webui.Markdown[SocialPost]{Label: "Post", Load: func(p SocialPost) string { return p.Text }},
	Time:     webui.Time[SocialPost]{Label: "Posted", Load: func(p SocialPost) time.Time { return p.At }, Format: sinceNow},
	Meta: []webui.Accessor[SocialPost]{
		webui.String[SocialPost]{Label: "Boosts", Load: func(p SocialPost) string {
			if p.Boosts == 1 {
				return "1 boost"
			}
			return fmt.Sprintf("%d boosts", p.Boosts)
		}},
	},
	Image:       webui.Image[SocialPost]{Load: func(p SocialPost) string { return "/art/" + slug(p.Author) + ".png" }},
	NewestAtTop: true,
	Key:         func(p SocialPost) string { return p.ID },
	Actions: []webui.Control[SocialPost]{webui.Action[SocialPost]{
		Label: "Boost", Guard: canEdit[SocialPost],
		Run: func(_ context.Context, p SocialPost) (webui.Outcome, error) {
			return webui.Success("Boosted " + p.ID), nil
		},
	}},
}

// ---- an audit trail: no text and no picture, a badge for the outcome and the facts under the headline.

type AuditLine struct {
	ID, Actor, Did, Target, Outcome string
	At                              time.Time
}

var auditLines = func() []AuditLine {
	actors := []string{"ada", "grace", "ken", "ci-bot"}
	dids := []string{"Changed the retention", "Dismissed an alert", "Restarted a sink", "Signed in", "Exported the events"}
	targets := []string{"events", "alt_004", "sink-a", "the console", "devices"}
	var out []AuditLine
	for i := 0; i < 40; i++ {
		outcome := "allowed"
		if i%7 == 3 {
			outcome = "refused"
		}
		out = append(out, AuditLine{ID: fmt.Sprintf("a%02d", 40-i), Actor: actors[i%len(actors)], Did: dids[(i*3)%len(dids)], Target: targets[(i*3)%len(targets)], Outcome: outcome, At: hoursAgo(float64(i)*1.7 + 0.1)})
	}
	return out
}()

var AuditFeed = webui.Feed[AuditLine, webui.None]{
	Title:       "Audit trail",
	Description: "NewestAtTop with no Body and no Image: a headline, a badge for the outcome, and the facts. The tone of the badge colours the dot on the rail.",
	Loader: webui.RowsLoader[AuditLine]{PageSize: 15, Load: func(context.Context) ([]AuditLine, webui.Loaded) {
		return auditLines, webui.Ready()
	}},
	Headline: webui.String[AuditLine]{Label: "Action", Load: func(a AuditLine) string { return a.Did }},
	Badge: webui.Select[AuditLine, string]{
		Label: "Outcome", Load: func(a AuditLine) []string { return []string{a.Outcome} },
		Options: []webui.Option[string]{{Value: "allowed", Tone: webui.ToneOK}, {Value: "refused", Tone: webui.ToneCritical}},
	},
	Time: webui.Time[AuditLine]{Label: "When", Load: func(a AuditLine) time.Time { return a.At }, Format: sinceNow},
	Meta: []webui.Accessor[AuditLine]{
		webui.String[AuditLine]{Label: "Actor", Load: func(a AuditLine) string { return a.Actor }},
		webui.String[AuditLine]{Label: "Target", Load: func(a AuditLine) string { return a.Target }},
	},
	NewestAtTop: true,
	Key:         func(a AuditLine) string { return a.ID },
}

// ---- a release timeline: the newest is last, each with a text and the stages it went through, whose output is markup.

type ReleaseStage struct{ Name, Result, Notes string }

type ReleaseEntry struct {
	ID, Name, Notes string
	At              time.Time
	Stages          []ReleaseStage
}

var releaseEntries = func() []ReleaseEntry {
	var out []ReleaseEntry
	for i := 0; i < 8; i++ {
		v := 8 - i
		out = append(out, ReleaseEntry{
			ID: fmt.Sprintf("r%d", v), Name: fmt.Sprintf("Release 4.%d", v), At: hoursAgo(float64(i)*30 + 1),
			Notes: fmt.Sprintf("Adds **%d** fixes and one *breaking* change: see the [runbook](/handbook/runbook).", v+2),
			Stages: []ReleaseStage{
				{"Build", "ok", "Built in `41s`. No warnings."},
				{"Test", map[bool]string{true: "failed", false: "ok"}[i == 2], "- unit: **passed**\n- integration: " + map[bool]string{true: "**2 failed**", false: "passed"}[i == 2]},
				{"Publish", "ok", ""},
			},
		})
	}
	return out
}()

var ReleaseFeed = webui.Feed[ReleaseEntry, ReleaseStage]{
	Title:       "Releases",
	Description: "NewestAtTop left alone, with a Body and Steps: each stage has a badge, and its output is a Markdown behind a disclosure.",
	Loader: webui.RowsLoader[ReleaseEntry]{PageSize: 4, Load: func(context.Context) ([]ReleaseEntry, webui.Loaded) {
		return releaseEntries, webui.Ready()
	}},
	Headline:     webui.String[ReleaseEntry]{Label: "Release", Load: func(r ReleaseEntry) string { return r.Name }},
	Body:         webui.Markdown[ReleaseEntry]{Label: "Notes", Load: func(r ReleaseEntry) string { return r.Notes }},
	Time:         webui.Time[ReleaseEntry]{Label: "Cut", Load: func(r ReleaseEntry) time.Time { return r.At }, Format: sinceNow},
	Key:          func(r ReleaseEntry) string { return r.ID },
	Steps:        func(r ReleaseEntry) []ReleaseStage { return r.Stages },
	StepHeadline: webui.String[ReleaseStage]{Label: "Stage", Load: func(s ReleaseStage) string { return s.Name }},
	StepBadge: webui.Select[ReleaseStage, string]{
		Label: "Result", Load: func(s ReleaseStage) []string { return []string{s.Result} },
		Options: []webui.Option[string]{{Value: "ok", Label: "OK", Tone: webui.ToneOK}, {Value: "failed", Label: "Failed", Tone: webui.ToneCritical}},
	},
	StepDetail: webui.Markdown[ReleaseStage]{Label: "Notes", Load: func(s ReleaseStage) string { return s.Notes }},
}

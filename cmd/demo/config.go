package main

import (
	"context"

	"github.com/Olian04/webui/pkg/lang"
	"github.com/Olian04/webui/pkg/webui"
)

// An Editor shows one text of a model in a code editor, with highlighting for its
// language. With a Store on its Content it is edited and saved, like a Form; without
// one it is a viewer of the text. A language service (JSON's, here, which checks the
// syntax as you type) is only offered to an editor that can be edited, and only because
// this program imports pkg/codeeditor/json; without that import the editor still highlights.
var (
	ConfigText = webui.Code[Config]{
		Label: "Configuration",
		Load:  func(c Config) string { return c.Current },
		Store: func(c *Config, v string) { c.Current = v },
		// The text is bounded, as any field is: Rules apply to what is saved.
		Required: true,
		Rules:    webui.StringRules{MaxLen: 64 << 10},
		// What the text is written in, and what its language service is given besides it.
		Language: lang.JSON,
		Context:  editorContext,
	}
	// A viewer's accessor has no Store, so an Editor or a Diff built on it only reads.
	DeployedText = webui.String[Config]{
		Label: "Deployed",
		Load:  func(c Config) string { return c.Deployed },
	}
	SavedText = webui.String[Config]{
		Label: "Saved",
		Load:  func(c Config) string { return c.Current },
	}
)

var ConfigEditor = webui.Editor[Config]{
	Title:       "Collector configuration",
	Description: "An Editor with a Store on its Content. JSON, so its language service checks the syntax: break a bracket to see it. Its Context holds a schema, so a value that does not fit is marked too: try a sample of 2, a sink kind that is not stdout, file or http, or a missing listen.",
	Load:        func(context.Context) (Config, webui.Loaded) { return service.Config(), webui.Ready() },

	Content: ConfigText,
	Submit: webui.Action[Config]{
		Guard: canEdit[Config],
		Run: func(_ context.Context, c Config) (webui.Outcome, error) {
			service.SetConfig(c.Current)
			return webui.Success("Configuration saved"), nil
		},
	},
}

// A Diff shows two texts of a model and what changed between them. It only reads.
var ConfigDiff = webui.Diff[Config]{
	Title:       "Changes since the last deploy",
	Description: "A Diff: the deployed text on the left, the saved text on the right.",
	Load:        func(context.Context) (Config, webui.Loaded) { return service.Config(), webui.Ready() },
	Original:    DeployedText,
	Modified:    SavedText,
	Language:    lang.JSON,
}

var Configuration = webui.Page[webui.None]{
	Path: "/config",
	View: webui.Stack{ConfigEditor, ConfigDiff},
}

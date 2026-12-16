package langs_test

import (
	"testing"

	"github.com/Olian04/webui/internal/langs"
	"github.com/Olian04/webui/pkg/lang"
)

func TestEveryLanguageIsKnownToAtLeastOneHighlighter(t *testing.T) {
	t.Parallel()

	var both, editorOnly, serverOnly int
	for l := lang.Language(0); l.Valid(); l++ {
		_, editor := langs.MonacoID(l)
		_, server := langs.ChromaName(l)
		switch {
		case editor && server:
			both++
		case editor:
			editorOnly++
		case server:
			serverOnly++
		default:
			t.Errorf("%v is known to neither highlighter", l)
		}
	}
	if both < 50 || editorOnly == 0 || serverOnly < 100 {
		t.Errorf("both %d, editor only %d, server only %d: the join of the two is not what it was", both, editorOnly, serverOnly)
	}
}

func TestPlainTextIsInBothAndAnInvalidNumberIsInNeither(t *testing.T) {
	t.Parallel()

	if id, ok := langs.MonacoID(lang.PlainText); !ok || id != "plaintext" {
		t.Errorf("the editor's plain text is %q, %v", id, ok)
	}
	if _, ok := langs.ChromaName(lang.PlainText); !ok {
		t.Error("the server has no plain text")
	}
	if _, ok := langs.MonacoID(lang.Language(9999)); ok {
		t.Error("the editor knows language 9999")
	}
	if _, ok := langs.ChromaName(lang.Language(9999)); ok {
		t.Error("the server knows language 9999")
	}
	if id, _ := langs.MonacoID(lang.TOML); id != "" {
		t.Errorf("the editor has an id for toml, %q", id)
	}
	if name, _ := langs.ChromaName(lang.Less); name != "" {
		t.Errorf("the server has a lexer for less, %q", name)
	}
}

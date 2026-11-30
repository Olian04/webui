package assets

import (
	"os"
	"strings"
	"testing"
)

// icons_core.txt is the list of the icons that the library draws and coreicons_gen.go their drawings, made by tools/fontawesome from it. They must say the same names, in order
// of name, each once, each with a drawing: an icon that is listed and has none is a blank where an icon was meant.
func TestTheDrawingsAreTheCoreListsIconsEachOnce(t *testing.T) {
	t.Parallel()

	raw, err := os.ReadFile("icons_core.txt")
	if err != nil {
		t.Fatal(err)
	}
	var listed []string
	for line := range strings.SplitSeq(string(raw), "\n") {
		if line = strings.TrimSpace(line); line != "" && !strings.HasPrefix(line, "#") {
			listed = append(listed, line)
		}
	}
	if len(listed) < 10 {
		t.Fatalf("the core list has %d icons", len(listed))
	}
	seen := map[string]bool{}
	for _, c := range CoreIcons() {
		if seen[c.Name] {
			t.Errorf("%q is drawn twice", c.Name)
		}
		seen[c.Name] = true
		if c.Width <= 0 || !strings.HasPrefix(c.Path, "M") {
			t.Errorf("%q has no drawing: width %v, path %.20q", c.Name, c.Width, c.Path)
		}
		if got, ok := CoreIconNamed(c.Name); !ok || got.Name != c.Name {
			t.Errorf("CoreIconNamed does not find %q", c.Name)
		}
	}
	for _, name := range listed {
		if !seen[name] {
			t.Errorf("icons_core.txt names %q and coreicons_gen.go has no drawing of it: run make icons", name)
		}
	}
	if len(seen) != len(listed) {
		t.Errorf("icons_core.txt has %d icons and coreicons_gen.go %d: run make icons", len(listed), len(seen))
	}
	if _, ok := CoreIconNamed("house chimney"); ok {
		t.Error("CoreIconNamed takes a name that is not one")
	}
}

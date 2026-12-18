package render

import "testing"

func TestTheSizeOfCodeIsItsLinesAndItsLongestLine(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		text         string
		lines, wide  int
		summary, css string
	}{
		{"echo a", 1, 6, "1 line · 6 bytes", "--rows:1;--cols:6;--tall-at:3"},
		{"a\nbbbb\ncc", 3, 4, "3 lines · 9 bytes", "--rows:3;--cols:4;--tall-at:3"},
		{"a\nb\n", 2, 1, "2 lines · 4 bytes", "--rows:2;--cols:1;--tall-at:3"}, // a newline at the end is not a line
		{"\tx", 1, 3, "1 line · 2 bytes", "--rows:1;--cols:3;--tall-at:3"},     // a tab is drawn two wide
		{"åäö", 1, 3, "1 line · 6 bytes", "--rows:1;--cols:3;--tall-at:3"},     // characters, and not bytes, make a line wide
		{string(make([]byte, 1536)), 1, 1536, "1 line · 1.5 KiB", "--rows:1;--cols:1536;--tall-at:3"},
	} {
		if lines, wide := codeLines(tc.text); lines != tc.lines || wide != tc.wide {
			t.Errorf("codeLines(%q) = %d, %d, want %d, %d", tc.text, lines, wide, tc.lines, tc.wide)
		}
		if got := codeSummary(tc.text); got != tc.summary {
			t.Errorf("codeSummary(%q) = %q, want %q", tc.text, got, tc.summary)
		}
		if got := codeSize(tc.text, 3); got != tc.css {
			t.Errorf("codeSize(%q, 3) = %q, want %q", tc.text, got, tc.css)
		}
	}
}

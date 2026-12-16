package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

// The tables and constants that are committed are what the generator makes of Monaco's languages and chroma's lexers now: upgrading either without running make generate fails here.
func TestTheGeneratedLanguagesAreCurrent(t *testing.T) {
	t.Parallel()

	files, err := generate(filepath.Join("monaco.json"))
	if err != nil {
		t.Fatal(err)
	}
	for name, want := range files {
		have, err := os.ReadFile(filepath.Join("..", "..", "..", name)) //nolint:gosec // G304: the path of a file that the generator writes
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(have, want) {
			t.Errorf("%s is out of date: run make generate", name)
		}
	}
}

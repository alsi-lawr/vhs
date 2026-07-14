package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestBuildTtyCmdUsesPinnedIndex(t *testing.T) {
	cmd := buildTtyCmd(t.Context(), 1976, Shell{Command: []string{"zsh", "--no-rcs"}}, "/capture/index.html", "canvas")
	want := []string{
		"ttyd",
		"--port=1976",
		"--interface", "127.0.0.1",
		"--index", "/capture/index.html",
		"-t", "rendererType=canvas",
		"-t", "disableResizeOverlay=true",
		"-t", "enableSixel=true",
		"-t", "customGlyphs=true",
		"--once",
		"--writable",
		"zsh", "--no-rcs",
	}
	if !slices.Equal(cmd.Args, want) {
		t.Fatalf("unexpected ttyd command:\nwant: %q\ngot:  %q", want, cmd.Args)
	}
}

func TestWriteTtydIndex(t *testing.T) {
	input := t.TempDir()
	indexPath, err := writeTtydIndex(input, []byte("pinned frontend"))
	if err != nil {
		t.Fatal(err)
	}
	if indexPath != filepath.Join(input, "index.html") {
		t.Fatalf("unexpected index path: %s", indexPath)
	}
	data, err := os.ReadFile(indexPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "pinned frontend" {
		t.Fatalf("unexpected index contents: %q", data)
	}
}

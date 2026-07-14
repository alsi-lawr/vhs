package main

import (
	"strings"
	"testing"
)

func TestManualDocumentsCaptureModes(t *testing.T) {
	manual := markdownManual()
	for _, text := range []string{"# CAPTURE MODES", "--capture-mode", "legacy", "record", "webgl"} {
		if !strings.Contains(manual, text) {
			t.Fatalf("manual does not contain %q", text)
		}
	}
}

package main

import (
	"testing"
	"time"
)

func TestCaptureModeFrontend(t *testing.T) {
	tests := []struct {
		mode     captureMode
		renderer string
		index    []byte
	}{
		{mode: captureModeLegacy, renderer: "canvas", index: legacyTtydIndex},
		{mode: captureModeRecord, renderer: "webgl", index: xterm6TtydIndex},
		{mode: captureModeWebGL, renderer: "webgl", index: xterm6TtydIndex},
	}
	for _, test := range tests {
		t.Run(string(test.mode), func(t *testing.T) {
			frontend, err := test.mode.frontend()
			if err != nil {
				t.Fatal(err)
			}
			if frontend.renderer != test.renderer {
				t.Fatalf("want renderer %q, got %q", test.renderer, frontend.renderer)
			}
			if len(frontend.index) != len(test.index) {
				t.Fatalf("want index size %d, got %d", len(test.index), len(frontend.index))
			}
		})
	}
}

func TestUnsupportedCaptureMode(t *testing.T) {
	if _, err := captureMode("unknown").frontend(); err == nil {
		t.Fatal("expected unsupported capture mode error")
	}
}

func TestWebGLCaptureSlotsPreserveElapsedTime(t *testing.T) {
	interval := 20 * time.Millisecond
	nextCapture := time.Unix(0, 40*int64(time.Millisecond))
	now := time.Unix(0, 75*int64(time.Millisecond))
	slots, next := captureSlots(captureModeWebGL, nextCapture, now, interval)
	if slots != 3 {
		t.Fatalf("want 3 capture slots, got %d", slots)
	}
	if want := time.Unix(0, 80*int64(time.Millisecond)); !next.Equal(want) {
		t.Fatalf("want next capture %s, got %s", want, next)
	}
}

func TestLegacyCaptureDoesNotDuplicateLateFrames(t *testing.T) {
	interval := 20 * time.Millisecond
	nextCapture := time.Unix(0, 40*int64(time.Millisecond))
	slots, next := captureSlots(captureModeLegacy, nextCapture, nextCapture.Add(100*time.Millisecond), interval)
	if slots != 1 {
		t.Fatalf("want 1 capture slot, got %d", slots)
	}
	if !next.Equal(nextCapture) {
		t.Fatalf("legacy next capture changed from %s to %s", nextCapture, next)
	}
}

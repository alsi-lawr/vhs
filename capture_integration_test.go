package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestCaptureModeIntegration(t *testing.T) {
	requestedMode := os.Getenv("VHS_INTEGRATION_CAPTURE_MODE")
	if requestedMode == "" {
		t.Skip("set VHS_INTEGRATION_CAPTURE_MODE to run browser capture integration tests")
	}
	mode := captureMode(requestedMode)
	if _, err := mode.frontend(); err != nil {
		t.Fatal(err)
	}

	outputDirectory := t.TempDir()
	gifOutput := filepath.Join(outputDirectory, "capture.gif")
	webpOutput := filepath.Join(outputDirectory, "capture.webp")
	screenshotOutput := filepath.Join(outputDirectory, "capture.png")
	framesOutput := filepath.Join(outputDirectory, "frames")
	workingDirectory, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	relativeOutputs := make([]string, 4)
	for index, output := range []string{gifOutput, webpOutput, screenshotOutput, framesOutput} {
		relativeOutputs[index], err = filepath.Rel(workingDirectory, output)
		if err != nil {
			t.Fatal(err)
		}
	}
	tape := fmt.Sprintf(`Output %s
Output %s
Output %s/
Set TypingSpeed 1ms
Type "printf capture-ok"
Enter
Sleep 300ms
Screenshot %s
Hide
Type "printf hidden"
Enter
Show
Type "printf visible"
Enter
Sleep 300ms
`, relativeOutputs[0], relativeOutputs[1], relativeOutputs[3], relativeOutputs[2])
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if errs := evaluateWithCaptureMode(ctx, tape, io.Discard, mode); len(errs) > 0 {
		t.Fatalf("capture failed: %v", errs)
	}
	for _, output := range []string{gifOutput, webpOutput, screenshotOutput} {
		info, err := os.Stat(output)
		if err != nil {
			t.Fatal(err)
		}
		if info.Size() == 0 {
			t.Fatalf("capture output is empty: %s", output)
		}
	}
	textFrames, err := filepath.Glob(filepath.Join(framesOutput, "frame-text-*.png"))
	if err != nil {
		t.Fatal(err)
	}
	cursorFrames, err := filepath.Glob(filepath.Join(framesOutput, "frame-cursor-*.png"))
	if err != nil {
		t.Fatal(err)
	}
	if len(textFrames) == 0 || len(textFrames) != len(cursorFrames) {
		t.Fatalf("mismatched frame streams: text=%d cursor=%d", len(textFrames), len(cursorFrames))
	}
}

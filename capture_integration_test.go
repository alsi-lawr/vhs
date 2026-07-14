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

	output := filepath.Join(t.TempDir(), "capture.gif")
	workingDirectory, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	relativeOutput, err := filepath.Rel(workingDirectory, output)
	if err != nil {
		t.Fatal(err)
	}
	tape := fmt.Sprintf(`Output %s
Set TypingSpeed 1ms
Type "printf capture-ok"
Enter
Sleep 300ms
Hide
Type "printf hidden"
Enter
Show
Type "printf visible"
Enter
Sleep 300ms
`, relativeOutput)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if errs := evaluateWithCaptureMode(ctx, tape, io.Discard, mode); len(errs) > 0 {
		t.Fatalf("capture failed: %v", errs)
	}
	info, err := os.Stat(output)
	if err != nil {
		t.Fatal(err)
	}
	if info.Size() == 0 {
		t.Fatal("capture output is empty")
	}
}

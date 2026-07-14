package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/go-rod/rod"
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

func TestWebGLCaptureBudget(t *testing.T) {
	if os.Getenv("VHS_CAPTURE_BENCHMARK") == "" {
		t.Skip("set VHS_CAPTURE_BENCHMARK to run the browser capture budget test")
	}
	vhs := newVHS(captureModeWebGL)
	if err := vhs.Start(t.Context()); err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = vhs.terminate()
		_ = vhs.Cleanup()
	}()
	if err := vhs.Page.Wait(rod.Eval("() => window.term != undefined")); err != nil {
		t.Fatal(err)
	}
	if err := vhs.waitForCaptureRenderer(); err != nil {
		t.Fatal(err)
	}
	if err := vhs.Setup(); err != nil {
		t.Fatal(err)
	}

	const attempts = 100
	budget := time.Second / time.Duration(vhs.Options.Video.Framerate)
	durations := make([]time.Duration, 0, attempts)
	overBudget := 0
	for frame := 1; frame <= attempts; frame++ {
		started := time.Now()
		text, cursor, err := vhs.captureFrame()
		if err != nil {
			t.Fatal(err)
		}
		if err := vhs.writeCapturedFrame(frame, text, cursor); err != nil {
			t.Fatal(err)
		}
		duration := time.Since(started)
		durations = append(durations, duration)
		if duration > budget {
			overBudget++
		}
	}
	slices.Sort(durations)
	p95 := durations[94]
	t.Logf("budget=%s over=%d/%d p95=%s max=%s", budget, overBudget, attempts, p95, durations[len(durations)-1])
	if overBudget > 1 {
		t.Fatalf("%d%% of WebGL captures exceeded the 50 fps frame budget", overBudget)
	}
}

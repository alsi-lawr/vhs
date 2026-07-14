package main

import "testing"

func TestScreenshot(t *testing.T) {
	t.Run("makeScreenshot should add screenshot to map and disable capture", func(t *testing.T) {
		path := "sample.png"
		targetFrame := 60
		opts := ScreenshotOptions{
			nextScreenshotPath: path,
			frameCapture:       true,
			screenshots:        make(map[string]screenshotSources),
			input:              "frames",
		}

		opts.makeScreenshot(targetFrame)

		sources, ok := opts.screenshots[path]
		if !ok {
			t.Errorf("Unable to create screenshot: %s", path)
		}

		if want := "frames/frame-text-00060.png"; sources.text != want {
			t.Errorf("text source: %s, expected: %s", sources.text, want)
		}
		if want := "frames/frame-cursor-00060.png"; sources.cursor != want {
			t.Errorf("cursor source: %s, expected: %s", sources.cursor, want)
		}

		if opts.frameCapture {
			t.Error("frameCapture should be false after invoking makeScreenshot")
		}
	})

	t.Run("makeCompositeScreenshot", func(t *testing.T) {
		opts := ScreenshotOptions{
			nextScreenshotPath: "sample.png",
			frameCapture:       true,
			screenshots:        make(map[string]screenshotSources),
		}
		opts.makeCompositeScreenshot("composite.png")
		if got := opts.screenshots["sample.png"]; got.text != "composite.png" || got.cursor != "composite.png" {
			t.Fatalf("unexpected composite sources: %#v", got)
		}
	})

	t.Run("enableFrameCapture", func(t *testing.T) {
		path := "sample.png"

		opts := ScreenshotOptions{
			frameCapture: false,
		}

		opts.enableFrameCapture(path)

		if !opts.frameCapture {
			t.Error("frameCapture should be true after invoking enableFrameCapture")
		}

		if opts.nextScreenshotPath != path {
			t.Errorf("nextScreenshotPath: %s, expected: %s", opts.nextScreenshotPath, path)
		}
	})
}

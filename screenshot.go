package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

// ScreenshotOptions holds options related with screenshots.
type ScreenshotOptions struct {
	// frameCapture holds a flag indicating if screenshots must be taken.
	frameCapture bool

	// nextScreenshotPath holds the path of new screenshot.
	nextScreenshotPath string

	// screenshots represents a map holding screenshot path and source frames.
	screenshots map[string]screenshotSources
	temporary   []string

	// Input represents location of cursor and text frames png files.
	input string

	style *StyleOptions
}

type screenshotSources struct {
	cursor string
	text   string
}

// NewScreenshotOptions returns ScreenshotOptions by given input.
func NewScreenshotOptions(input string, style *StyleOptions) ScreenshotOptions {
	return ScreenshotOptions{
		frameCapture:       false,
		nextScreenshotPath: "",
		screenshots:        make(map[string]screenshotSources),
		input:              input,
		style:              style,
	}
}

// makeScreenshot stores in screenshots map the target frame of the screenshot.
// After storing frame it disables frame capture.
func (opts *ScreenshotOptions) makeScreenshot(frame int) {
	opts.screenshots[opts.nextScreenshotPath] = screenshotSources{
		cursor: filepath.Join(opts.input, fmt.Sprintf(cursorFrameFormat, frame)),
		text:   filepath.Join(opts.input, fmt.Sprintf(textFrameFormat, frame)),
	}

	opts.frameCapture = false
	opts.nextScreenshotPath = ""
}

func (opts *ScreenshotOptions) makeCompositeScreenshot(source string) {
	opts.screenshots[opts.nextScreenshotPath] = screenshotSources{cursor: source, text: source}
	opts.temporary = append(opts.temporary, source)

	opts.frameCapture = false
	opts.nextScreenshotPath = ""
}

func (opts *ScreenshotOptions) cleanupTemporarySources() {
	for _, source := range opts.temporary {
		_ = os.Remove(source)
	}
	opts.temporary = nil
}

// captureNextFrame prepares capture of next frame by given path.
func (opts *ScreenshotOptions) enableFrameCapture(path string) {
	opts.frameCapture = true
	opts.nextScreenshotPath = path
}

// MakeScreenshots generates screenshots by given ScreenshotOptions.
func MakeScreenshots(ctx context.Context, opts ScreenshotOptions) []*exec.Cmd {
	cmds := []*exec.Cmd{} //nolint:prealloc

	for path, sources := range opts.screenshots {
		args := opts.buildFFopts(path, sources.text, sources.cursor)

		cmds = append(cmds, exec.CommandContext(
			ctx,
			"ffmpeg",
			args...,
		))
	}

	return cmds
}

// buildFFopts assembles an ffmpeg command from some VideoOptions.
func (opts *ScreenshotOptions) buildFFopts(targetFile, textStream, cursorStream string) []string {
	var args []string //nolint:prealloc
	streamCounter := 2

	streamBuilder := NewStreamBuilder(streamCounter, opts.input, opts.style)
	// Input frame options, used no matter what
	// Stream 0: text frames
	// Stream 1: cursor frames
	streamBuilder.args = append(streamBuilder.args,
		"-y",
		"-i", textStream,
		"-i", cursorStream,
	)

	streamBuilder = streamBuilder.
		WithMargin().
		WithBar().
		WithCorner()

	filterBuilder := NewScreenshotFilterComplexBuilder(opts.style).
		WithWindowBar(streamBuilder.barStream).
		WithBorderRadius(streamBuilder.cornerStream).
		WithMarginFill(streamBuilder.marginStream)

	args = append(args, streamBuilder.Build()...)
	args = append(args, filterBuilder.Build()...)
	args = append(args, targetFile)

	return args
}

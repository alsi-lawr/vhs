package main

import (
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/go-rod/rod"
)

type captureMode string

const (
	captureModeLegacy captureMode = "legacy"
	captureModeWebGL  captureMode = "webgl"
)

type captureFrontend struct {
	index    []byte
	renderer string
}

func (mode captureMode) frontend() (captureFrontend, error) {
	switch mode {
	case captureModeLegacy:
		return captureFrontend{index: legacyTtydIndex, renderer: "canvas"}, nil
	case captureModeWebGL:
		return captureFrontend{index: xterm6TtydIndex, renderer: "webgl"}, nil
	default:
		return captureFrontend{}, fmt.Errorf("unsupported capture mode %q", mode)
	}
}

func (vhs *VHS) waitForCaptureRenderer() error {
	if vhs.captureMode == captureModeLegacy {
		return nil
	}
	if err := vhs.Page.Wait(rod.Eval(`() =>
		document.body.dataset.renderer === "webgl" ||
		document.body.dataset.rendererError !== undefined
	`)); err != nil {
		return fmt.Errorf("wait for xterm.js WebGL renderer: %w", err)
	}
	result, err := vhs.Page.Eval(`() => ({
		renderer: document.body.dataset.renderer ?? "",
		error: document.body.dataset.rendererError ?? ""
	})`)
	if err != nil {
		return fmt.Errorf("read xterm.js WebGL renderer status: %w", err)
	}
	rendererError := result.Value.Get("error").Str()
	if rendererError != "" {
		return fmt.Errorf("%s; use capture mode %q", rendererError, captureModeLegacy)
	}
	if result.Value.Get("renderer").Str() != "webgl" {
		return fmt.Errorf("xterm.js WebGL renderer did not start; use capture mode %q", captureModeLegacy)
	}
	return nil
}

func (vhs *VHS) captureFrame() ([]byte, []byte, error) {
	if vhs.captureMode == captureModeLegacy {
		cursor, cursorErr := vhs.CursorCanvas.CanvasToImage("image/png", quality)
		text, textErr := vhs.TextCanvas.CanvasToImage("image/png", quality)
		if textErr != nil || cursorErr != nil {
			return nil, nil, fmt.Errorf("capture legacy canvas frame: text: %v, cursor: %v", textErr, cursorErr)
		}
		return text, cursor, nil
	}

	result, err := vhs.Page.Eval("() => window.vhsCapture.captureFrame()")
	if err != nil {
		return nil, nil, fmt.Errorf("capture WebGL composite frame: %w", err)
	}
	const prefix = "data:image/png;base64,"
	encoded := result.Value.Str()
	if !strings.HasPrefix(encoded, prefix) {
		return nil, nil, errors.New("capture WebGL composite frame: browser returned an invalid PNG data URL")
	}
	frame, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(encoded, prefix))
	if err != nil {
		return nil, nil, fmt.Errorf("decode WebGL composite frame: %w", err)
	}
	return frame, frame, nil
}

func (vhs *VHS) writeCapturedFrame(number int, text, cursor []byte) error {
	if err := os.WriteFile(
		filepath.Join(vhs.Options.Video.Input, fmt.Sprintf(cursorFrameFormat, number)),
		cursor,
		0o600,
	); err != nil {
		return fmt.Errorf("write cursor frame: %w", err)
	}
	if err := os.WriteFile(
		filepath.Join(vhs.Options.Video.Input, fmt.Sprintf(textFrameFormat, number)),
		text,
		0o600,
	); err != nil {
		return fmt.Errorf("write text frame: %w", err)
	}
	return nil
}

func captureSlots(mode captureMode, nextCapture, now time.Time, interval time.Duration) (int, time.Time) {
	if mode == captureModeLegacy {
		return 1, nextCapture
	}
	slots := 1
	for !nextCapture.After(now) {
		slots++
		nextCapture = nextCapture.Add(interval)
	}
	return slots, nextCapture
}

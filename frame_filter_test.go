package main

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

func TestRepairTransientBlankFrames(t *testing.T) {
	const framerate = 20
	background := color.NRGBA{R: 20, G: 22, B: 26, A: 0xff}
	blank := solidTestFrame(background)
	before := markedTestFrame(background, image.Rect(2, 2, 8, 8))

	t.Run("repairs a short blank run without dropping frames", func(t *testing.T) {
		input := t.TempDir()
		after := markedTestFrame(background, image.Rect(2, 2, 8, 8))
		draw.Draw(after, image.Rect(20, 2, 28, 10), image.White, image.Point{}, draw.Src)
		writeCapturedFrames(t, input, []image.Image{before, blank, blank, after})

		if err := repairTransientBlankFrames(input, 4, framerate); err != nil {
			t.Fatal(err)
		}

		for _, target := range []int{2, 3} {
			for _, format := range []string{textFrameFormat, cursorFrameFormat} {
				if !bytes.Equal(readTestFrame(t, input, format, 1), readTestFrame(t, input, format, target)) {
					t.Errorf("frame %d does not match held frame", target)
				}
			}
		}
		if matches, err := filepath.Glob(filepath.Join(input, "frame-*.png")); err != nil {
			t.Fatal(err)
		} else if len(matches) != 8 {
			t.Errorf("expected 8 frame layers after repair, got %d", len(matches))
		}
	})

	tests := []struct {
		name        string
		frames      []image.Image
		blankNumber int
	}{
		{
			name:        "long blank run",
			frames:      []image.Image{before, blank, blank, blank, blank, before},
			blankNumber: 2,
		},
		{
			name: "blank between different scenes",
			frames: []image.Image{
				markedTestFrame(background, image.Rect(0, 0, testFrameWidth/2, testFrameHeight)),
				blank,
				markedTestFrame(background, image.Rect(testFrameWidth/2, 0, testFrameWidth, testFrameHeight)),
			},
			blankNumber: 2,
		},
		{
			name:        "leading blank",
			frames:      []image.Image{blank, before},
			blankNumber: 1,
		},
		{
			name:        "trailing blank",
			frames:      []image.Image{before, blank},
			blankNumber: 2,
		},
	}

	for _, test := range tests {
		t.Run("preserves "+test.name, func(t *testing.T) {
			input := t.TempDir()
			writeCapturedFrames(t, input, test.frames)
			original := readTestFrame(t, input, textFrameFormat, test.blankNumber)

			if err := repairTransientBlankFrames(input, len(test.frames), framerate); err != nil {
				t.Fatal(err)
			}
			if got := readTestFrame(t, input, textFrameFormat, test.blankNumber); !bytes.Equal(got, original) {
				t.Fatal("blank frame was replaced")
			}
		})
	}
}

const (
	testFrameWidth  = 40
	testFrameHeight = 20
)

func solidTestFrame(fill color.NRGBA) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, testFrameWidth, testFrameHeight))
	draw.Draw(img, img.Bounds(), &image.Uniform{C: fill}, image.Point{}, draw.Src)
	return img
}

func markedTestFrame(background color.NRGBA, mark image.Rectangle) *image.NRGBA {
	img := solidTestFrame(background)
	draw.Draw(img, mark, image.White, image.Point{}, draw.Src)
	return img
}

func writeCapturedFrames(t *testing.T, input string, frames []image.Image) {
	t.Helper()
	for i, textFrame := range frames {
		number := i + defaultStartingFrame
		writeTestPNG(t, capturedFramePath(input, textFrameFormat, number), textFrame)
		cursor := solidTestFrame(color.NRGBA{R: uint8(number), A: 0xff}) //nolint:gosec
		writeTestPNG(t, capturedFramePath(input, cursorFrameFormat, number), cursor)
	}
}

func writeTestPNG(t *testing.T, path string, img image.Image) {
	t.Helper()
	var encoded bytes.Buffer
	if err := png.Encode(&encoded, img); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, encoded.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
}

func readTestFrame(t *testing.T, input, format string, number int) []byte {
	t.Helper()
	data, err := os.ReadFile(capturedFramePath(input, format, number))
	if err != nil {
		t.Fatal(err)
	}
	return data
}

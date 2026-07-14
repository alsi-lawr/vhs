package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"time"
)

const (
	maxTransientBlankDuration = 150 * time.Millisecond
	maxChangedPixelPercentage = 10
)

type capturedFrame struct {
	number   int
	checksum [sha256.Size]byte
	blank    bool
}

// repairTransientBlankFrames holds the previous frame through short blank
// redraws without removing frames or changing playback duration.
func repairTransientBlankFrames(input string, frameCount, framerate int) error {
	if frameCount == 0 {
		return nil
	}
	if framerate <= 0 {
		return fmt.Errorf("invalid framerate: %d", framerate)
	}

	frames, err := inspectCapturedFrames(input, frameCount)
	if err != nil {
		return err
	}

	for start := 0; start < len(frames); {
		if !frames[start].blank {
			start++
			continue
		}

		runStart := start
		end := runStart + 1
		for end < len(frames) && frames[end].blank {
			end++
		}
		start = end

		duration := time.Duration(end-runStart) * time.Second / time.Duration(framerate)
		if runStart == 0 || end == len(frames) || duration > maxTransientBlankDuration {
			continue
		}

		similar := frames[runStart-1].checksum == frames[end].checksum
		if !similar {
			similar, err = capturedFramesAreSimilar(input, frames[runStart-1].number, frames[end].number)
			if err != nil {
				return err
			}
		}
		if !similar {
			continue
		}

		for i := runStart; i < end; i++ {
			if err := replaceCapturedFrame(input, frames[runStart-1].number, frames[i].number); err != nil {
				return err
			}
		}
	}

	return nil
}

func inspectCapturedFrames(input string, frameCount int) ([]capturedFrame, error) {
	blankByChecksum := make(map[[sha256.Size]byte]bool)
	frames := make([]capturedFrame, frameCount)
	for i := range frames {
		number := i + defaultStartingFrame
		data, err := os.ReadFile(capturedFramePath(input, textFrameFormat, number))
		if err != nil {
			return nil, fmt.Errorf("failed to read captured frame: %w", err)
		}

		checksum := sha256.Sum256(data)
		blank, found := blankByChecksum[checksum]
		if !found {
			img, err := png.Decode(bytes.NewReader(data))
			if err != nil {
				return nil, fmt.Errorf("failed to decode captured frame: %w", err)
			}
			blank = isUniformImage(img)
			blankByChecksum[checksum] = blank
		}
		frames[i] = capturedFrame{number: number, checksum: checksum, blank: blank}
	}
	return frames, nil
}

func isUniformImage(img image.Image) bool {
	bounds := img.Bounds()
	if bounds.Empty() {
		return false
	}
	r, g, b, a := img.At(bounds.Min.X, bounds.Min.Y).RGBA()
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			rr, gg, bb, aa := img.At(x, y).RGBA()
			if r != rr || g != gg || b != bb || a != aa {
				return false
			}
		}
	}
	return true
}

func capturedFramesAreSimilar(input string, left, right int) (bool, error) {
	leftImage, err := decodeCapturedFrame(input, left)
	if err != nil {
		return false, err
	}
	rightImage, err := decodeCapturedFrame(input, right)
	if err != nil {
		return false, err
	}
	if leftImage.Bounds() != rightImage.Bounds() {
		return false, nil
	}

	bounds := leftImage.Bounds()
	maxChanged := bounds.Dx() * bounds.Dy() * maxChangedPixelPercentage / 100
	changed := 0
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			lr, lg, lb, la := leftImage.At(x, y).RGBA()
			rr, rg, rb, ra := rightImage.At(x, y).RGBA()
			if lr != rr || lg != rg || lb != rb || la != ra {
				changed++
				if changed > maxChanged {
					return false, nil
				}
			}
		}
	}
	return true, nil
}

func decodeCapturedFrame(input string, number int) (image.Image, error) {
	file, err := os.Open(capturedFramePath(input, textFrameFormat, number))
	if err != nil {
		return nil, fmt.Errorf("failed to open captured frame: %w", err)
	}
	defer func() { _ = file.Close() }()

	img, err := png.Decode(file)
	if err != nil {
		return nil, fmt.Errorf("failed to decode captured frame: %w", err)
	}
	return img, nil
}

func replaceCapturedFrame(input string, source, target int) error {
	for _, format := range []string{textFrameFormat, cursorFrameFormat} {
		data, err := os.ReadFile(capturedFramePath(input, format, source))
		if err != nil {
			return fmt.Errorf("failed to read replacement frame: %w", err)
		}
		if err := os.WriteFile(capturedFramePath(input, format, target), data, 0o600); err != nil {
			return fmt.Errorf("failed to replace blank frame: %w", err)
		}
	}
	return nil
}

func capturedFramePath(input, format string, number int) string {
	return filepath.Join(input, fmt.Sprintf(format, number))
}

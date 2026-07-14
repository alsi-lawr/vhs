package main

import (
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sync"

	"github.com/go-rod/rod"
	"github.com/ysmood/gson"
)

type recordingSegment struct {
	frames int
	id     int
	path   string
}

type recordingSegmentWriter struct {
	file    *os.File
	frames  int
	id      int
	path    string
	written int64
}

type browserRecorder struct {
	page       *rod.Page
	input      string
	operation  sync.Mutex
	mutex      sync.Mutex
	active     *recordingSegmentWriter
	segments   []recordingSegment
	nextID     int
	failed     error
	stopExpose func() error
}

func newBrowserRecorder(page *rod.Page, input string) (*browserRecorder, error) {
	recorder := &browserRecorder{page: page, input: input}
	stopExpose, err := page.Expose("vhsWriteRecordingChunk", recorder.writeChunk)
	if err != nil {
		return nil, fmt.Errorf("expose browser recording bridge: %w", err)
	}
	recorder.stopExpose = stopExpose
	return recorder, nil
}

func (recorder *browserRecorder) writeChunk(value gson.JSON) (interface{}, error) {
	segment := value.Get("segment").Int()
	encoded := value.Get("data").Str()
	data, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return nil, recorder.fail(fmt.Errorf("decode browser recording chunk: %w", err))
	}

	recorder.mutex.Lock()
	defer recorder.mutex.Unlock()
	if recorder.failed != nil {
		return nil, recorder.failed
	}
	if recorder.active == nil || recorder.active.id != segment {
		return nil, recorder.failLocked(fmt.Errorf("received chunk for inactive recording segment %d", segment))
	}
	written, err := recorder.active.file.Write(data)
	if err != nil {
		return nil, recorder.failLocked(fmt.Errorf("write browser recording chunk: %w", err))
	}
	if written != len(data) {
		return nil, recorder.failLocked(errors.New("write browser recording chunk: short write"))
	}
	recorder.active.written += int64(written)
	return nil, nil
}

func (recorder *browserRecorder) start(framerate int) error {
	recorder.operation.Lock()
	defer recorder.operation.Unlock()

	recorder.mutex.Lock()
	if recorder.failed != nil {
		err := recorder.failed
		recorder.mutex.Unlock()
		return err
	}
	if recorder.active != nil {
		recorder.mutex.Unlock()
		return nil
	}
	id := recorder.nextID
	recorder.nextID++
	segmentDirectory := filepath.Join(recorder.input, "recording-segments")
	if err := os.MkdirAll(segmentDirectory, 0o750); err != nil {
		recorder.mutex.Unlock()
		return fmt.Errorf("create browser recording directory: %w", err)
	}
	path := filepath.Join(segmentDirectory, fmt.Sprintf("segment-%05d.webm", id))
	file, err := os.Create(path)
	if err != nil {
		recorder.mutex.Unlock()
		return fmt.Errorf("create browser recording segment: %w", err)
	}
	recorder.active = &recordingSegmentWriter{id: id, path: path, file: file}
	recorder.mutex.Unlock()

	if _, err := recorder.page.Eval(
		"(framerate, segment) => window.vhsCapture.startRecording(framerate, segment)",
		framerate,
		id,
	); err != nil {
		recorder.mutex.Lock()
		_ = file.Close()
		_ = os.Remove(path)
		recorder.active = nil
		recorder.mutex.Unlock()
		return fmt.Errorf("start browser recording segment: %w", err)
	}
	return nil
}

func (recorder *browserRecorder) countFrame() error {
	recorder.mutex.Lock()
	defer recorder.mutex.Unlock()
	if recorder.failed != nil {
		return recorder.failed
	}
	if recorder.active == nil {
		return errors.New("browser recording has no active segment")
	}
	recorder.active.frames++
	return nil
}

func (recorder *browserRecorder) stop() error {
	recorder.operation.Lock()
	defer recorder.operation.Unlock()

	recorder.mutex.Lock()
	active := recorder.active
	recorder.mutex.Unlock()
	if active == nil {
		return nil
	}

	_, evalErr := recorder.page.Eval("() => window.vhsCapture.stopRecording()")
	recorder.mutex.Lock()
	defer recorder.mutex.Unlock()
	closeErr := active.file.Close()
	recorder.active = nil
	if evalErr != nil {
		return recorder.failLocked(fmt.Errorf("stop browser recording segment: %w", evalErr))
	}
	if closeErr != nil {
		return recorder.failLocked(fmt.Errorf("close browser recording segment: %w", closeErr))
	}
	if recorder.failed != nil {
		return recorder.failed
	}
	if active.frames == 0 {
		if err := os.Remove(active.path); err != nil && !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("remove empty browser recording segment: %w", err)
		}
		return nil
	}
	if active.written == 0 {
		return recorder.failLocked(fmt.Errorf("browser recording segment %d produced no data", active.id))
	}
	recorder.segments = append(recorder.segments, recordingSegment{
		frames: active.frames,
		id:     active.id,
		path:   active.path,
	})
	return nil
}

func (recorder *browserRecorder) close() error {
	if err := recorder.stop(); err != nil {
		return err
	}
	if recorder.stopExpose == nil {
		return nil
	}
	if err := recorder.stopExpose(); err != nil {
		return fmt.Errorf("remove browser recording bridge: %w", err)
	}
	recorder.stopExpose = nil
	return nil
}

func (recorder *browserRecorder) fail(err error) error {
	recorder.mutex.Lock()
	defer recorder.mutex.Unlock()
	return recorder.failLocked(err)
}

func (recorder *browserRecorder) failLocked(err error) error {
	if recorder.failed == nil {
		recorder.failed = err
	}
	return recorder.failed
}

func (recorder *browserRecorder) expandFrames(framerate, totalFrames int) error {
	recorder.mutex.Lock()
	segments := append([]recordingSegment(nil), recorder.segments...)
	recorder.mutex.Unlock()
	capturedFrames := 0
	for _, segment := range segments {
		capturedFrames += segment.frames
	}
	if capturedFrames != totalFrames {
		return fmt.Errorf("browser recording frame count mismatch: segments=%d timeline=%d", capturedFrames, totalFrames)
	}

	nextFrame := 1
	segmentFrames := filepath.Join(recorder.input, "recording-frames")
	if err := os.MkdirAll(segmentFrames, 0o750); err != nil {
		return fmt.Errorf("create recording frame directory: %w", err)
	}
	defer func() { _ = os.RemoveAll(segmentFrames) }()

	for _, segment := range segments {
		pattern := filepath.Join(segmentFrames, fmt.Sprintf("segment-%05d-%%05d.png", segment.id))
		filter := fmt.Sprintf(
			"fps=%d:round=near,tpad=stop_mode=clone:stop=%d,trim=end_frame=%d,setpts=N/%d/TB",
			framerate,
			segment.frames,
			segment.frames,
			framerate,
		)
		cmd := exec.Command( //nolint:gosec
			"ffmpeg",
			"-hide_banner", "-loglevel", "error", "-nostdin", "-y",
			"-i", segment.path,
			"-vf", filter,
			"-fps_mode", "passthrough",
			"-start_number", "1",
			"-frames:v", fmt.Sprint(segment.frames),
			pattern,
		)
		if output, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("expand browser recording segment: %w: %s", err, output)
		}
		for localFrame := 1; localFrame <= segment.frames; localFrame++ {
			source := fmt.Sprintf(pattern, localFrame)
			data, err := os.ReadFile(source)
			if err != nil {
				return fmt.Errorf("read expanded browser recording frame: %w", err)
			}
			if err := writeFramePair(recorder.input, nextFrame, data, data); err != nil {
				return err
			}
			nextFrame++
		}
		if err := os.Remove(segment.path); err != nil {
			return fmt.Errorf("remove browser recording segment: %w", err)
		}
	}
	if err := os.Remove(filepath.Join(recorder.input, "recording-segments")); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("remove browser recording directory: %w", err)
	}
	return nil
}

func writeFramePair(input string, number int, text, cursor []byte) error {
	for _, frame := range []struct {
		format string
		data   []byte
	}{
		{format: textFrameFormat, data: text},
		{format: cursorFrameFormat, data: cursor},
	} {
		if err := os.WriteFile(filepath.Join(input, fmt.Sprintf(frame.format, number)), frame.data, 0o600); err != nil {
			return fmt.Errorf("write expanded browser recording frame: %w", err)
		}
	}
	return nil
}

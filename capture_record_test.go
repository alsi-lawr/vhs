package main

import (
	"encoding/base64"
	"os"
	"path/filepath"
	"testing"

	"github.com/ysmood/gson"
)

func TestBrowserRecorderWritesActiveSegmentChunk(t *testing.T) {
	path := filepath.Join(t.TempDir(), "segment.webm")
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	recorder := &browserRecorder{
		active: &recordingSegmentWriter{id: 7, path: path, file: file},
	}
	want := []byte("recording chunk")
	_, err = recorder.writeChunk(gson.New(map[string]interface{}{
		"segment": 7,
		"data":    base64.StdEncoding.EncodeToString(want),
	}))
	if err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(want) {
		t.Fatalf("want chunk %q, got %q", want, got)
	}
}

func TestBrowserRecorderRejectsInactiveSegment(t *testing.T) {
	recorder := &browserRecorder{}
	_, err := recorder.writeChunk(gson.New(map[string]interface{}{
		"segment": 2,
		"data":    base64.StdEncoding.EncodeToString([]byte("chunk")),
	}))
	if err == nil {
		t.Fatal("expected inactive segment error")
	}
	if recorder.failed != err {
		t.Fatalf("expected first failure to be retained: %v", recorder.failed)
	}
}

func TestBrowserRecorderRejectsMalformedChunk(t *testing.T) {
	recorder := &browserRecorder{}
	_, err := recorder.writeChunk(gson.New(map[string]interface{}{
		"segment": 0,
		"data":    "not-base64",
	}))
	if err == nil {
		t.Fatal("expected malformed chunk error")
	}
}

func TestBrowserRecorderRejectsFrameCountMismatch(t *testing.T) {
	recorder := &browserRecorder{
		input:    t.TempDir(),
		segments: []recordingSegment{{frames: 2}},
	}
	if err := recorder.expandFrames(50, 3); err == nil {
		t.Fatal("expected frame count mismatch")
	}
}

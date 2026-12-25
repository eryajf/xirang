package system

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestStoreBusinessFile(t *testing.T) {
	directory := t.TempDir()
	contentType, stored, written, err := storeBusinessFile(directory, bytes.NewBufferString("hello file"), "report.txt")
	if err != nil {
		t.Fatal(err)
	}
	if contentType == "" || filepath.Ext(stored) != ".txt" || written != int64(len("hello file")) {
		t.Fatalf("unexpected stored file metadata: %q %q %d", contentType, stored, written)
	}
	content, err := os.ReadFile(filepath.Join(directory, stored))
	if err != nil || string(content) != "hello file" {
		t.Fatalf("stored content = %q, err = %v", content, err)
	}
}

func TestStoreBusinessFileRejectsLargeInput(t *testing.T) {
	directory := t.TempDir()
	_, _, _, err := storeBusinessFile(directory, bytes.NewReader(make([]byte, maxBusinessFile+1)), "large.bin")
	if !errors.Is(err, errBusinessFileTooLarge) {
		t.Fatalf("expected size error, got %v", err)
	}
	entries, err := os.ReadDir(directory)
	if err != nil || len(entries) != 0 {
		t.Fatalf("oversized file was retained: %v", entries)
	}
}

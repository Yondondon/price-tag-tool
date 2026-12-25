package storage

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestRead(t *testing.T) {
	dir := t.TempDir()
	upper := filepath.Join(dir, "TAGS.PDF")
	if err := os.WriteFile(upper, []byte("data"), 0o644); err != nil {
		t.Fatal(err)
	}

	if got, err := ReadPDF(upper); err != nil || string(got) != "data" {
		t.Errorf("ReadPDF(%q) = %q, %v", upper, got, err)
	}
	if _, err := ReadXLSX(upper); !errors.Is(err, ErrNotXLSX) {
		t.Errorf("ReadXLSX(%q) error = %v, want %v", upper, err, ErrNotXLSX)
	}
	for path, want := range map[string]error{
		"  ":                              ErrNotSelected,
		filepath.Join(dir, "tags.txt"):    ErrNotPDF,
		filepath.Join(dir, "missing.pdf"): ErrRead,
	} {
		if _, err := ReadPDF(path); !errors.Is(err, want) {
			t.Errorf("ReadPDF(%q) error = %v, want %v", path, err, want)
		}
	}
}

func TestWriteNextToNeverOverwrites(t *testing.T) {
	dir := t.TempDir()
	input := filepath.Join(dir, "цінники.v2.pdf")

	for i, want := range []string{"цінники.v2_converted.pdf", "цінники.v2_converted_1.pdf", "цінники.v2_converted_2.pdf"} {
		data := string(rune('a' + i))
		path, err := WriteNextTo(input, []byte(data))
		if err != nil {
			t.Fatal(err)
		}
		if path != filepath.Join(dir, want) {
			t.Errorf("path = %q, want %q", path, want)
		}
	}

	first, err := os.ReadFile(filepath.Join(dir, "цінники.v2_converted.pdf"))
	if err != nil || string(first) != "a" {
		t.Errorf("first result was changed: %q, %v", first, err)
	}
}

func TestWriteNextToMissingDir(t *testing.T) {
	_, err := WriteNextTo(filepath.Join(t.TempDir(), "gone", "tags.pdf"), nil)
	if !errors.Is(err, ErrWrite) {
		t.Errorf("error = %v, want ErrWrite", err)
	}
}

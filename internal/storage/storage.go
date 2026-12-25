// Package storage reads source files and writes converted ones next to them.
package storage

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

const (
	pdfExt  = ".pdf"
	xlsxExt = ".xlsx"
	suffix  = "_converted"
)

var (
	ErrNotSelected = errors.New("input file is not selected")
	ErrNotPDF      = errors.New("input file is not a PDF")
	ErrNotXLSX     = errors.New("input file is not an .xlsx")
	ErrRead        = errors.New("could not read the input file")
	ErrWrite       = errors.New("could not write the result file")
)

// ReadPDF returns the content of the PDF at path.
func ReadPDF(path string) ([]byte, error) { return read(path, pdfExt, ErrNotPDF) }

// ReadXLSX returns the content of the .xlsx at path.
func ReadXLSX(path string) ([]byte, error) { return read(path, xlsxExt, ErrNotXLSX) }

func read(path, ext string, errType error) ([]byte, error) {
	if strings.TrimSpace(path) == "" {
		return nil, ErrNotSelected
	}
	if !strings.EqualFold(filepath.Ext(path), ext) {
		return nil, errType
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrRead, err)
	}
	return data, nil
}

// WriteNextTo saves data next to inputPath as "<name>_converted.pdf", or
// "<name>_converted_<n>.pdf" if that is taken. It never overwrites a file.
func WriteNextTo(inputPath string, data []byte) (string, error) {
	dir, base := filepath.Split(inputPath)
	name := strings.TrimSuffix(base, filepath.Ext(base)) + suffix

	path := filepath.Join(dir, name+pdfExt)
	for i := 1; ; i++ {
		err := writeNew(path, data)
		if err == nil {
			return path, nil
		}
		if !errors.Is(err, fs.ErrExist) {
			return "", fmt.Errorf("%w: %w", ErrWrite, err)
		}
		path = filepath.Join(dir, fmt.Sprintf("%s_%d%s", name, i, pdfExt))
	}
}

// writeNew fails with fs.ErrExist if path is taken and leaves no partial file behind.
func writeNew(path string, data []byte) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	_, err = f.Write(data)
	if err := errors.Join(err, f.Close()); err != nil {
		os.Remove(path)
		return err
	}
	return nil
}

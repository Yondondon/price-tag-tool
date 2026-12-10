package service

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/Yondondon/price-tag-tool/internal/converter"
)

const (
	ModeGrid     = "grid"
	ModeTemplate = "template"
)

type ConvertRequest struct {
	InputPath   string  `json:"inputPath"`
	Mode        string  `json:"mode"`
	TagWidthMM  float64 `json:"tagWidthMm"`
	TagHeightMM float64 `json:"tagHeightMm"`
}

type ConvertResult struct {
	OutputPath  string `json:"outputPath"`
	InputPages  int    `json:"inputPages"`
	OutputPages int    `json:"outputPages"`
	PerSheet    int    `json:"perSheet"`
}

type GridInfo struct {
	Cols int `json:"cols"`
	Rows int `json:"rows"`
}

type PriceTagService struct{}

func New() *PriceTagService { return &PriceTagService{} }

func (s *PriceTagService) CalcGrid(w, h float64) GridInfo {
	cols, rows := converter.CalcGrid(w, h)
	return GridInfo{Cols: cols, Rows: rows}
}

func (s *PriceTagService) Convert(req ConvertRequest) (ConvertResult, error) {
	opts, err := buildOptions(req)
	if err != nil {
		return ConvertResult{}, err
	}

	input, err := readInput(req.InputPath)
	if err != nil {
		return ConvertResult{}, err
	}

	out, res, err := converter.Compose(context.Background(), input, opts)
	if err != nil {
		return ConvertResult{}, err
	}

	outPath, err := converter.Next(req.InputPath)
	if err != nil {
		return ConvertResult{}, err
	}
	if err := writeNew(outPath, out); err != nil {
		return ConvertResult{}, err
	}

	return ConvertResult{
		OutputPath:  outPath,
		InputPages:  res.InputPages,
		OutputPages: res.OutputPages,
		PerSheet:    res.PerSheet,
	}, nil
}

func buildOptions(req ConvertRequest) (converter.Options, error) {
	switch req.Mode {
	case ModeGrid:
		l, err := converter.GridLayout(req.TagWidthMM, req.TagHeightMM)
		if err != nil {
			return converter.Options{}, err
		}
		return converter.Options{Layout: l, DrawGrid: true}, nil
	case ModeTemplate:
		return converter.Options{Layout: converter.TemplateLayout(), DrawGrid: false}, nil
	default:
		return converter.Options{}, fmt.Errorf("unknown mode %q", req.Mode)
	}
}

func readInput(path string) ([]byte, error) {
	if strings.TrimSpace(path) == "" {
		return nil, errors.New("input file is not selected")
	}
	if !strings.EqualFold(filepath.Ext(path), ".pdf") {
		return nil, errors.New("input file should be PDF")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("could not read a file: %w", err)
	}
	return data, nil
}

func writeNew(path string, data []byte) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return fmt.Errorf("could not create a result file: %w", err)
	}
	if _, err := f.Write(data); err != nil {
		f.Close()
		os.Remove(path)
		return fmt.Errorf("could not frite to file: %w", err)
	}
	if err := f.Close(); err != nil {
		os.Remove(path)
		return fmt.Errorf("could not frite to file: %w", err)
	}
	return nil
}

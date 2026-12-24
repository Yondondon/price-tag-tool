// Package service is the API the frontend calls through Wails bindings.
package service

import (
	"context"

	"github.com/Yondondon/price-tag-tool/internal/converter"
	"github.com/Yondondon/price-tag-tool/internal/storage"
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

type TemplateInfo struct {
	Cols        int     `json:"cols"`
	Rows        int     `json:"rows"`
	TagWidthMM  float64 `json:"tagWidthMm"`
	TagHeightMM float64 `json:"tagHeightMm"`
}

type PriceTagService struct{}

func New() *PriceTagService { return &PriceTagService{} }

// CalcGrid returns how many tags of the given size fit on a sheet.
func (s *PriceTagService) CalcGrid(w, h float64) GridInfo {
	cols, rows := converter.CalcGrid(w, h)
	return GridInfo{Cols: cols, Rows: rows}
}

// TemplateInfo describes the fixed template.
func (s *PriceTagService) TemplateInfo() TemplateInfo {
	l := converter.TemplateLayout()
	return TemplateInfo{Cols: l.Cols, Rows: l.Rows, TagWidthMM: l.CellW, TagHeightMM: l.CellH}
}

// Convert lays out the tags of the input PDF and saves the result next to it.
func (s *PriceTagService) Convert(req ConvertRequest) (ConvertResult, error) {
	res, err := convert(req)
	if err != nil {
		return ConvertResult{}, userError(err)
	}
	return res, nil
}

func convert(req ConvertRequest) (ConvertResult, error) {
	opts, err := buildOptions(req)
	if err != nil {
		return ConvertResult{}, err
	}

	input, err := storage.Read(req.InputPath)
	if err != nil {
		return ConvertResult{}, err
	}

	out, res, err := converter.Compose(context.Background(), input, opts)
	if err != nil {
		return ConvertResult{}, err
	}

	outPath, err := storage.WriteNextTo(req.InputPath, out)
	if err != nil {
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
		return converter.Options{Layout: converter.TemplateLayout()}, nil
	default:
		return converter.Options{}, errUnknownMode
	}
}

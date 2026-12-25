// Package service is the API the frontend calls through Wails bindings.
package service

import (
	"bytes"
	"context"

	"github.com/Yondondon/price-tag-tool/internal/converter"
	"github.com/Yondondon/price-tag-tool/internal/labels"
	"github.com/Yondondon/price-tag-tool/internal/storage"
)

const (
	ModeGrid     = "grid"
	ModeTemplate = "template"
)

const (
	Template3x7 = "3x7" // PDF input, one tag per page
	Template2x5 = "2x5" // .xlsx input, one label per cell
)

type ConvertRequest struct {
	InputPath   string  `json:"inputPath"`
	Mode        string  `json:"mode"`
	Template    string  `json:"template"`
	TagWidthMM  float64 `json:"tagWidthMm"`
	TagHeightMM float64 `json:"tagHeightMm"`
}

type ConvertResult struct {
	OutputPath  string `json:"outputPath"`
	Tags        int    `json:"tags"`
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

// TemplateInfo describes one of the fixed templates.
func (s *PriceTagService) TemplateInfo(template string) (TemplateInfo, error) {
	l, err := templateLayout(template)
	if err != nil {
		return TemplateInfo{}, err
	}
	return TemplateInfo{Cols: l.Cols, Rows: l.Rows, TagWidthMM: l.CellW, TagHeightMM: l.CellH}, nil
}

// ServiceShutdown is called by Wails when the application quits.
func (s *PriceTagService) ServiceShutdown() error { return labels.Close() }

// Convert lays out the tags of the input file and saves the result next to it.
func (s *PriceTagService) Convert(req ConvertRequest) (ConvertResult, error) {
	res, err := convert(req)
	if err != nil {
		return ConvertResult{}, userError(err, req.InputPath)
	}
	return res, nil
}

func convert(req ConvertRequest) (ConvertResult, error) {
	render := composePDF
	if req.Mode == ModeTemplate && req.Template == Template2x5 {
		render = renderLabels
	}
	out, res, err := render(context.Background(), req)
	if err != nil {
		return ConvertResult{}, err
	}

	res.OutputPath, err = storage.WriteNextTo(req.InputPath, out)
	if err != nil {
		return ConvertResult{}, err
	}
	return res, nil
}

func composePDF(ctx context.Context, req ConvertRequest) ([]byte, ConvertResult, error) {
	opts, err := buildOptions(req)
	if err != nil {
		return nil, ConvertResult{}, err
	}
	input, err := storage.ReadPDF(req.InputPath)
	if err != nil {
		return nil, ConvertResult{}, err
	}
	out, res, err := converter.Compose(ctx, input, opts)
	if err != nil {
		return nil, ConvertResult{}, err
	}
	return out, ConvertResult{Tags: res.InputPages, OutputPages: res.OutputPages, PerSheet: res.PerSheet}, nil
}

func renderLabels(ctx context.Context, req ConvertRequest) ([]byte, ConvertResult, error) {
	input, err := storage.ReadXLSX(req.InputPath)
	if err != nil {
		return nil, ConvertResult{}, err
	}
	out, res, err := labels.Render(ctx, bytes.NewReader(input))
	if err != nil {
		return nil, ConvertResult{}, err
	}
	perSheet := converter.Template2x5Layout().PerSheet()
	return out, ConvertResult{Tags: res.Labels, OutputPages: res.Sheets, PerSheet: perSheet}, nil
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
		l, err := templateLayout(req.Template)
		if err != nil {
			return converter.Options{}, err
		}
		return converter.Options{Layout: l}, nil
	default:
		return converter.Options{}, errUnknownMode
	}
}

func templateLayout(template string) (converter.Layout, error) {
	switch template {
	case Template3x7:
		return converter.Template3x7Layout(), nil
	case Template2x5:
		return converter.Template2x5Layout(), nil
	default:
		return converter.Layout{}, errUnknownTemplate
	}
}

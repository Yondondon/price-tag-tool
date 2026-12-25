package converter

import (
	"context"
	"errors"
	"fmt"
	"math"
)

var (
	ErrInvalidLayout = errors.New("invalid layout")
	ErrInvalidPDF    = errors.New("could not read PDF")
	ErrEncryptedPDF  = errors.New("PDF is password protected")
	ErrEmptyPDF      = errors.New("PDF has no pages")
	ErrCompose       = errors.New("could not compose pages")
)

type Options struct {
	Layout   Layout
	DrawGrid bool
}

type Result struct {
	InputPages  int
	OutputPages int
	PerSheet    int
}

// stamp is a source page placed on a sheet. Sheet and SrcPage start at 1;
// X and Y are in points from the bottom left corner.
type stamp struct {
	Sheet   int
	SrcPage int
	X, Y    float64
	Scale   float64
}

type dim struct{ W, H float64 }

// Compose places every page of the input PDF into its own cell of A4 sheets,
// scaled to fit and centred.
func Compose(ctx context.Context, input []byte, opts Options) ([]byte, Result, error) {
	l := opts.Layout
	perSheet := l.PerSheet()
	if perSheet <= 0 {
		return nil, Result{}, ErrInvalidLayout
	}

	dims, err := pageDims(ctx, input)
	if err != nil {
		return nil, Result{}, err
	}
	n := len(dims)
	if n == 0 {
		return nil, Result{}, ErrEmptyPDF
	}

	sheets := (n + perSheet - 1) / perSheet

	contents := make([][]byte, sheets)
	if opts.DrawGrid {
		for s := range sheets {
			used := min(perSheet, n-s*perSheet)
			contents[s] = contentStream(gridSegments(l, used))
		}
	}
	base := buildSheets(contents)

	pageH := MMToPt(PageHeightMM)
	cellW, cellH := MMToPt(l.CellW), MMToPt(l.CellH)

	stamps := make([]stamp, 0, n)
	for i, d := range dims {
		if d.W <= 0 || d.H <= 0 {
			return nil, Result{}, fmt.Errorf("%w: page %d has no size", ErrInvalidPDF, i+1)
		}
		row, col := l.Cell(i % perSheet)
		xMM, yMM := l.CellOrigin(row, col)

		scale := math.Min(cellW/d.W, cellH/d.H)
		w, h := d.W*scale, d.H*scale

		stamps = append(stamps, stamp{
			Sheet:   i/perSheet + 1,
			SrcPage: i + 1,
			X:       MMToPt(xMM) + (cellW-w)/2,
			Y:       pageH - MMToPt(yMM) - cellH + (cellH-h)/2,
			Scale:   scale,
		})
	}

	out, err := applyStamps(ctx, base, input, stamps)
	if err != nil {
		return nil, Result{}, fmt.Errorf("%w: %w", ErrCompose, err)
	}
	return out, Result{InputPages: n, OutputPages: sheets, PerSheet: perSheet}, nil
}

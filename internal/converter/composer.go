package converter

import (
	"context"
	"errors"
	"fmt"
	"math"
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

type stamp struct {
	Sheet   int
	SrcPage int
	X, Y    float64
	Scale   float64
}

type dim struct{ W, H float64 }

func Compose(ctx context.Context, input []byte, opts Options) ([]byte, Result, error) {
	l := opts.Layout
	perSheet := l.PerSheet()
	if perSheet <= 0 {
		return nil, Result{}, errors.New("incorrect layout")
	}

	dims, err := pageDims(ctx, input)
	if err != nil {
		return nil, Result{}, fmt.Errorf("could not read PDF: %w", err)
	}
	n := len(dims)
	if n == 0 {
		return nil, Result{}, errors.New("PDF is empty")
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

	pageH := mmToPt(PageHeightMM)
	cellW, cellH := mmToPt(l.CellW), mmToPt(l.CellH)

	stamps := make([]stamp, 0, n)
	for i, d := range dims {
		if d.W <= 0 || d.H <= 0 {
			return nil, Result{}, fmt.Errorf("size of page %d is 0", i+1)
		}
		row, col := l.Cell(i % perSheet)
		xMM, yMM := l.CellOrigin(row, col)

		scale := math.Min(cellW/d.W, cellH/d.H)
		w, h := d.W*scale, d.H*scale

		stamps = append(stamps, stamp{
			Sheet:   i/perSheet + 1,
			SrcPage: i + 1,
			X:       mmToPt(xMM) + (cellW-w)/2,
			Y:       pageH - mmToPt(yMM) - cellH + (cellH-h)/2,
			Scale:   scale,
		})
	}

	out, err := applyStamps(ctx, base, input, stamps)
	if err != nil {
		return nil, Result{}, fmt.Errorf("could not compose pages: %w", err)
	}
	return out, Result{InputPages: n, OutputPages: sheets, PerSheet: perSheet}, nil
}

package converter

import (
	"errors"
	"math"
)

const (
	PageWidthMM  = 210.0
	PageHeightMM = 297.0

	MarginTopMM    = 15.0
	MarginBottomMM = 15.0
	MarginSideMM   = 7.0

	AreaWidthMM  = PageWidthMM - 2*MarginSideMM
	AreaHeightMM = PageHeightMM - MarginTopMM - MarginBottomMM

	ptPerMM = 72.0 / 25.4

	eps = 1e-9
)

var (
	ErrInvalidSize = errors.New("price tag size must be a positive number")
	ErrTagTooLarge = errors.New("price tag is too large")
)

// Layout places equal cells on an A4 sheet. All sizes are in millimetres.
type Layout struct {
	Cols, Rows   int
	CellW, CellH float64
	GapX, GapY   float64
	MarginLeft   float64
	MarginTop    float64
}

func (l Layout) PerSheet() int { return l.Cols * l.Rows }

func (l Layout) Cell(idx int) (row, col int) { return idx / l.Cols, idx % l.Cols }

// CellOrigin returns the top left corner of a cell, measured from the top left of the sheet.
func (l Layout) CellOrigin(row, col int) (x, y float64) {
	x = l.MarginLeft + float64(col)*(l.CellW+l.GapX)
	y = l.MarginTop + float64(row)*(l.CellH+l.GapY)
	return x, y
}

// GridLayout fills the printable area with as many tags of the given size as fit.
func GridLayout(tagW, tagH float64) (Layout, error) {
	if !validSize(tagW, tagH) {
		return Layout{}, ErrInvalidSize
	}
	cols, rows := CalcGrid(tagW, tagH)
	if cols == 0 || rows == 0 {
		return Layout{}, ErrTagTooLarge
	}
	return Layout{
		Cols: cols, Rows: rows,
		CellW: tagW, CellH: tagH,
		MarginLeft: MarginSideMM, MarginTop: MarginTopMM,
	}, nil
}

// Template3x7Layout is a sheet of 21 labels.
func Template3x7Layout() Layout {
	return Layout{
		Cols: 3, Rows: 7,
		CellW: 63.5, CellH: 38.1,
		GapX:       2.75,
		MarginLeft: MarginSideMM, MarginTop: MarginTopMM,
	}
}

// Template2x5Layout is a sheet of 10 labels. The margins of the real sheet are
// 5/6 and 8/9 mm; the layout averages them to stay symmetric, so that the sheet
// can be put into the printer either way round.
func Template2x5Layout() Layout {
	return Layout{
		Cols: 2, Rows: 5,
		CellW: 96, CellH: 56,
		GapX:       6,
		MarginLeft: 6, MarginTop: 8.5,
	}
}

// CalcGrid returns how many tags fit, or zeros if the size is invalid.
func CalcGrid(tagW, tagH float64) (cols, rows int) {
	if !validSize(tagW, tagH) {
		return 0, 0
	}
	return int(math.Floor(AreaWidthMM/tagW + eps)), int(math.Floor(AreaHeightMM/tagH + eps))
}

func validSize(w, h float64) bool {
	for _, v := range []float64{w, h} {
		if v <= 0 || math.IsNaN(v) || math.IsInf(v, 0) {
			return false
		}
	}
	return true
}

// MMToPt converts millimetres to PDF points.
func MMToPt(mm float64) float64 { return mm * ptPerMM }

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

	templateCols  = 3
	templateRows  = 7
	templateCellW = 63.5
	templateCellH = 38.1
	templateGapX  = 2.75
	templateGapY  = 0.0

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

// TemplateLayout is the fixed 3x7 label sheet.
func TemplateLayout() Layout {
	return Layout{
		Cols: templateCols, Rows: templateRows,
		CellW: templateCellW, CellH: templateCellH,
		GapX: templateGapX, GapY: templateGapY,
		MarginLeft: MarginSideMM, MarginTop: MarginTopMM,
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

func mmToPt(mm float64) float64 { return mm * ptPerMM }

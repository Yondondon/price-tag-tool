package converter

import (
	"errors"
	"math"
	"testing"
)

func TestCalcGrid(t *testing.T) {
	tests := []struct {
		name       string
		w, h       float64
		cols, rows int
	}{
		{"default tag", 80, 60, 2, 4},
		{"exact fit", AreaWidthMM, AreaHeightMM, 1, 1},
		{"exact multiple survives float error", AreaWidthMM / 3, AreaHeightMM / 7, 3, 7},
		{"too wide", AreaWidthMM + 0.1, 60, 0, 4},
		{"too tall", 80, AreaHeightMM + 0.1, 2, 0},
		{"zero", 0, 60, 0, 0},
		{"negative", 80, -1, 0, 0},
		{"NaN", math.NaN(), 60, 0, 0},
		{"Inf", 80, math.Inf(1), 0, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cols, rows := CalcGrid(tt.w, tt.h)
			if cols != tt.cols || rows != tt.rows {
				t.Errorf("CalcGrid(%v, %v) = %d, %d; want %d, %d", tt.w, tt.h, cols, rows, tt.cols, tt.rows)
			}
		})
	}
}

func TestGridLayout(t *testing.T) {
	l, err := GridLayout(80, 60)
	if err != nil {
		t.Fatal(err)
	}
	if l.PerSheet() != 8 {
		t.Errorf("PerSheet() = %d, want 8", l.PerSheet())
	}

	if _, err := GridLayout(0, 60); !errors.Is(err, ErrInvalidSize) {
		t.Errorf("zero width: err = %v, want ErrInvalidSize", err)
	}
	if _, err := GridLayout(300, 60); !errors.Is(err, ErrTagTooLarge) {
		t.Errorf("too wide: err = %v, want ErrTagTooLarge", err)
	}
}

func TestTemplate3x7LayoutFitsPrintableArea(t *testing.T) {
	l := Template3x7Layout()
	if l.PerSheet() != 21 {
		t.Errorf("PerSheet() = %d, want 21", l.PerSheet())
	}

	x, y := l.CellOrigin(l.Rows-1, l.Cols-1)
	if right := x + l.CellW; right > PageWidthMM-MarginSideMM+eps {
		t.Errorf("last column ends at %v mm", right)
	}
	if bottom := y + l.CellH; bottom > PageHeightMM-MarginBottomMM+eps {
		t.Errorf("last row ends at %v mm", bottom)
	}
}

func TestTemplate2x5LayoutIsSymmetric(t *testing.T) {
	l := Template2x5Layout()
	if l.PerSheet() != 10 {
		t.Errorf("PerSheet() = %d, want 10", l.PerSheet())
	}
	x, y := l.CellOrigin(l.Rows-1, l.Cols-1)
	if right := PageWidthMM - x - l.CellW; math.Abs(right-l.MarginLeft) > eps {
		t.Errorf("right margin = %v mm, left = %v mm", right, l.MarginLeft)
	}
	if bottom := PageHeightMM - y - l.CellH; math.Abs(bottom-l.MarginTop) > eps {
		t.Errorf("bottom margin = %v mm, top = %v mm", bottom, l.MarginTop)
	}
}

func TestCellPositions(t *testing.T) {
	l := Template3x7Layout()
	row, col := l.Cell(4)
	if row != 1 || col != 1 {
		t.Fatalf("Cell(4) = %d, %d; want 1, 1", row, col)
	}
	x, y := l.CellOrigin(row, col)
	if math.Abs(x-73.25) > eps || math.Abs(y-53.1) > eps {
		t.Errorf("CellOrigin(1, 1) = %v, %v; want 73.25, 53.1", x, y)
	}
}

func TestGridSegmentsAreNotDuplicated(t *testing.T) {
	l, err := GridLayout(80, 60)
	if err != nil {
		t.Fatal(err)
	}
	// A cell has 4 sides; neighbours share one.
	for used, want := range map[int]int{0: 0, 1: 4, 2: 7, 3: 10, 4: 12, 8: 22} {
		segs := gridSegments(l, used)
		if len(segs) != want {
			t.Errorf("%d cells: %d segments, want %d", used, len(segs), want)
		}
		seen := map[segment]bool{}
		for _, s := range segs {
			if seen[s] {
				t.Errorf("%d cells: duplicate segment %v", used, s)
			}
			seen[s] = true
		}
	}
}

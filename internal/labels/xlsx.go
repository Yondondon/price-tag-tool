package labels

import (
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/xuri/excelize/v2"
)

type style struct{ bold bool }

type char struct {
	r     rune
	style style
}

type label struct {
	row   int // row in the spreadsheet, starting at 1
	chars []char
}

// readLabels returns every non-empty cell in column A of the first sheet.
func readLabels(r io.Reader) ([]label, error) {
	f, err := excelize.OpenReader(r)
	if errors.Is(err, excelize.ErrWorkbookFileFormat) {
		return nil, fmt.Errorf("%w: %w", ErrUnsupportedXLSX, err)
	}
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalidXLSX, err)
	}
	defer f.Close()

	sheet := f.GetSheetName(0)
	table, err := f.GetRows(sheet)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalidXLSX, err)
	}

	var labels []label
	for i, cells := range table {
		if len(cells) == 0 || strings.TrimSpace(cells[0]) == "" {
			continue
		}
		row := i + 1
		chars, err := readCell(f, sheet, fmt.Sprintf("A%d", row), cells[0])
		if err != nil {
			return nil, fmt.Errorf("%w: row %d: %w", ErrInvalidXLSX, row, err)
		}
		labels = append(labels, label{row: row, chars: chars})
	}
	if len(labels) == 0 {
		return nil, ErrEmpty
	}
	return labels, nil
}

func readCell(f *excelize.File, sheet, cell, value string) ([]char, error) {
	base, err := cellStyle(f, sheet, cell)
	if err != nil {
		return nil, err
	}
	runs, err := f.GetCellRichText(sheet, cell)
	if err != nil {
		return nil, err
	}
	if len(runs) == 0 {
		runs = []excelize.RichTextRun{{Text: value}}
	}

	var chars []char
	for _, run := range runs {
		st := base // a run without its own font inherits the cell style
		if run.Font != nil {
			st = style{bold: run.Font.Bold}
		}
		for _, r := range run.Text {
			switch r {
			case '\r':
			case '\t':
				chars = append(chars, char{' ', st})
			default:
				chars = append(chars, char{r, st})
			}
		}
	}
	return chars, nil
}

func cellStyle(f *excelize.File, sheet, cell string) (style, error) {
	id, err := f.GetCellStyle(sheet, cell)
	if err != nil {
		return style{}, err
	}
	s, err := f.GetStyle(id)
	if err != nil || s.Font == nil {
		return style{}, err
	}
	return style{bold: s.Font.Bold}, nil
}

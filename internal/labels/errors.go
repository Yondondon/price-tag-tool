package labels

import (
	"errors"
	"fmt"
	"strings"
)

var (
	ErrInvalidXLSX = errors.New("could not read the spreadsheet")
	// ErrUnsupportedXLSX means a password or the old .xls format: excelize does
	// not tell them apart.
	ErrUnsupportedXLSX = errors.New("spreadsheet is password protected or not an .xlsx")
	ErrEmpty           = errors.New("column A is empty")
	ErrFonts           = errors.New("could not install fonts")
	ErrCreate          = errors.New("could not create the PDF")
)

// Problem is a label that cannot be printed.
type Problem struct {
	Row     int    // row in the spreadsheet, starting at 1
	Missing []rune // characters no font has; if empty, the text does not fit
}

// ProblemsError lists every label that cannot be printed.
type ProblemsError struct{ Problems []Problem }

func (e *ProblemsError) Error() string {
	parts := make([]string, len(e.Problems))
	for i, p := range e.Problems {
		if len(p.Missing) > 0 {
			parts[i] = fmt.Sprintf("row %d: no glyphs for %q", p.Row, p.Missing)
		} else {
			parts[i] = fmt.Sprintf("row %d: text does not fit", p.Row)
		}
	}
	return strings.Join(parts, "; ")
}

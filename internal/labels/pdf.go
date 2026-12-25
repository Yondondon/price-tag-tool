// Package labels turns a spreadsheet of label texts into a PDF for sheets of
// self-adhesive labels.
package labels

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/font"

	"github.com/Yondondon/price-tag-tool/internal/converter"
)

// Distance from the label edge to the text, in millimetres.
const (
	paddingX = 4.0
	paddingY = 1.0
)

type Result struct {
	Labels int
	Sheets int
}

// The JSON page description api.Create expects.
type (
	pdfDoc struct {
		Paper  string             `json:"paper"`
		Origin string             `json:"origin"`
		Pages  map[string]pdfPage `json:"pages"`
	}
	pdfPage struct {
		Content pdfContent `json:"content"`
	}
	pdfContent struct {
		Texts []pdfText `json:"text,omitempty"`
	}
	pdfText struct {
		Value string     `json:"value"`
		Pos   [2]float64 `json:"pos"`
		Font  pdfFont    `json:"font"`
	}
	pdfFont struct {
		Name string  `json:"name"`
		Size float64 `json:"size"`
	}
)

// Render reads an .xlsx file and returns the finished PDF. If any label cannot
// be printed, it returns a *ProblemsError that lists all of them.
func Render(ctx context.Context, xlsx io.Reader) ([]byte, Result, error) {
	labels, err := readLabels(xlsx)
	if err != nil {
		return nil, Result{}, err
	}

	// Held to the end, so that the fonts are not removed while in use.
	mu.Lock()
	defer mu.Unlock()
	e, err := loadEngine(ctx)
	if err != nil {
		return nil, Result{}, err
	}

	doc, err := layoutDoc(labels, e.fonts)
	if err != nil {
		return nil, Result{}, err
	}
	data, err := json.Marshal(doc)
	if err != nil {
		return nil, Result{}, fmt.Errorf("%w: %w", ErrCreate, err)
	}

	var out bytes.Buffer
	if err := api.Create(ctx, nil, bytes.NewReader(data), &out, e.conf.Clone()); err != nil {
		// The OS may have cleaned the temporary directory; start afresh next time.
		return nil, Result{}, errors.Join(fmt.Errorf("%w: %w", ErrCreate, err), closeEngine())
	}
	return out.Bytes(), Result{Labels: len(labels), Sheets: len(doc.Pages)}, nil
}

func layoutDoc(labels []label, fonts fontSet) (pdfDoc, error) {
	l := converter.Template2x5Layout()
	textW := converter.MMToPt(l.CellW - 2*paddingX)
	textH := converter.MMToPt(l.CellH - 2*paddingY)

	doc := pdfDoc{Paper: "A4", Origin: "LowerLeft", Pages: map[string]pdfPage{}}
	var problems []Problem
	for i, lb := range labels {
		if missing := missingGlyphs(lb.chars, fonts); len(missing) > 0 {
			problems = append(problems, Problem{Row: lb.row, Missing: missing})
			continue
		}
		size, lines, ok := fit(lb.chars, fonts, textW, textH)
		if !ok {
			problems = append(problems, Problem{Row: lb.row})
			continue
		}

		xMM, yMM := l.CellOrigin(l.Cell(i % l.PerSheet()))
		x := converter.MMToPt(xMM + paddingX)
		midY := converter.MMToPt(converter.PageHeightMM - yMM - l.CellH/2)

		key := strconv.Itoa(i/l.PerSheet() + 1)
		page := doc.Pages[key]
		page.Content.Texts = append(page.Content.Texts, layoutLines(lines, fonts, size, x, midY)...)
		doc.Pages[key] = page
	}
	if len(problems) > 0 {
		return pdfDoc{}, &ProblemsError{Problems: problems}
	}
	return doc, nil
}

// layoutLines splits lines into fragments of one font each. The block is
// centred vertically on midY.
func layoutLines(lines [][]char, fonts fontSet, size, x, midY float64) []pdfText {
	var texts []pdfText
	regular := fonts[fontNames[style{}][0]]
	// From the top of a line to its baseline: capitals with descenders are centred.
	capH, desc := float64(regular.CapHeight)/1000, math.Abs(float64(regular.Descent))/1000
	ascent := ((lineSpacing-capH-desc)/2 + capH) * size
	baseline := midY + textHeight(len(lines), size)/2 - ascent

	for _, line := range lines {
		fragX := x
		for len(line) > 0 {
			name, n := nextFragment(line, fonts)
			var sb strings.Builder
			w := 0.0
			for _, c := range line[:n] {
				sb.WriteRune(c.r)
				w += fonts.width(c) * size
			}
			value := sb.String()
			if strings.HasSuffix(value, "%") {
				value += "%" // pdfcpu drops the last % of a series
			}
			if strings.TrimSpace(value) != "" {
				texts = append(texts, pdfText{
					Value: value,
					Pos:   [2]float64{fragX, baseline - baselineShift(fonts[name], size)},
					Font:  pdfFont{Name: name, Size: size},
				})
			}
			fragX += w
			line = line[n:]
		}
		baseline -= size * lineSpacing
	}
	return texts
}

// nextFragment returns the font and length of the first fragment of a line.
// A fragment also ends after % and \, because pdfcpu gives %p, %t, \n and the
// like a special meaning.
func nextFragment(line []char, fonts fontSet) (name string, n int) {
	name, _ = fonts.pick(line[0])
	for i := 1; i < len(line); i++ {
		prev := line[i-1].r
		next, _ := fonts.pick(line[i])
		if next != name || prev == '\\' || (prev == '%' && line[i].r != '%') {
			return name, i
		}
	}
	return name, len(line)
}

// baselineShift returns how far pdfcpu lifts the baseline above pos.y: the
// bottom of the font's bounding box, rounded up to a whole point.
func baselineShift(ttf font.TTFLight, size float64) float64 {
	return math.Ceil(-ttf.LLy * size / 1000)
}

func missingGlyphs(chars []char, fonts fontSet) []rune {
	var missing []rune
	for _, c := range chars {
		if _, ok := fonts.pick(c); !ok && c.r != '\n' && !slices.Contains(missing, c.r) {
			missing = append(missing, c.r)
		}
	}
	return missing
}

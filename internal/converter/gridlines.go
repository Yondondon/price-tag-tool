package converter

import (
	"bytes"
	"fmt"
)

const gridLineWidthPt = 0.25

type segment struct{ x1, y1, x2, y2 float64 }

// gridSegments returns the borders of the first used cells, each shared border once.
func gridSegments(l Layout, used int) []segment {
	type key struct{ r, c int }
	hSeen := map[key]bool{}
	vSeen := map[key]bool{}
	var segs []segment

	addH := func(r, c int) {
		k := key{r, c}
		if hSeen[k] {
			return
		}
		hSeen[k] = true
		x, y := l.CellOrigin(r, c)
		if r == l.Rows {
			_, y = l.CellOrigin(r-1, c)
			y += l.CellH
		}
		segs = append(segs, segment{x, y, x + l.CellW, y})
	}
	addV := func(r, c int) {
		k := key{r, c}
		if vSeen[k] {
			return
		}
		vSeen[k] = true
		x, y := l.CellOrigin(r, c)
		if c == l.Cols {
			x, _ = l.CellOrigin(r, c-1)
			x += l.CellW
		}
		segs = append(segs, segment{x, y, x, y + l.CellH})
	}

	for i := range used {
		r, c := l.Cell(i)
		addH(r, c)
		addH(r+1, c)
		addV(r, c)
		addV(r, c+1)
	}
	return segs
}

// contentStream draws segs as a PDF page content stream.
func contentStream(segs []segment) []byte {
	if len(segs) == 0 {
		return nil
	}
	pageH := mmToPt(PageHeightMM)
	var b bytes.Buffer
	fmt.Fprintf(&b, "q\n%.3f w\n2 J\n0 G\n", gridLineWidthPt)
	for _, s := range segs {
		fmt.Fprintf(&b, "%.3f %.3f m %.3f %.3f l S\n",
			mmToPt(s.x1), pageH-mmToPt(s.y1),
			mmToPt(s.x2), pageH-mmToPt(s.y2))
	}
	b.WriteString("Q\n")
	return b.Bytes()
}

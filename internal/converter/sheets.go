package converter

import (
	"bytes"
	"fmt"
)

const ptPerMM = 72.0 / 25.4

const gridLineWidthPt = 0.25

func mmToPt(mm float64) float64 { return mm * ptPerMM }

type segment struct{ x1, y1, x2, y2 float64 }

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

func buildSheets(contents [][]byte) []byte {
	w, h := mmToPt(PageWidthMM), mmToPt(PageHeightMM)
	n := len(contents)

	var out bytes.Buffer
	offsets := make([]int, 0, 2+2*n)
	obj := func(body string) {
		offsets = append(offsets, out.Len())
		fmt.Fprintf(&out, "%d 0 obj\n%s\nendobj\n", len(offsets), body)
	}

	out.WriteString("%PDF-1.4\n")
	obj("<< /Type /Catalog /Pages 2 0 R >>")

	kids := make([]byte, 0, n*8)
	for i := range n {
		kids = append(kids, fmt.Sprintf("%d 0 R ", 3+2*i)...)
	}
	obj(fmt.Sprintf("<< /Type /Pages /Count %d /Kids [%s] >>", n, kids))

	for i := range n {
		pageNr := 3 + 2*i
		obj(fmt.Sprintf(
			"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 %.3f %.3f] /Resources << >> /Contents %d 0 R >>",
			w, h, pageNr+1))

		offsets = append(offsets, out.Len())
		fmt.Fprintf(&out, "%d 0 obj\n<< /Length %d >>\nstream\n", len(offsets), len(contents[i]))
		out.Write(contents[i])
		out.WriteString("endstream\nendobj\n")
	}

	xref := out.Len()
	fmt.Fprintf(&out, "xref\n0 %d\n0000000000 65535 f \n", len(offsets)+1)
	for _, off := range offsets {
		fmt.Fprintf(&out, "%010d 00000 n \n", off)
	}
	fmt.Fprintf(&out, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(offsets)+1, xref)
	return out.Bytes()
}

package converter

import (
	"bytes"
	"fmt"
)

// buildSheets builds a PDF with one A4 page per content stream; nil gives a blank page.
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

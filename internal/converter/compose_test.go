package converter

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"math"
	"testing"

	"github.com/pdfcpu/pdfcpu/pkg/api"
)

// testPDF builds a minimal PDF with one page per given size (in points).
func testPDF(sizes ...dim) []byte {
	var out bytes.Buffer
	var offsets []int
	obj := func(body string) {
		offsets = append(offsets, out.Len())
		fmt.Fprintf(&out, "%d 0 obj\n%s\nendobj\n", len(offsets), body)
	}

	out.WriteString("%PDF-1.4\n")
	obj("<< /Type /Catalog /Pages 2 0 R >>")
	var kids bytes.Buffer
	for i := range sizes {
		fmt.Fprintf(&kids, "%d 0 R ", 3+2*i)
	}
	obj(fmt.Sprintf("<< /Type /Pages /Count %d /Kids [%s] >>", len(sizes), kids.String()))
	for i, s := range sizes {
		obj(fmt.Sprintf("<< /Type /Page /Parent 2 0 R /MediaBox [0 0 %g %g] /Resources << >> /Contents %d 0 R >>", s.W, s.H, 4+2*i))
		content := "1 0 0 rg 5 5 10 10 re f\n"
		obj(fmt.Sprintf("<< /Length %d >>\nstream\n%sendstream", len(content), content))
	}

	xref := out.Len()
	fmt.Fprintf(&out, "xref\n0 %d\n0000000000 65535 f \n", len(offsets)+1)
	for _, off := range offsets {
		fmt.Fprintf(&out, "%010d 00000 n \n", off)
	}
	fmt.Fprintf(&out, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(offsets)+1, xref)
	return out.Bytes()
}

func samePages(n int) []dim {
	sizes := make([]dim, n)
	for i := range sizes {
		sizes[i] = dim{W: 226.772, H: 170.079}
	}
	return sizes
}

func TestCompose(t *testing.T) {
	grid, err := GridLayout(80, 60)
	if err != nil {
		t.Fatal(err)
	}
	gridOpts := Options{Layout: grid, DrawGrid: true}
	templateOpts := Options{Layout: Template3x7Layout()}

	tests := []struct {
		name   string
		sizes  []dim
		opts   Options
		sheets int
	}{
		{"grid, one tag", samePages(1), gridOpts, 1},
		{"grid, full sheet", samePages(8), gridOpts, 1},
		{"grid, one over", samePages(9), gridOpts, 2},
		{"template, full sheet", samePages(21), templateOpts, 1},
		{"template, one over", samePages(22), templateOpts, 2},
		{"mixed sizes", []dim{{W: 200, H: 100}, {W: 100, H: 200}, {W: 595, H: 842}}, templateOpts, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			out, res, err := Compose(ctx, testPDF(tt.sizes...), tt.opts)
			if err != nil {
				t.Fatal(err)
			}
			want := Result{InputPages: len(tt.sizes), OutputPages: tt.sheets, PerSheet: tt.opts.Layout.PerSheet()}
			if res != want {
				t.Errorf("result = %+v, want %+v", res, want)
			}

			dims, err := pageDims(ctx, out)
			if err != nil {
				t.Fatalf("output is not a readable PDF: %v", err)
			}
			if len(dims) != tt.sheets {
				t.Fatalf("output has %d pages, want %d", len(dims), tt.sheets)
			}
			for i, d := range dims {
				if math.Abs(d.W-MMToPt(PageWidthMM)) > 0.01 || math.Abs(d.H-MMToPt(PageHeightMM)) > 0.01 {
					t.Errorf("sheet %d is %v x %v pt, want A4", i+1, d.W, d.H)
				}
			}
		})
	}
}

func encrypted(t *testing.T, pdf []byte) []byte {
	t.Helper()
	c := conf.Clone()
	c.UserPW, c.OwnerPW = "user", "owner"
	var out bytes.Buffer
	if err := api.Encrypt(context.Background(), bytes.NewReader(pdf), &out, c); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

func TestComposeErrors(t *testing.T) {
	tests := []struct {
		name  string
		input []byte
		opts  Options
		want  error
	}{
		{"not a PDF", []byte("hello"), Options{Layout: Template3x7Layout()}, ErrInvalidPDF},
		{"empty input", nil, Options{Layout: Template3x7Layout()}, ErrInvalidPDF},
		{"password protected", encrypted(t, testPDF(samePages(1)...)), Options{Layout: Template3x7Layout()}, ErrEncryptedPDF},
		{"empty layout", testPDF(samePages(1)...), Options{}, ErrInvalidLayout},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, _, err := Compose(context.Background(), tt.input, tt.opts); !errors.Is(err, tt.want) {
				t.Errorf("error = %v, want %v", err, tt.want)
			}
		})
	}
}

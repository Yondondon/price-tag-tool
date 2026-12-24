package converter

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/types"
)

var conf = model.NewStatelessConfiguration()

func init() {
	// conf does not reach the code that reads stamp PDFs: it uses the default
	// configuration, which pdfcpu would create in the user's config dir.
	model.ConfigPath = "disable"
}

func pageDims(ctx context.Context, pdf []byte) ([]dim, error) {
	dims, err := api.PageDims(ctx, bytes.NewReader(pdf), conf)
	if errors.Is(err, pdfcpu.ErrWrongPassword) || errors.Is(err, pdfcpu.ErrEncrypted) {
		return nil, fmt.Errorf("%w: %w", ErrEncryptedPDF, err)
	}
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalidPDF, err)
	}

	out := make([]dim, len(dims))
	for i, d := range dims {
		out[i] = dim{W: d.Width, H: d.Height}
	}
	return out, nil
}

// splitPages returns every page of pdf as a PDF of its own.
func splitPages(ctx context.Context, pdf []byte) (map[int][]byte, error) {
	pages := make(map[int][]byte)
	err := api.ExtractPages(ctx, bytes.NewReader(pdf), nil, func(r io.Reader, pageNr int) error {
		page, err := io.ReadAll(r)
		pages[pageNr] = page
		return err
	}, conf)
	return pages, err
}

// applyStamps draws pages of src on the sheets of base.
func applyStamps(ctx context.Context, base, src []byte, stamps []stamp) ([]byte, error) {
	// pdfcpu parses the whole source PDF again for every stamp, so give each
	// stamp only the page it needs.
	pages, err := splitPages(ctx, src)
	if err != nil {
		return nil, err
	}

	bySheet := make(map[int][]*model.Watermark)
	for _, s := range stamps {
		desc := fmt.Sprintf("pos:bl, off:%.4f %.4f, scale:%.6f abs, rot:0", s.X, s.Y, s.Scale)
		wm, err := api.PDFWatermarkForReadSeeker(
			ctx, bytes.NewReader(pages[s.SrcPage]), 1, desc, true, false, types.POINTS,
		)
		if err != nil {
			return nil, fmt.Errorf("page %d: %w", s.SrcPage, err)
		}
		bySheet[s.Sheet] = append(bySheet[s.Sheet], wm)
	}

	var stamped bytes.Buffer
	if err := api.AddWatermarksSliceMap(ctx, bytes.NewReader(base), &stamped, bySheet, conf); err != nil {
		return nil, err
	}

	// Every stamp brings its own copy of fonts and images; merge the duplicates.
	var out bytes.Buffer
	if err := api.Optimize(ctx, bytes.NewReader(stamped.Bytes()), &out, conf, nil); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

package converter

import (
	"bytes"
	"context"
	"errors"
	"fmt"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/types"
)

var conf *model.Configuration

func init() {
	var err error

	conf, err = api.LoadConfiguration(api.ConfigurationOptions{
		Mode: api.ConfigurationModeStateless,
	})
	if err != nil {
		panic(fmt.Errorf("initialize pdfcpu configuration: %w", err))
	}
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

func applyStamps(ctx context.Context, base, src []byte, stamps []stamp) ([]byte, error) {
	m := make(map[int][]*model.Watermark)

	for _, s := range stamps {
		desc := fmt.Sprintf(
			"pos:bl, off:%.4f %.4f, scale:%.6f abs, rot:0",
			s.X, s.Y, s.Scale,
		)

		wm, err := api.PDFWatermarkForReadSeeker(
			ctx,
			bytes.NewReader(src),
			s.SrcPage,
			desc,
			true,
			false,
			types.POINTS,
		)
		if err != nil {
			return nil, fmt.Errorf("page %d: %w", s.SrcPage, err)
		}

		m[s.Sheet] = append(m[s.Sheet], wm)
	}

	var out bytes.Buffer

	if err := api.AddWatermarksSliceMap(
		ctx,
		bytes.NewReader(base),
		&out,
		m,
		conf,
	); err != nil {
		return nil, err
	}

	return out.Bytes(), nil
}

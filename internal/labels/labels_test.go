package labels

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"math"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	pdffont "github.com/pdfcpu/pdfcpu/pkg/pdfcpu/font"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
	"github.com/xuri/excelize/v2"

	"github.com/Yondondon/price-tag-tool/internal/converter"
)

// sheet builds an .xlsx; fill gets the file and the name of its first sheet.
func sheet(t *testing.T, fill func(f *excelize.File, sheet string)) []byte {
	t.Helper()
	f := excelize.NewFile()
	defer f.Close()
	fill(f, f.GetSheetName(0))
	var out bytes.Buffer
	if err := f.Write(&out); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

// column builds an .xlsx with the values in column A.
func column(t *testing.T, values ...any) []byte {
	t.Helper()
	return sheet(t, func(f *excelize.File, sheet string) {
		for i, v := range values {
			must(t, f.SetCellValue(sheet, fmt.Sprintf("A%d", i+1), v))
		}
	})
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func text(chars []char) string {
	var sb strings.Builder
	for _, c := range chars {
		sb.WriteRune(c.r)
	}
	return sb.String()
}

func testFonts(t *testing.T) fontSet {
	t.Helper()
	mu.Lock()
	defer mu.Unlock()
	e, err := loadEngine(context.Background())
	must(t, err)
	return e.fonts
}

// embeddedFonts returns the names of the fonts in a PDF and fails if any of
// them is not embedded.
func embeddedFonts(t *testing.T, pdf []byte) []string {
	t.Helper()
	ctx, err := api.ReadValidateAndOptimize(context.Background(), bytes.NewReader(pdf), model.NewStatelessConfiguration(), nil)
	must(t, err)
	var names []string
	for objNr, f := range ctx.Optimize.FontObjects {
		embedded, err := pdffont.Embedded(ctx.XRefTable, f.FontDict, objNr)
		must(t, err)
		if !embedded {
			t.Errorf("%s is not embedded", f.FontName)
		}
		names = append(names, f.FontName)
	}
	return names
}

func hasFont(names []string, want string) bool {
	return slices.ContainsFunc(names, func(n string) bool { return strings.Contains(n, want) })
}

func TestMain(m *testing.M) {
	defer Close()
	m.Run()
}

func TestReadLabels(t *testing.T) {
	xlsx := sheet(t, func(f *excelize.File, s string) {
		must(t, f.SetCellValue(s, "A2", "one"))
		must(t, f.SetCellValue(s, "B2", "ignored"))
		must(t, f.SetCellValue(s, "A3", "   "))
		must(t, f.SetCellValue(s, "B4", "ignored"))
		must(t, f.SetCellValue(s, "A6", "a\r\nb\tc"))
		must(t, f.SetCellValue(s, "A7", 1234.5))
		format := "dd.mm.yyyy"
		date, err := f.NewStyle(&excelize.Style{CustomNumFmt: &format})
		must(t, err)
		must(t, f.SetCellValue(s, "A8", time.Date(2026, 12, 25, 0, 0, 0, 0, time.UTC)))
		must(t, f.SetCellStyle(s, "A8", "A8", date))
		other, err := f.NewSheet("Other")
		must(t, err)
		f.SetActiveSheet(other)
		must(t, f.SetCellValue("Other", "A1", "ignored"))
	})
	got, err := readLabels(bytes.NewReader(xlsx))
	must(t, err)

	type row struct {
		n    int
		text string
	}
	var rows []row
	for _, l := range got {
		rows = append(rows, row{l.row, text(l.chars)})
	}
	want := []row{{2, "one"}, {6, "a\nb c"}, {7, "1234.5"}, {8, "25.12.2026"}}
	if !reflect.DeepEqual(rows, want) {
		t.Errorf("labels = %+v, want %+v", rows, want)
	}
}

func TestBold(t *testing.T) {
	xlsx := sheet(t, func(f *excelize.File, s string) {
		bold, err := f.NewStyle(&excelize.Style{Font: &excelize.Font{Bold: true}})
		must(t, err)
		italic, err := f.NewStyle(&excelize.Style{Font: &excelize.Font{Italic: true}})
		must(t, err)

		must(t, f.SetCellValue(s, "A1", "ab"))
		must(t, f.SetCellStyle(s, "A1", "A1", bold))
		must(t, f.SetCellValue(s, "A2", "ab"))
		must(t, f.SetCellStyle(s, "A2", "A2", italic))
		must(t, f.SetCellRichText(s, "A3", []excelize.RichTextRun{
			{Text: "a", Font: &excelize.Font{Bold: true}}, {Text: "b", Font: &excelize.Font{}},
		}))
		// A run without a font follows the cell; one with a font does not.
		must(t, f.SetCellRichText(s, "A4", []excelize.RichTextRun{
			{Text: "a"}, {Text: "b", Font: &excelize.Font{Italic: true}},
		}))
		must(t, f.SetCellStyle(s, "A4", "A4", bold))
	})
	got, err := readLabels(bytes.NewReader(xlsx))
	must(t, err)

	want := [][2]bool{{true, true}, {false, false}, {true, false}, {true, false}}
	if len(got) != len(want) {
		t.Fatalf("%d labels, want %d", len(got), len(want))
	}
	for i, l := range got {
		if b := [2]bool{l.chars[0].style.bold, l.chars[1].style.bold}; b != want[i] {
			t.Errorf("row %d: bold = %v, want %v", l.row, b, want[i])
		}
	}
}

func TestReadErrors(t *testing.T) {
	ole := append([]byte{0xD0, 0xCF, 0x11, 0xE0, 0xA1, 0xB1, 0x1A, 0xE1}, make([]byte, 600)...)
	for name, tt := range map[string]struct {
		input []byte
		want  error
	}{
		"not a spreadsheet": {[]byte("hello, not a zip"), ErrInvalidXLSX},
		"empty file":        {nil, ErrInvalidXLSX},
		"password or .xls":  {ole, ErrUnsupportedXLSX},
		"no labels":         {column(t, "", "  "), ErrEmpty},
	} {
		t.Run(name, func(t *testing.T) {
			if _, _, err := Render(context.Background(), bytes.NewReader(tt.input)); !errors.Is(err, tt.want) {
				t.Errorf("error = %v, want %v", err, tt.want)
			}
		})
	}
}

func TestRender(t *testing.T) {
	const eleven = 11
	var dense, sparse []any
	for i := range eleven {
		dense = append(dense, fmt.Sprintf("Етикетка %d", i))
		sparse = append(sparse, fmt.Sprintf("Етикетка %d", i), "", nil)
	}
	for name, values := range map[string][]any{"dense": dense, "with empty rows": sparse} {
		t.Run(name, func(t *testing.T) {
			pdf, res, err := Render(context.Background(), bytes.NewReader(column(t, values...)))
			must(t, err)
			if want := (Result{Labels: eleven, Sheets: 2}); res != want {
				t.Errorf("result = %+v, want %+v", res, want)
			}
			conf := model.NewStatelessConfiguration()
			must(t, api.Validate(context.Background(), bytes.NewReader(pdf), conf, nil))
			n, err := api.PageCount(context.Background(), bytes.NewReader(pdf), conf)
			must(t, err)
			if n != 2 {
				t.Errorf("%d pages, want 2", n)
			}
		})
	}
}

func TestFontsAreEmbedded(t *testing.T) {
	xlsx := sheet(t, func(f *excelize.File, s string) {
		must(t, f.SetCellRichText(s, "A1", []excelize.RichTextRun{
			{Text: "іїєґ ІЇЄҐ", Font: &excelize.Font{Bold: true}},
			{Text: " іїєґ 株式会社グッドスマイル", Font: &excelize.Font{}},
		}))
	})
	pdf, _, err := Render(context.Background(), bytes.NewReader(xlsx))
	must(t, err)
	names := embeddedFonts(t, pdf)
	for _, want := range []string{"NotoSans-Bold", "NotoSans-Regular", "MPLUS1p-Regular"} {
		if !hasFont(names, want) {
			t.Errorf("fonts = %v, want %s among them", names, want)
		}
	}

	pdf, _, err = Render(context.Background(), bytes.NewReader(column(t, "plain")))
	must(t, err)
	if names := embeddedFonts(t, pdf); hasFont(names, "Bold") {
		t.Errorf("plain text uses %v", names)
	}
}

func TestProblemsAreCollected(t *testing.T) {
	huge := strings.Repeat("дуже довгий текст ", 400)
	pdf, _, err := Render(context.Background(), bytes.NewReader(column(t, "fine", huge, "", "smile 😀😀")))
	var problems *ProblemsError
	if !errors.As(err, &problems) {
		t.Fatalf("error = %v, want a ProblemsError", err)
	}
	want := []Problem{{Row: 2}, {Row: 4, Missing: []rune{'😀'}}}
	if !reflect.DeepEqual(problems.Problems, want) {
		t.Errorf("problems = %+v, want %+v", problems.Problems, want)
	}
	if pdf != nil {
		t.Error("got a PDF together with an error")
	}
}

func TestPositions(t *testing.T) {
	fonts := testFonts(t)
	word := []char{{r: 'H'}}
	doc, err := layoutDoc([]label{{1, word}, {2, word}, {3, word}}, fonts)
	must(t, err)
	texts := doc.Pages["1"].Content.Texts
	for i, wantMM := range []float64{10, 112, 10} {
		if got := texts[i].Pos[0]; math.Abs(got-converter.MMToPt(wantMM)) > 1e-6 {
			t.Errorf("label %d starts at %v pt, want %v mm", i, got, wantMM)
		}
		if texts[i].Font.Size != maxFontSize {
			t.Errorf("label %d: font size %v, want %v", i, texts[i].Font.Size, maxFontSize)
		}
	}
	if d := texts[0].Pos[1] - texts[2].Pos[1]; math.Abs(d-converter.MMToPt(56)) > 1e-6 {
		t.Errorf("rows are %v pt apart, want 56 mm", d)
	}
}

// pdfcpu would replace %p, %t and \n inside a fragment.
func TestSpecialCharactersAreSplit(t *testing.T) {
	fonts := testFonts(t)
	var line []char
	for _, r := range `50%product 100%% %P %t C:\new` {
		line = append(line, char{r: r})
	}
	var got []string
	for _, f := range layoutLines([][]char{line}, fonts, 10, 0, 0) {
		got = append(got, f.Value)
	}
	want := []string{"50%%", "product 100%%%", " %%", "P %%", `t C:\`, "new"}
	if !slices.Equal(got, want) {
		t.Errorf("fragments = %q, want %q", got, want)
	}
}

func TestWrap(t *testing.T) {
	fonts := testFonts(t)
	chars := func(s string) (out []char) {
		for _, r := range s {
			out = append(out, char{r: r})
		}
		return out
	}
	width := func(s string) (w float64) {
		for _, c := range chars(s) {
			w += fonts.width(c)
		}
		return w
	}
	for _, tt := range []struct {
		name, in string
		width    float64
		want     []string
		broken   bool
	}{
		{"at spaces", "aa bb cc", width("aa bb") + 0.01, []string{"aa bb", "cc"}, false},
		{"trailing spaces are not counted", "aa   aa", width("aa") + 0.01, []string{"aa", "aa"}, false},
		{"no-break space", "a b\u00a0c", width("a b") + 0.01, []string{"a", "b\u00a0c"}, false},
		{"empty lines", "\n\na\n\nb\n \n", 10, []string{"a", "", "b"}, false},
		{"Japanese", "株式会社", 2.01, []string{"株式", "会社"}, false},
		{"no small kana at line start", "株式ッ社", 2.01, []string{"株", "式ッ", "社"}, false},
		{"no bracket at line end", "株「会社", 2.01, []string{"株", "「会", "社"}, false},
		{"long word", "aaaa", width("aa") + 0.01, []string{"aa", "aa"}, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			lines, broken := wrap(chars(tt.in), fonts, tt.width)
			var got []string
			for _, l := range lines {
				got = append(got, text(l))
			}
			if !slices.Equal(got, tt.want) || broken != tt.broken {
				t.Errorf("wrap = %q, %v; want %q, %v", got, broken, tt.want, tt.broken)
			}
		})
	}
}

// The two packages share pdfcpu, whose configuration can be global.
func TestRenderDoesNotAffectConverter(t *testing.T) {
	ctx := context.Background()
	xlsx := column(t, "текст")
	opts := converter.Options{Layout: converter.Template3x7Layout()}

	src, _, err := Render(ctx, bytes.NewReader(xlsx))
	must(t, err)
	before := model.NewDefaultConfiguration()
	if _, available := before.UserFontStore(); available {
		t.Error("the default configuration has a font directory")
	}

	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			if _, _, err := Render(ctx, bytes.NewReader(xlsx)); err != nil {
				t.Error(err)
			}
		})
		wg.Go(func() {
			if _, _, err := converter.Compose(ctx, src, opts); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
}

func TestRenderAfterClose(t *testing.T) {
	xlsx := column(t, "текст")
	for range 2 {
		if _, _, err := Render(context.Background(), bytes.NewReader(xlsx)); err != nil {
			t.Fatal(err)
		}
		must(t, Close())
	}
}

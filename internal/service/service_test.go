package service

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/xuri/excelize/v2"

	"github.com/Yondondon/price-tag-tool/internal/converter"
	"github.com/Yondondon/price-tag-tool/internal/labels"
)

func TestMain(m *testing.M) {
	defer labels.Close()
	m.Run()
}

// writeXLSX saves a spreadsheet with the values in column A.
func writeXLSX(t *testing.T, dir, name string, values ...string) string {
	t.Helper()
	f := excelize.NewFile()
	defer f.Close()
	for i, v := range values {
		if err := f.SetCellValue(f.GetSheetName(0), fmt.Sprintf("A%d", i+1), v); err != nil {
			t.Fatal(err)
		}
	}
	path := filepath.Join(dir, name)
	if err := f.SaveAs(path); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestConvertErrorsAreReadable(t *testing.T) {
	dir := t.TempDir()
	broken := filepath.Join(dir, "broken.pdf")
	brokenXLSX := filepath.Join(dir, "broken.xlsx")
	for _, path := range []string{broken, brokenXLSX} {
		if err := os.WriteFile(path, []byte("not a real document"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	empty := writeXLSX(t, dir, "empty.xlsx")
	bad := writeXLSX(t, dir, "bad.xlsx", "ok", strings.Repeat("дуже довгий текст ", 400), "a😀")

	pdf := func(path string) ConvertRequest {
		return ConvertRequest{Mode: ModeTemplate, Template: Template3x7, InputPath: path}
	}
	xlsx := func(path string) ConvertRequest {
		return ConvertRequest{Mode: ModeTemplate, Template: Template2x5, InputPath: path}
	}

	tests := []struct {
		name string
		req  ConvertRequest
		want string
	}{
		{"no file", pdf(""), "Файл не вибрано."},
		{"wrong type", pdf("a.txt"), "Потрібен файл у форматі PDF."},
		{"missing", pdf(filepath.Join(dir, "no.pdf")), "Файл не знайдено. Можливо, його перемістили або видалили."},
		{"broken", pdf(broken), "Не вдалося прочитати PDF. Можливо, файл пошкоджено."},
		{"xlsx for 3x7", pdf(empty), "Потрібен файл у форматі PDF."},
		{"zero size", ConvertRequest{Mode: ModeGrid, InputPath: broken}, "Ширина й висота цінника мають бути більшими за 0."},
		{"too large", ConvertRequest{Mode: ModeGrid, InputPath: broken, TagWidthMM: 500, TagHeightMM: 60}, "Цінник не вміщується на аркуш A4."},
		{"unknown mode", ConvertRequest{Mode: "?", InputPath: broken}, "Не вдалося виконати конвертацію."},
		{"unknown template", ConvertRequest{Mode: ModeTemplate, Template: "?", InputPath: broken}, "Не вдалося виконати конвертацію."},
		{"no file for 2x5", xlsx(""), "Файл не вибрано."},
		{"PDF for 2x5", xlsx(broken), "Потрібен файл у форматі .xlsx."},
		{"broken xlsx", xlsx(brokenXLSX), "Не вдалося прочитати таблицю. Можливо, файл пошкоджено."},
		{"no labels", xlsx(empty), "empty.xlsx: колонка A порожня"},
		{"bad labels", xlsx(bad), "рядок 2: текст не влазить навіть на 5 pt\n" +
			"рядок 3: у шрифті немає символів '😀' (U+1F600)"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := New().Convert(tt.req)
			if err == nil || err.Error() != tt.want {
				t.Errorf("error = %v, want %q", err, tt.want)
			}
		})
	}

	if left, _ := filepath.Glob(filepath.Join(dir, "*_converted*")); len(left) > 0 {
		t.Errorf("files left after errors: %v", left)
	}
}

func TestConvertLabels(t *testing.T) {
	dir := t.TempDir()
	input := writeXLSX(t, dir, "Labels.xlsx", "один", "два")
	got, err := New().Convert(ConvertRequest{Mode: ModeTemplate, Template: Template2x5, InputPath: input})
	if err != nil {
		t.Fatal(err)
	}
	want := ConvertResult{OutputPath: filepath.Join(dir, "Labels_converted.pdf"), Tags: 2, OutputPages: 1, PerSheet: 10}
	if got != want {
		t.Errorf("result = %+v, want %+v", got, want)
	}
	if _, err := os.Stat(got.OutputPath); err != nil {
		t.Error(err)
	}
}

func TestTemplateInfoMatchesLayout(t *testing.T) {
	for template, layout := range map[string]converter.Layout{
		Template3x7: converter.Template3x7Layout(),
		Template2x5: converter.Template2x5Layout(),
	} {
		info, err := New().TemplateInfo(template)
		if err != nil {
			t.Fatal(err)
		}
		if info.Cols*info.Rows != layout.PerSheet() {
			t.Errorf("TemplateInfo(%q) = %+v does not match the layout", template, info)
		}
	}
	if _, err := New().TemplateInfo("?"); err == nil {
		t.Error("unknown template: no error")
	}
}

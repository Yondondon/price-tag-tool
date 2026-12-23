package service

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Yondondon/price-tag-tool/internal/converter"
)

func TestConvertErrorsAreReadable(t *testing.T) {
	dir := t.TempDir()
	broken := filepath.Join(dir, "broken.pdf")
	if err := os.WriteFile(broken, []byte("not a pdf"), 0o644); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name string
		req  ConvertRequest
		want string
	}{
		{"no file", ConvertRequest{Mode: ModeTemplate}, "Файл не вибрано."},
		{"wrong type", ConvertRequest{Mode: ModeTemplate, InputPath: "a.txt"}, "Потрібен файл у форматі PDF."},
		{"missing", ConvertRequest{Mode: ModeTemplate, InputPath: filepath.Join(dir, "no.pdf")}, "Файл не знайдено. Можливо, його перемістили або видалили."},
		{"broken", ConvertRequest{Mode: ModeTemplate, InputPath: broken}, "Не вдалося прочитати PDF. Можливо, файл пошкоджено."},
		{"zero size", ConvertRequest{Mode: ModeGrid, InputPath: broken}, "Ширина й висота цінника мають бути більшими за 0."},
		{"too large", ConvertRequest{Mode: ModeGrid, InputPath: broken, TagWidthMM: 500, TagHeightMM: 60}, "Цінник не вміщується на аркуш A4."},
		{"unknown mode", ConvertRequest{Mode: "?", InputPath: broken}, "Не вдалося виконати конвертацію."},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := New().Convert(tt.req)
			if err == nil || err.Error() != tt.want {
				t.Errorf("error = %v, want %q", err, tt.want)
			}
		})
	}
}

func TestTemplateInfoMatchesLayout(t *testing.T) {
	info := New().TemplateInfo()
	if info.Cols*info.Rows != converter.TemplateLayout().PerSheet() {
		t.Errorf("TemplateInfo() = %+v does not match the layout", info)
	}
}

package service

import (
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"path/filepath"
	"strings"

	"github.com/Yondondon/price-tag-tool/internal/converter"
	"github.com/Yondondon/price-tag-tool/internal/labels"
	"github.com/Yondondon/price-tag-tool/internal/storage"
)

var (
	errUnknownMode     = errors.New("unknown mode")
	errUnknownTemplate = errors.New("unknown template")
)

// userMessages maps errors to the text shown in the UI. The first match wins.
var userMessages = []struct {
	err  error
	text string
}{
	{storage.ErrNotSelected, "Файл не вибрано."},
	{storage.ErrNotPDF, "Потрібен файл у форматі PDF."},
	{storage.ErrNotXLSX, "Потрібен файл у форматі .xlsx."},
	{storage.ErrWrite, "Не вдалося зберегти результат. Перевірте вільне місце та доступ до папки з файлом."},
	{fs.ErrNotExist, "Файл не знайдено. Можливо, його перемістили або видалили."},
	{fs.ErrPermission, "Немає доступу до файлу."},
	{storage.ErrRead, "Не вдалося прочитати файл."},
	{converter.ErrInvalidSize, "Ширина й висота цінника мають бути більшими за 0."},
	{converter.ErrTagTooLarge, "Цінник не вміщується на аркуш A4."},
	{converter.ErrEncryptedPDF, "PDF захищено паролем. Зніміть захист і спробуйте ще раз."},
	{converter.ErrEmptyPDF, "У PDF немає сторінок."},
	{converter.ErrInvalidPDF, "Не вдалося прочитати PDF. Можливо, файл пошкоджено."},
	{labels.ErrUnsupportedXLSX, "Не вдалося відкрити таблицю: її захищено паролем або збережено в старому форматі .xls. Збережіть її як .xlsx без пароля."},
	{labels.ErrInvalidXLSX, "Не вдалося прочитати таблицю. Можливо, файл пошкоджено."},
}

// userError logs the technical cause and returns the message for the user.
func userError(err error, inputPath string) error {
	slog.Error("conversion failed", "error", err)

	var problems *labels.ProblemsError
	if errors.As(err, &problems) {
		return errors.New(problemsText(problems.Problems))
	}
	if errors.Is(err, labels.ErrEmpty) {
		return fmt.Errorf("%s: колонка A порожня", filepath.Base(inputPath))
	}
	for _, m := range userMessages {
		if errors.Is(err, m.err) {
			return errors.New(m.text)
		}
	}
	return errors.New("Не вдалося виконати конвертацію.")
}

// problemsText puts every label that cannot be printed on its own line.
func problemsText(problems []labels.Problem) string {
	lines := make([]string, len(problems))
	for i, p := range problems {
		if len(p.Missing) == 0 {
			lines[i] = fmt.Sprintf("рядок %d: текст не влазить навіть на %g pt", p.Row, labels.MinFontSize)
			continue
		}
		missing := make([]string, len(p.Missing))
		for j, r := range p.Missing {
			missing[j] = fmt.Sprintf("%q (%U)", r, r)
		}
		lines[i] = fmt.Sprintf("рядок %d: у шрифті немає символів %s", p.Row, strings.Join(missing, ", "))
	}
	return strings.Join(lines, "\n")
}

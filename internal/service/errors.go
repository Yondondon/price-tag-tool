package service

import (
	"errors"
	"io/fs"
	"log/slog"

	"github.com/Yondondon/price-tag-tool/internal/converter"
	"github.com/Yondondon/price-tag-tool/internal/storage"
)

var errUnknownMode = errors.New("unknown mode")

// userMessages maps errors to the text shown in the UI. The first match wins.
var userMessages = []struct {
	err  error
	text string
}{
	{storage.ErrNotSelected, "Файл не вибрано."},
	{storage.ErrNotPDF, "Потрібен файл у форматі PDF."},
	{storage.ErrWrite, "Не вдалося зберегти результат. Перевірте вільне місце та доступ до папки з файлом."},
	{fs.ErrNotExist, "Файл не знайдено. Можливо, його перемістили або видалили."},
	{fs.ErrPermission, "Немає доступу до файлу."},
	{storage.ErrRead, "Не вдалося прочитати файл."},
	{converter.ErrInvalidSize, "Ширина й висота цінника мають бути більшими за 0."},
	{converter.ErrTagTooLarge, "Цінник не вміщується на аркуш A4."},
	{converter.ErrEncryptedPDF, "PDF захищено паролем. Зніміть захист і спробуйте ще раз."},
	{converter.ErrEmptyPDF, "У PDF немає сторінок."},
	{converter.ErrInvalidPDF, "Не вдалося прочитати PDF. Можливо, файл пошкоджено."},
}

// userError logs the technical cause and returns the message for the user.
func userError(err error) error {
	slog.Error("conversion failed", "error", err)
	for _, m := range userMessages {
		if errors.Is(err, m.err) {
			return errors.New(m.text)
		}
	}
	return errors.New("Не вдалося виконати конвертацію.")
}

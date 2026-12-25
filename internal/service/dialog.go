package service

import "github.com/wailsapp/wails/v3/pkg/application"

// SelectInputFile asks the user for a PDF or .xlsx. The path is empty if they cancel.
func (s *PriceTagService) SelectInputFile() (string, error) {
	return application.Get().Dialog.OpenFile().
		SetTitle("Виберіть файл із цінниками").
		AddFilter("PDF або Excel", "*.pdf;*.xlsx").
		PromptForSingleSelection()
}

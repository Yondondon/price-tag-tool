package service

import "github.com/wailsapp/wails/v3/pkg/application"

// SelectInputFile asks the user for a PDF. The path is empty if they cancel.
func (s *PriceTagService) SelectInputFile() (string, error) {
	return application.Get().Dialog.OpenFile().
		SetTitle("Виберіть PDF із цінниками").
		AddFilter("PDF", "*.pdf").
		PromptForSingleSelection()
}

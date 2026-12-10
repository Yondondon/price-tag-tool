package service

import "github.com/wailsapp/wails/v3/pkg/application"

func (s *PriceTagService) SelectInputFile() (string, error) {
	return application.Get().Dialog.OpenFile().
		SetTitle("Select a PDF with price tags").
		AddFilter("PDF", "*.pdf").
		PromptForSingleSelection()
}

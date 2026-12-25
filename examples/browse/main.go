package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/adambrett/go-fyne/pkg/browse"
	"github.com/adambrett/go-fyne/pkg/browse/native"
)

func main() {
	a := app.New()

	w := a.NewWindow("Shared file picker settings")

	w.Resize(fyne.NewSize(520, 254))
	picker := browse.NewConfigured(native.New(w), browse.Defaults{
		OpenTitle: "Open Markdown", SaveTitle: "Save Markdown", Extension: ".md", ConfirmOverwrite: true,
		Filters: browse.FileFilters{{Name: "Markdown", Patterns: []string{"*.md"}, CaseFold: true}},
	})
	name := widget.NewEntry()
	name.SetText("Field notes")
	status := widget.NewLabel("Choose a path to preview it here. No files are written.")
	status.Wrapping = fyne.TextWrapWord
	showPath := func(path string) { status.SetText(path) }
	open := widget.NewButtonWithIcon("Open", theme.FolderOpenIcon(), func() { picker.Open(browse.OpenOptions{}, showPath) })
	save := widget.NewButtonWithIcon("Save as", theme.DocumentSaveIcon(), func() { picker.Save(browse.SaveOptions{Filename: name.Text}, showPath) })
	save.Importance = widget.HighImportance
	w.SetContent(panel("Markdown files", container.NewVBox(widget.NewLabel("Suggested name  ·  .md"), name, container.NewGridWithColumns(2, open, save), status)))
	w.ShowAndRun()
}

func panel(title string, body fyne.CanvasObject) fyne.CanvasObject {
	heading := widget.NewLabel(title)
	heading.SizeName = theme.SizeNameHeadingText
	heading.TextStyle.Bold = true
	return container.New(layout.NewCustomPaddedLayout(18, 18, 20, 20), container.NewBorder(container.NewVBox(heading, widget.NewSeparator()), nil, nil, nil, body))
}

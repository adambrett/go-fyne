package main

import (
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/adambrett/go-fyne/pkg/tooltip"
)

func main() {
	a := app.New()

	w := a.NewWindow("Delayed tooltips")

	w.Resize(fyne.NewSize(520, 214))
	tips := tooltip.New(350 * time.Millisecond)
	state := widget.NewLabel("Hover over an action for details.")
	save := tips.Button("Save", theme.DocumentSaveIcon(), "Save changes to the current document", func() { state.SetText("Draft saved") })
	open := tips.Button("Open", theme.FolderOpenIcon(), "Browse local documents", func() { state.SetText("Open requested") })
	share := tips.Button("Export", theme.UploadIcon(), "Create a PDF copy", func() { state.SetText("Export requested") })
	body := container.NewBorder(container.NewHBox(open, save, share), state, nil, nil)
	w.SetContent(tips.Wrap(panel("Document tools", body)))
	w.SetOnClosed(tips.Dismiss)
	w.ShowAndRun()
}

func panel(title string, body fyne.CanvasObject) fyne.CanvasObject {
	heading := widget.NewLabel(title)
	heading.SizeName = theme.SizeNameHeadingText
	heading.TextStyle.Bold = true
	return container.New(layout.NewCustomPaddedLayout(18, 18, 20, 20), container.NewBorder(container.NewVBox(heading, widget.NewSeparator()), nil, nil, nil, body))
}

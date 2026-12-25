package main

import (
	"fmt"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/adambrett/go-fyne/pkg/statusbar"
)

func main() {
	a := app.New()

	w := a.NewWindow("Status bar")

	w.Resize(fyne.NewSize(520, 270))
	bar := statusbar.New("Exporting page 6 of 10")
	w.SetOnClosed(bar.Close)
	bar.Progress(.6)
	page := 6
	next := widget.NewButton("Next page", func() {
		page = page%10 + 1
		if page == 10 {
			bar.Finish()
			bar.SetText("Export complete")
			return
		}
		bar.SetText(fmt.Sprintf("Exporting page %d of 10", page))
		bar.Progress(float64(page) / 10)
	})
	notice := widget.NewButtonWithIcon("Copy filename", theme.ContentCopyIcon(), func() { a.Clipboard().SetContent("Field notes.pdf"); bar.Notify("Filename copied", 2*time.Second) })
	w.SetContent(panel("PDF export", container.NewBorder(container.NewVBox(widget.NewLabel("Field notes.pdf"), container.NewHBox(next, notice)), bar.Content, nil, nil)))
	w.ShowAndRun()
}

func panel(title string, body fyne.CanvasObject) fyne.CanvasObject {
	heading := widget.NewLabel(title)
	heading.SizeName = theme.SizeNameHeadingText
	heading.TextStyle.Bold = true
	return container.New(layout.NewCustomPaddedLayout(18, 18, 20, 20), container.NewBorder(container.NewVBox(heading, widget.NewSeparator()), nil, nil, nil, body))
}

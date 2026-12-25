package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/adambrett/go-fyne/pkg/commitentry"
)

func main() {
	a := app.New()

	w := a.NewWindow("Commit entry")

	w.Resize(fyne.NewSize(520, 240))
	saved := widget.NewLabel("Saved name   •   Field notes")
	saved.TextStyle.Bold = true
	entry := commitentry.New("Field notes", func(s string) { saved.SetText("Saved name   •   " + s) })
	w.SetContent(panel("Rename document", container.NewVBox(widget.NewLabel("Document name"), entry, saved, widget.NewLabel("Enter to apply     ·     Escape to revert"))))
	w.ShowAndRun()
}

func panel(title string, body fyne.CanvasObject) fyne.CanvasObject {
	heading := widget.NewLabel(title)
	heading.SizeName = theme.SizeNameHeadingText
	heading.TextStyle.Bold = true
	return container.New(layout.NewCustomPaddedLayout(18, 18, 20, 20), container.NewBorder(container.NewVBox(heading, widget.NewSeparator()), nil, nil, nil, body))
}

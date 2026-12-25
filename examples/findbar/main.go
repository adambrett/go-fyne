package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/adambrett/go-fyne/pkg/editor"
	"github.com/adambrett/go-fyne/pkg/findbar"
)

func main() {
	a := app.New()

	w := a.NewWindow("Find and replace")

	w.Resize(fyne.NewSize(552, 334))
	view := editor.New("The garden wakes in April.\nBy May, the garden is full of birds.\nIn June the garden needs more water.")
	bar := findbar.New(view)
	view.OnChanged = func(editor.Snapshot) { bar.Refresh() }
	view.OnSelectionChanged = func(editor.Range) { bar.Refresh() }
	w.SetContent(panel("Field notes", container.NewBorder(bar.Content, nil, nil, nil, view)))
	bar.Query.SetText("garden")
	bar.Replacement.SetText("orchard")
	w.ShowAndRun()
}

func panel(title string, body fyne.CanvasObject) fyne.CanvasObject {
	heading := widget.NewLabel(title)
	heading.SizeName = theme.SizeNameHeadingText
	heading.TextStyle.Bold = true
	return container.New(layout.NewCustomPaddedLayout(18, 18, 20, 20), container.NewBorder(container.NewVBox(heading, widget.NewSeparator()), nil, nil, nil, body))
}

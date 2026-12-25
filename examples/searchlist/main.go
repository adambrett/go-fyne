package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/adambrett/go-fyne/pkg/searchlist"
)

func main() {
	a := app.New()

	w := a.NewWindow("Searchable selection list")

	w.Resize(fyne.NewSize(520, 335))
	names := []string{"Coastal survey", "Highland survey", "Reading list", "Survey sketches", "Weather log"}
	state := widget.NewLabel("Use ↑ and ↓ to navigate, then Enter to open.")
	list := searchlist.New(names, func(i int) { state.SetText("Opened " + names[i]) })
	w.SetContent(panel("Open notebook", container.NewBorder(nil, container.NewVBox(widget.NewSeparator(), state), nil, nil, list.Content)))
	w.Canvas().Focus(list.Search)
	w.ShowAndRun()
}

func panel(title string, body fyne.CanvasObject) fyne.CanvasObject {
	heading := widget.NewLabel(title)
	heading.SizeName = theme.SizeNameHeadingText
	heading.TextStyle.Bold = true
	return container.New(layout.NewCustomPaddedLayout(18, 18, 20, 20), container.NewBorder(container.NewVBox(heading, widget.NewSeparator()), nil, nil, nil, body))
}

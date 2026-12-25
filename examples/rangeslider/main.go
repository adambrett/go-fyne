package main

import (
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/adambrett/go-fyne/pkg/rangeslider"
)

func main() {
	a := app.New()

	w := a.NewWindow("Range slider")

	w.Resize(fyne.NewSize(520, 221))
	slider := rangeslider.New(0, 100, 5)
	label := widget.NewLabel("")
	label.TextStyle.Bold = true
	slider.OnChanged = func(low, high float64) { label.SetText(fmt.Sprintf("%.0f%% to %.0f%%", low, high)) }
	slider.SetValues(25, 75)
	limits := container.NewHBox(widget.NewLabel("0%"), layout.NewSpacer(), widget.NewLabel("100%"))
	reset := widget.NewButton("Reset", func() { slider.SetValues(0, 100) })
	w.SetContent(panel("Brightness range", container.NewVBox(container.NewBorder(nil, nil, nil, reset, label), slider, limits)))
	w.ShowAndRun()
}

func panel(title string, body fyne.CanvasObject) fyne.CanvasObject {
	heading := widget.NewLabel(title)
	heading.SizeName = theme.SizeNameHeadingText
	heading.TextStyle.Bold = true
	return container.New(layout.NewCustomPaddedLayout(18, 18, 20, 20), container.NewBorder(container.NewVBox(heading, widget.NewSeparator()), nil, nil, nil, body))
}

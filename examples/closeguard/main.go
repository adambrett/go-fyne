package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/adambrett/go-fyne/pkg/closeguard"
)

func main() {
	a := app.New()

	w := a.NewWindow("Unsaved changes guard")

	w.Resize(fyne.NewSize(520, 300))
	draft := widget.NewMultiLineEntry()
	draft.SetText("A walk along the coast, just before sunrise.")
	guard := closeguard.New(func() bool { return draft.Text != "" }, func(answer func(bool)) {
		d := dialog.NewConfirm("Discard unsaved changes?", "Your draft will be lost.", answer, w)
		d.SetConfirmText("Discard")
		d.SetDismissText("Keep editing")
		d.Show()
	})
	reset := widget.NewButton("New draft", func() { guard.Request(func() { draft.SetText("") }) })
	w.SetCloseIntercept(func() { guard.Request(w.Close) })
	w.SetContent(panel("Field notes", container.NewBorder(nil, container.NewHBox(layout.NewSpacer(), reset), nil, nil, draft)))
	w.ShowAndRun()
}

func panel(title string, body fyne.CanvasObject) fyne.CanvasObject {
	heading := widget.NewLabel(title)
	heading.SizeName = theme.SizeNameHeadingText
	heading.TextStyle.Bold = true
	return container.New(layout.NewCustomPaddedLayout(18, 18, 20, 20), container.NewBorder(container.NewVBox(heading, widget.NewSeparator()), nil, nil, nil, body))
}

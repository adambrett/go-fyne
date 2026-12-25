package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/adambrett/go-fyne/pkg/recent"
	"github.com/adambrett/go-fyne/pkg/recent/menu"
)

func main() {
	a := app.New()

	w := a.NewWindow("Open Recent menu")

	w.Resize(fyne.NewSize(520, 336))
	history := recent.New(a.Preferences(), recent.WithKeepMissing(true))
	for _, name := range []string{"Reading list.md", "Interview notes.md", "Coastal survey.md"} {
		history.Add(recent.Item{Path: name})
	}
	status := widget.NewLabel("Select a document to reopen.")
	items := menu.New(history, func(item recent.Item) { status.SetText("Opened " + item.DisplayName()) })
	file := fyne.NewMenu("File", items.Item)
	items.OnChanged = file.Refresh
	w.SetMainMenu(fyne.NewMainMenu(file))
	open := widget.NewButtonWithIcon("Open Recent", theme.FolderOpenIcon(), nil)
	open.OnTapped = func() {
		widget.ShowPopUpMenuAtRelativePosition(items.Item.ChildMenu, w.Canvas(), fyne.NewPos(0, open.Size().Height), open)
	}
	w.SetContent(panel("Writing desk", container.NewBorder(container.NewHBox(open), status, nil, nil)))
	w.ShowAndRun()
}

func panel(title string, body fyne.CanvasObject) fyne.CanvasObject {
	heading := widget.NewLabel(title)
	heading.SizeName = theme.SizeNameHeadingText
	heading.TextStyle.Bold = true
	return container.New(layout.NewCustomPaddedLayout(18, 18, 20, 20), container.NewBorder(container.NewVBox(heading, widget.NewSeparator()), nil, nil, nil, body))
}

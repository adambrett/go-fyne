package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/adambrett/go-fyne/pkg/palette"
)

func main() {
	a := app.New()

	w := a.NewWindow("Command palette")

	w.Resize(fyne.NewSize(600, 362))
	state := widget.NewLabel("Choose an action from the menu or palette.")
	item := func(name string, icon fyne.Resource) *fyne.MenuItem {
		return fyne.NewMenuItemWithIcon(name, icon, func() { state.SetText(name + " selected") })
	}
	file := fyne.NewMenu("File", item("New document", theme.DocumentCreateIcon()), item("Open document", theme.FolderOpenIcon()), item("Save document", theme.DocumentSaveIcon()), item("Export PDF", theme.UploadIcon()))
	w.SetMainMenu(fyne.NewMainMenu(file))
	open := widget.NewButtonWithIcon("Commands", theme.SearchIcon(), func() { palette.Show(w.Canvas(), w.MainMenu()) })
	w.SetContent(panel("Writing desk", container.NewVBox(container.NewHBox(open), state)))
	w.ShowAndRun()
}

func panel(title string, body fyne.CanvasObject) fyne.CanvasObject {
	heading := widget.NewLabel(title)
	heading.SizeName = theme.SizeNameHeadingText
	heading.TextStyle.Bold = true
	return container.New(layout.NewCustomPaddedLayout(18, 18, 20, 20), container.NewBorder(container.NewVBox(heading, widget.NewSeparator()), nil, nil, nil, body))
}

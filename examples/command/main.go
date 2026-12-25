package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/adambrett/go-fyne/pkg/command"
)

func main() {
	a := app.New()

	w := a.NewWindow("Menu commands and shortcut help")

	w.Resize(fyne.NewSize(520, 312))
	state := widget.NewLabel("Choose a File menu action or press its shortcut.")
	action := func(label string, key fyne.KeyName, extra fyne.KeyModifier) command.Command {
		return command.Command{Label: label, Key: key, Extra: extra, Run: func() { state.SetText(label + " selected") }}
	}
	commands := []command.Command{action("New document", fyne.KeyN, 0), action("Open document", fyne.KeyO, 0), action("Save as", fyne.KeyS, fyne.KeyModifierShift), action("Export PDF", fyne.KeyE, 0)}
	file := fyne.NewMenu("File")
	for _, c := range commands {
		file.Items = append(file.Items, c.Item())
	}
	w.SetMainMenu(fyne.NewMainMenu(file))
	w.SetContent(panel("Keyboard shortcuts", container.NewVBox(command.Help(commands...), widget.NewSeparator(), state)))
	w.ShowAndRun()
}

func panel(title string, body fyne.CanvasObject) fyne.CanvasObject {
	heading := widget.NewLabel(title)
	heading.SizeName = theme.SizeNameHeadingText
	heading.TextStyle.Bold = true
	return container.New(layout.NewCustomPaddedLayout(18, 18, 20, 20), container.NewBorder(container.NewVBox(heading, widget.NewSeparator()), nil, nil, nil, body))
}

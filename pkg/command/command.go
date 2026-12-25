package command

import (
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
)

// Command describes a menu action. A zero Key leaves it unbound.
type Command struct {
	Label   string
	Key     fyne.KeyName
	Extra   fyne.KeyModifier
	Enabled func() bool
	Run     func()
}

func (c Command) available() bool { return c.Run != nil && (c.Enabled == nil || c.Enabled()) }

// Invoke checks the current state even if the menu is still showing an older state.
func (c Command) Invoke() {
	if c.available() {
		c.Run()
	}
}

// Item returns a snapshot for a Fyne menu.
func (c Command) Item() *fyne.MenuItem {
	item := fyne.NewMenuItem(c.Label, c.Invoke)
	item.Disabled = !c.available()
	if c.Key != "" {
		item.Shortcut = &desktop.CustomShortcut{KeyName: c.Key, Modifier: fyne.KeyModifierShortcutDefault | c.Extra}
	}
	return item
}

// Help lists assigned shortcuts in menu order.
func Help(commands ...Command) fyne.CanvasObject {
	rows := container.NewVBox()
	for _, c := range commands {
		item := c.Item()
		if item.Shortcut == nil {
			continue
		}
		label := widget.NewLabel(item.Label)
		keys := widget.NewLabel(strings.TrimPrefix(item.Shortcut.ShortcutName(), "CustomDesktop:"))
		keys.TextStyle.Monospace = true
		if item.Disabled {
			label.Importance = widget.LowImportance
			keys.Importance = widget.LowImportance
		}
		rows.Add(container.NewHBox(label, layout.NewSpacer(), keys))
	}
	return rows
}

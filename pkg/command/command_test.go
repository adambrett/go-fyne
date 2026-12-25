package command_test

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
	"github.com/stretchr/testify/require"

	"github.com/adambrett/go-fyne/pkg/command"
)

func TestCommand_StateAndHelp(t *testing.T) {
	// Given
	test.NewTempApp(t)
	enabled := true
	count := 0
	c := command.Command{Label: "Export", Key: fyne.KeyE, Extra: fyne.KeyModifierShift, Run: func() { count++ }, Enabled: func() bool { return enabled }}
	item := c.Item()
	// When
	item.Action()
	enabled = false
	item.Action()
	// Then
	require.Equal(t, 1, count)
	require.True(t, c.Item().Disabled)
	require.True(t, command.Command{}.Item().Disabled)
	require.Equal(t, fyne.KeyModifierShift|fyne.KeyModifierShortcutDefault, item.Shortcut.(fyne.KeyboardShortcut).Mod())
	rows := command.Help(c, command.Command{}).(*fyne.Container)
	require.Len(t, rows.Objects, 1)
	require.Contains(t, rows.Objects[0].(*fyne.Container).Objects[2].(*widget.Label).Text, "Shift")
}

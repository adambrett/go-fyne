package palette_test

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
	"github.com/stretchr/testify/require"

	"github.com/adambrett/go-fyne/pkg/palette"
)

func TestShow_UsesEnabledMenuActionsAndRestoresFocus(t *testing.T) {
	// Given
	w := test.NewTempApp(t).NewWindow("Commands")
	prev := widget.NewEntry()
	w.SetContent(prev)
	w.Resize(fyne.NewSize(600, 400))
	w.Canvas().Focus(prev)
	var result string
	disabled := fyne.NewMenuItem("Disabled", func() { result = "bad" })
	disabled.Disabled = true
	sub := fyne.NewMenuItem("Export", nil)
	sub.ChildMenu = fyne.NewMenu("", fyne.NewMenuItem("PDF", func() { result = "PDF" }), fyne.NewMenuItem("Text", func() { result = "Text" }))
	m := fyne.NewMainMenu(fyne.NewMenu("File", disabled, fyne.NewMenuItemSeparator(), sub))
	// When
	palette.Show(w.Canvas(), m)
	focus := w.Canvas().Focused()
	test.Type(focus, "export file")
	focus.TypedKey(&fyne.KeyEvent{Name: fyne.KeyDown})
	focus.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
	// Then
	require.Equal(t, "Text", result)
	require.Same(t, prev, w.Canvas().Focused())
	palette.Show(w.Canvas(), m)
	focus = w.Canvas().Focused()
	test.Type(focus, "disabled")
	focus.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
	require.Equal(t, "Text", result)
	focus.TypedKey(&fyne.KeyEvent{Name: fyne.KeyEscape})
	require.Nil(t, w.Canvas().Overlays().Top())
}

package tooltip_test

import (
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"
	"github.com/stretchr/testify/require"

	"github.com/adambrett/go-fyne/pkg/tooltip"
)

func TestLayer_DismissesWithoutTakingFocus(t *testing.T) {
	// Given
	w := test.NewTempApp(t).NewWindow("Tips")
	l := tooltip.New(0)
	tapped := false
	b := l.Button("Save", nil, "Save file", func() { tapped = true })
	root := l.Wrap(b).(*fyne.Container)
	w.SetContent(root)
	w.Show()
	tip := root.Objects[1].(*fyne.Container).Objects[0]
	// When
	b.MouseIn(&desktop.MouseEvent{})
	// Then
	require.True(t, tip.Visible())
	require.Nil(t, w.Canvas().Overlays().Top())
	test.Tap(b)
	require.True(t, tapped)
	require.False(t, tip.Visible())
	b.MouseIn(&desktop.MouseEvent{})
	b.MouseOut()
	require.False(t, tip.Visible())
	b.MouseIn(&desktop.MouseEvent{})
	b.Hide()
	require.False(t, tip.Visible())
	pending := tooltip.New(time.Hour)
	later := pending.Button("Open", nil, "Open file", nil)
	w.SetContent(pending.Wrap(later))
	later.MouseIn(&desktop.MouseEvent{})
	pending.Dismiss()
}

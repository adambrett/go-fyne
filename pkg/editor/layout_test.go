package editor_test

import (
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"github.com/stretchr/testify/require"
)

func TestLayoutReflowsAtWordBoundariesWithoutChangingSource(t *testing.T) {
	line := strings.Repeat("one two ", 12) + "e\u0301"
	text := line + "\r\nsame\nsame\n"
	e, w := mount(t, text)
	textRows := func() []string {
		var rows []string
		for _, object := range canvasLeaves(e) {
			if label, ok := object.(*canvas.Text); ok {
				rows = append(rows, label.Text)
			}
		}
		return rows
	}
	w.Resize(fyne.NewSize(240, 350))
	narrow := textRows()
	require.Greater(t, len(narrow), 3)
	require.Equal(t, line, strings.Join(narrow[:len(narrow)-2], ""))
	for _, wrapped := range narrow[:len(narrow)-3] {
		require.True(t, strings.HasSuffix(wrapped, " "), "wrapped row %q splits a word", wrapped)
	}
	require.Equal(t, []string{"same", "same"}, narrow[len(narrow)-2:])
	w.Resize(fyne.NewSize(1400, 350))
	require.Equal(t, []string{line, "same", "same"}, textRows())
	require.Equal(t, text, e.Snapshot().Text)
}

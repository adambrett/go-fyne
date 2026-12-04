package editor_test

import (
	"testing"

	"fyne.io/fyne/v2"
	"github.com/stretchr/testify/require"

	"github.com/adambrett/go-fyne/pkg/editor"
)

func TestBufferTracksGraphemesAndPreservesLineEndings(t *testing.T) {
	const text = "A👩‍💻 e\u0301\r\n茶"
	e, w := mount(t, text)
	input := focusEditor(t, e, w)
	e.Select(5, 5)
	require.Equal(t, 1, e.Caret())
	input.TypedKey(&fyne.KeyEvent{Name: fyne.KeyRight})
	require.Equal(t, len("A👩‍💻"), e.Caret())
	input.TypedKey(&fyne.KeyEvent{Name: fyne.KeyLeft})
	require.Equal(t, 1, e.Caret())
	e.Select(0, len("A👩‍💻 e\u0301\r"))
	require.Equal(t, len("A👩‍💻 e\u0301"), e.Caret())
	e.Select(len(text), len(text))
	input.TypedKey(&fyne.KeyEvent{Name: fyne.KeyRight})
	require.Equal(t, len(text), e.Caret())
	start := len("A👩‍💻 ")
	e.Select(start+len("e\u0301"), start)
	revision := e.Snapshot().Revision
	require.True(t, e.Replace(e.Selection(), "é"))
	require.Equal(t, "A👩‍💻 é\r\n茶", e.Snapshot().Text)
	require.Equal(t, revision+1, e.Snapshot().Revision)
	e.Undo()
	require.Equal(t, text, e.Snapshot().Text)
	require.Equal(t, editor.Range{Start: start, End: start + len("e\u0301")}, e.Selection())
	require.Equal(t, start, e.Caret())
	e.Redo()
	end := start + len("é")
	require.Equal(t, editor.Range{Start: end, End: end}, e.Selection())
	snapshot := e.Snapshot()
	e.Redo()
	require.False(t, e.Replace(editor.Range{Start: 2, End: 0}, "invalid"))
	require.False(t, e.Replace(editor.Range{Start: 0, End: 1}, "A"))
	require.Equal(t, snapshot, e.Snapshot())
}

func TestBufferBoundsHistoryAndDiscardsRedoOnNewEdit(t *testing.T) {
	e, _ := mount(t, "")
	e.Undo()
	require.Empty(t, e.Snapshot().Text)
	for range 505 {
		require.True(t, e.Replace(editor.Range{}, "a"))
	}
	for range 505 {
		e.Undo()
	}
	require.Equal(t, "aaaaa", e.Snapshot().Text)
	require.True(t, e.Replace(editor.Range{}, "X"))
	e.Redo()
	require.Equal(t, "Xaaaaa", e.Snapshot().Text)
}

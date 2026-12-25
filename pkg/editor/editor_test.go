package editor_test

import (
	"image/color"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"
	"github.com/stretchr/testify/require"

	"github.com/adambrett/go-fyne/pkg/editor"
)

func mount(t testing.TB, text string) (*editor.Editor, fyne.Window) {
	t.Helper()
	a := test.NewApp()
	t.Cleanup(a.Quit)
	e := editor.New(text)
	w := a.NewWindow("Editor")
	t.Cleanup(w.Close)
	w.SetContent(e)
	w.Resize(fyne.NewSize(600, 350))
	return e, w
}

func focusEditor(t testing.TB, e *editor.Editor, w fyne.Window) fyne.Focusable {
	t.Helper()
	e.Focus()
	focused := w.Canvas().Focused()
	require.NotNil(t, focused)
	return focused
}

func canvasLeaves(root fyne.CanvasObject) []fyne.CanvasObject {
	if !root.Visible() {
		return nil
	}
	var children []fyne.CanvasObject
	switch root := root.(type) {
	case *fyne.Container:
		children = root.Objects
	case fyne.Widget:
		children = test.WidgetRenderer(root).Objects()
	default:
		return []fyne.CanvasObject{root}
	}
	var leaves []fyne.CanvasObject
	for _, child := range children {
		leaves = append(leaves, canvasLeaves(child)...)
	}
	return leaves
}

func paintedText(root fyne.CanvasObject, value string) *canvas.Text {
	for _, object := range canvasLeaves(root) {
		if text, ok := object.(*canvas.Text); ok && text.Text == value {
			return text
		}
	}
	return nil
}

func TestDecorationsArePaintOnlyAndStaleResultsAreIgnored(t *testing.T) {
	e, w := mount(t, "really\n"+strings.Repeat("More prose for the next line.\n", 100))
	ink := color.NRGBA{R: 160, A: 255}
	blue := color.NRGBA{B: 240, A: 255}
	var edits, selectionChanges, viewportChanges int
	e.OnChanged = func(editor.Snapshot) { edits++ }
	e.OnSelectionChanged = func(editor.Range) { selectionChanges++ }
	e.OnViewportChanged = func(editor.Range) { viewportChanges++ }
	input := focusEditor(t, e, w)
	e.Select(0, 6)
	before := e.Snapshot()
	viewport := e.VisibleRange()
	require.True(t, e.SetDecorations(before.Revision, []editor.Decoration{
		{Range: editor.Range{Start: -1, End: 6}, Foreground: ink},
		{Range: editor.Range{Start: 0, End: 6}, Foreground: ink},
		{Range: editor.Range{Start: 0, End: 6}, Squiggle: blue},
	}))
	require.Equal(t, before, e.Snapshot())
	require.Equal(t, viewport, e.VisibleRange())
	require.Equal(t, editor.Range{Start: 0, End: 6}, e.Selection())
	require.Zero(t, edits)
	require.Zero(t, viewportChanges)
	require.Equal(t, 1, selectionChanges)
	var hasInk, hasWave bool
	for _, object := range canvasLeaves(e) {
		switch item := object.(type) {
		case *canvas.Text:
			hasInk = hasInk || (item.Text == "really" && item.Color == ink)
		case *canvas.Raster:
			hasWave = true
		}
	}
	require.True(t, hasInk)
	require.True(t, hasWave)
	require.NotNil(t, w.Canvas().Capture())
	require.Same(t, input, w.Canvas().Focused())
	test.Type(input, "X")
	require.False(t, e.SetDecorations(before.Revision, nil))
	require.Equal(t, "X\n", e.Snapshot().Text[:2])
	require.True(t, e.SetDecorations(e.Snapshot().Revision, nil))
	e.Undo()
	require.Equal(t, before.Text, e.Snapshot().Text)
	require.Equal(t, editor.Range{Start: 0, End: 6}, e.Selection())
	e.Redo()
	require.Equal(t, "X\n", e.Snapshot().Text[:2])
	require.Equal(t, 3, edits)
}

func TestNavigationInputAndClipboard(t *testing.T) {
	e, w := mount(t, "curly “word” 👩‍💻\r\nnext line\n"+strings.Repeat("Long document line.\n", 50))
	input := focusEditor(t, e, w)
	keys := input.(desktop.Keyable)
	shortcuts := input.(fyne.Shortcutable)
	key := func(k fyne.KeyName) { input.TypedKey(&fyne.KeyEvent{Name: k}) }
	e.Select(0, 0)
	key(fyne.KeyEnd)
	require.Equal(t, len("curly “word” 👩‍💻"), e.Caret())
	key(fyne.KeyLeft)
	require.Equal(t, len("curly “word” "), e.Caret())
	key(fyne.KeyDelete)
	require.NotContains(t, e.Snapshot().Text, "👩‍💻")
	e.Undo()
	key(fyne.KeyHome)
	keys.KeyDown(&fyne.KeyEvent{Name: desktop.KeyShiftLeft})
	key(fyne.KeyRight)
	keys.KeyUp(&fyne.KeyEvent{Name: desktop.KeyShiftLeft})
	require.Equal(t, editor.Range{Start: 0, End: 1}, e.Selection())
	cb := fyne.CurrentApp().Clipboard()
	shortcuts.TypedShortcut(&fyne.ShortcutCopy{Clipboard: cb})
	require.Equal(t, "c", cb.Content())
	shortcuts.TypedShortcut(&fyne.ShortcutCut{Clipboard: cb})
	require.True(t, strings.HasPrefix(e.Snapshot().Text, "urly"))
	shortcuts.TypedShortcut(&fyne.ShortcutPaste{Clipboard: cb})
	require.True(t, strings.HasPrefix(e.Snapshot().Text, "curly"))
	key(fyne.KeyDown)
	require.Greater(t, e.Caret(), strings.IndexByte(e.Snapshot().Text, '\n'))
	key(fyne.KeyPageDown)
	require.Greater(t, e.VisibleRange().End, 200)
	e.Reveal(0)
	line := paintedText(e, "curly “word” 👩‍💻")
	require.NotNil(t, line)
	start := line.Position().Add(fyne.NewPos(0, 1))
	input.(fyne.DoubleTappable).DoubleTapped(&fyne.PointEvent{Position: start.Add(fyne.NewPos(7, 0))})
	require.Equal(t, editor.Range{Start: 0, End: 5}, e.Selection())
	input.(desktop.Mouseable).MouseDown(&desktop.MouseEvent{
		PointEvent: fyne.PointEvent{Position: start}, Button: desktop.MouseButtonPrimary,
	})
	drag := input.(fyne.Draggable)
	drag.Dragged(&fyne.DragEvent{PointEvent: fyne.PointEvent{Position: start.Add(fyne.NewPos(30, 0))}})
	drag.DragEnd()
	require.Greater(t, e.Selection().End, 0)
	require.Zero(t, e.Selection().Start)
	shortcuts.TypedShortcut(&fyne.ShortcutSelectAll{})
	require.Equal(t, editor.Range{Start: 0, End: len(e.Snapshot().Text)}, e.Selection())
	key(fyne.KeyRight)
	require.Equal(t, len(e.Snapshot().Text), e.Caret())
	e.Select(0, 0)
	key(fyne.KeyBackspace)
	key(fyne.KeyTab)
	key(fyne.KeyReturn)
	require.True(t, strings.HasPrefix(e.Snapshot().Text, "\t\ncurly"))
	shortcuts.TypedShortcut(&fyne.ShortcutUndo{})
	require.True(t, strings.HasPrefix(e.Snapshot().Text, "\tcurly"))
	shortcuts.TypedShortcut(&desktop.CustomShortcut{KeyName: fyne.KeyZ, Modifier: fyne.KeyModifierShortcutDefault | fyne.KeyModifierShift})
	require.True(t, strings.HasPrefix(e.Snapshot().Text, "\t\ncurly"))
	e.SetText("New")
	require.Equal(t, "New", e.Snapshot().Text)
	require.Equal(t, editor.Range{}, e.Selection())
	e.Undo()
	require.Equal(t, "New", e.Snapshot().Text)
}

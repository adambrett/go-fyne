package findbar_test

import (
	"testing"

	"fyne.io/fyne/v2/test"
	"github.com/stretchr/testify/require"

	"github.com/adambrett/go-fyne/pkg/editor"
	"github.com/adambrett/go-fyne/pkg/findbar"
)

func TestBar_NavigationAndReplacement(t *testing.T) {
	// Given
	test.NewTempApp(t)
	view := editor.New("Å. å.")
	b := findbar.New(view)
	w := test.NewWindow(view)
	defer w.Close()
	view.OnChanged = func(editor.Snapshot) { b.Refresh() }
	view.OnSelectionChanged = func(editor.Range) { b.Refresh() }
	// When
	b.Query.SetText("å.")
	require.Equal(t, editor.Range{End: 3}, view.Selection())
	b.Previous()
	require.Equal(t, editor.Range{Start: 4, End: 7}, view.Selection())
	b.Query.OnSubmitted("å.")
	require.Equal(t, editor.Range{End: 3}, view.Selection())
	b.Replacement.SetText("$1")
	b.Replacement.OnSubmitted("$1")
	// Then
	require.Equal(t, "$1 å.", view.Snapshot().Text)
	require.Equal(t, editor.Range{Start: 3, End: 6}, view.Selection())
	b.Previous()
	b.Next()
	require.Equal(t, editor.Range{Start: 3, End: 6}, view.Selection())
}

func TestBar_WholeGraphemesAndUndo(t *testing.T) {
	// Given
	test.NewTempApp(t)
	view := editor.New("e\u0301 e E")
	b := findbar.New(view)
	b.Query.SetText("e")
	b.Replacement.SetText("a")
	// When
	b.ReplaceAll()
	// Then
	require.Equal(t, "e\u0301 a a", view.Snapshot().Text)
	view.Undo()
	require.Equal(t, "e\u0301 e E", view.Snapshot().Text)
	b.Query.SetText("\u0301")
	b.ReplaceAll()
	require.Equal(t, "e\u0301 e E", view.Snapshot().Text)
}

func TestBar_ExternalEditsAndNoMatch(t *testing.T) {
	// Given
	test.NewTempApp(t)
	view := editor.New("abc abc")
	b := findbar.New(view)
	b.Query.SetText("abc")
	b.Next()
	b.Previous()
	require.Equal(t, editor.Range{End: 3}, view.Selection())
	// When
	view.Select(1, 2)
	b.Replace()
	require.Equal(t, "abc abc", view.Snapshot().Text)
	view.SetText("xyz")
	b.Next()
	b.Previous()
	b.ReplaceAll()
	b.Query.SetText("")
	b.Replace()
	// Then
	require.Equal(t, "xyz", view.Snapshot().Text)
}

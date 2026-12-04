package main

import (
	"sort"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"

	"github.com/adambrett/go-fyne/pkg/editor"
	"github.com/adambrett/go-fyne/pkg/textsearch"
)

// newFindBar composes the example's search organism from stock Fyne controls.
func newFindBar(w fyne.Window, view *editor.Editor) fyne.CanvasObject {
	find := widget.NewEntry()
	find.SetPlaceHolder("Find")
	replacement := widget.NewEntry()
	replacement.SetPlaceHolder("Replace with")
	status := widget.NewLabel("")
	search := func() *textsearch.Search {
		query, _ := textsearch.Compile(textsearch.Query{Pattern: find.Text})
		return query
	}
	next := func() {
		matches := search().Matches(view.Snapshot().Text)
		if len(matches) == 0 {
			status.SetText("No matches")
			return
		}
		i := sort.Search(len(matches), func(i int) bool { return matches[i].Start >= view.Selection().End })
		match := matches[i%len(matches)]
		status.SetText("")
		view.Select(match.Start, match.End)
		view.Reveal(match.Start)
	}
	replaceAll := func() {
		source := view.Snapshot().Text
		if view.Replace(editor.Range{Start: 0, End: len(source)}, search().ReplaceAll(source, replacement.Text)) {
			status.SetText("Replaced all matches")
		} else {
			status.SetText("No changes")
		}
	}
	find.OnSubmitted = func(string) { next() }
	close := widget.NewButton("Close", nil)
	bar := container.NewVBox(
		container.NewBorder(nil, nil, nil, widget.NewButton("Find Next", next), find),
		container.NewBorder(nil, nil, nil, widget.NewButton("Replace All", replaceAll), replacement),
		container.NewBorder(nil, nil, nil, close, status),
	)
	close.OnTapped = func() {
		bar.Hide()
		view.Focus()
	}
	bar.Hide()
	open := func(entry *widget.Entry) func() {
		return func() {
			bar.Show()
			w.Canvas().Focus(entry)
		}
	}
	findMenu := fyne.NewMenuItem("Find", open(find))
	findMenu.Shortcut = &desktop.CustomShortcut{KeyName: fyne.KeyF, Modifier: fyne.KeyModifierShortcutDefault}
	replaceMenu := fyne.NewMenuItem("Find and Replace", open(replacement))
	replaceMenu.Shortcut = &desktop.CustomShortcut{
		KeyName: fyne.KeyF, Modifier: fyne.KeyModifierShortcutDefault | fyne.KeyModifierShift,
	}
	w.SetMainMenu(fyne.NewMainMenu(fyne.NewMenu("Edit", findMenu, replaceMenu)))
	return container.NewBorder(bar, nil, nil, nil, view)
}

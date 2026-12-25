package findbar

import (
	"fmt"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/clipperhouse/uax29/v2/graphemes"

	"github.com/adambrett/go-fyne/pkg/editor"
	"github.com/adambrett/go-fyne/pkg/textsearch"
)

// Bar holds the controls for a single editor.
type Bar struct {
	Content                      *fyne.Container
	Query, Replacement           *widget.Entry
	view                         *editor.Editor
	count                        *widget.Label
	previous, next, replace, all *widget.Button
	matches                      []textsearch.Match
	pattern                      string
	revision                     uint64
}

// New builds a bar without taking ownership of the editor callbacks.
func New(view *editor.Editor) *Bar {
	b := &Bar{view: view, Query: widget.NewEntry(), Replacement: widget.NewEntry(), count: widget.NewLabel("")}
	b.Query.SetPlaceHolder("Find")
	b.Replacement.SetPlaceHolder("Replace with")
	b.previous = widget.NewButtonWithIcon("", theme.NavigateBackIcon(), b.Previous)
	b.next = widget.NewButtonWithIcon("", theme.NavigateNextIcon(), b.Next)
	b.replace = widget.NewButton("Replace", b.Replace)
	b.all = widget.NewButton("Replace all", b.ReplaceAll)
	b.Query.OnChanged = func(string) {
		b.Refresh()
		if len(b.matches) > 0 {
			b.selectMatch(0)
		}
	}
	b.Query.OnSubmitted = func(string) { b.Next() }
	b.Replacement.OnSubmitted = func(string) { b.Replace() }
	b.Content = container.NewVBox(
		container.NewBorder(nil, nil, nil, container.NewHBox(b.count, b.previous, b.next), b.Query),
		container.NewBorder(nil, nil, nil, container.NewHBox(b.replace, b.all), b.Replacement))
	b.Refresh()
	return b
}

// Refresh updates the result count and actions after an edit or selection change.
func (b *Bar) Refresh() {
	doc := b.view.Snapshot()
	if b.pattern != b.Query.Text || b.revision != doc.Revision {
		b.pattern, b.revision = b.Query.Text, doc.Revision
		b.matches = matches(doc.Text, b.pattern)
	}
	current := 0
	selection := b.view.Selection()
	for i, m := range b.matches {
		if editor.Range(m) == selection {
			current = i + 1
			break
		}
	}
	b.count.SetText(fmt.Sprintf("%d of %d", current, len(b.matches)))
	for _, button := range []*widget.Button{b.previous, b.next, b.all, b.replace} {
		if len(b.matches) == 0 || button == b.replace && current == 0 {
			button.Disable()
		} else {
			button.Enable()
		}
	}
}

// Only include ranges the editor can select without splitting a grapheme.
func matches(text, pattern string) []textsearch.Match {
	search, err := textsearch.Compile(textsearch.Query{Pattern: pattern})
	if err != nil {
		return nil
	}
	found := search.Matches(text)
	g := graphemes.FromString(text)
	boundary := func(offset int) bool {
		for g.End() < offset && g.Next() {
		}
		return g.End() == offset
	}
	result := found[:0]
	for _, m := range found {
		if boundary(m.Start) && boundary(m.End) {
			result = append(result, m)
		}
	}
	return result
}

func (b *Bar) selectMatch(i int) {
	m := b.matches[i]
	b.view.Select(m.Start, m.End)
	b.view.Reveal(m.Start)
	b.Refresh()
}

// Next selects the following match, wrapping at the end.
func (b *Bar) Next() {
	b.Refresh()
	if len(b.matches) == 0 {
		return
	}
	end := b.view.Selection().End
	for i, m := range b.matches {
		if m.Start >= end {
			b.selectMatch(i)
			return
		}
	}
	b.selectMatch(0)
}

// Previous selects the preceding match, wrapping at the beginning.
func (b *Bar) Previous() {
	b.Refresh()
	start := b.view.Selection().Start
	for i := len(b.matches) - 1; i >= 0; i-- {
		if b.matches[i].End <= start {
			b.selectMatch(i)
			return
		}
	}
	if len(b.matches) > 0 {
		b.selectMatch(len(b.matches) - 1)
	}
}

// Replace changes only a selected match and advances to the next one.
func (b *Bar) Replace() {
	b.Refresh()
	if b.replace.Disabled() {
		return
	}
	b.view.Replace(b.view.Selection(), b.Replacement.Text)
	b.Next()
}

// ReplaceAll applies all matches as one undoable editor change.
func (b *Bar) ReplaceAll() {
	b.Refresh()
	if len(b.matches) == 0 {
		return
	}
	text := b.view.Snapshot().Text
	var out strings.Builder
	pos := 0
	for _, m := range b.matches {
		out.WriteString(text[pos:m.Start])
		out.WriteString(b.Replacement.Text)
		pos = m.End
	}
	out.WriteString(text[pos:])
	b.view.Replace(editor.Range{End: len(text)}, out.String())
	b.Refresh()
}

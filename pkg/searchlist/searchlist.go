package searchlist

import (
	"slices"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

// List owns a search field and a reusable, scrollable set of result rows.
type List struct {
	Content *fyne.Container
	Search  *Field
	rows    *widget.List
	empty   *widget.Label
	labels  []string
	matches []int
	current int
	choose  func(int)
}

// Field keeps typing focus while the arrow keys move through the results.
type Field struct {
	widget.Entry
	list *List
}

// New snapshots labels and calls choose with the source index.
func New(labels []string, choose func(int)) *List {
	l := &List{labels: slices.Clone(labels), choose: choose, empty: widget.NewLabel("No matches")}
	l.Search = &Field{list: l}
	l.Search.ExtendBaseWidget(l.Search)
	l.Search.SetPlaceHolder("Search")
	l.Search.OnChanged = l.filter
	l.Search.OnSubmitted = func(string) { l.pick(l.current) }
	l.rows = widget.NewList(func() int { return len(l.matches) }, func() fyne.CanvasObject { return widget.NewLabel("") }, func(i widget.ListItemID, obj fyne.CanvasObject) {
		label := obj.(*widget.Label)
		label.TextStyle.Bold = i == l.current
		label.Truncation = fyne.TextTruncateEllipsis
		label.SetText(l.labels[l.matches[i]])
		label.Refresh()
	})
	l.rows.OnSelected = func(i widget.ListItemID) { l.rows.UnselectAll(); l.pick(i) }
	l.Content = container.NewBorder(l.Search, nil, nil, nil, container.NewStack(l.rows, l.empty))
	l.filter("")
	return l
}

func (l *List) filter(text string) {
	l.matches = l.matches[:0]
	query := strings.ToLower(strings.TrimSpace(text))
	for i, label := range l.labels {
		if strings.Contains(strings.ToLower(label), query) {
			l.matches = append(l.matches, i)
		}
	}
	l.current = 0
	if len(l.matches) == 0 {
		l.empty.Show()
	} else {
		l.empty.Hide()
	}
	l.rows.Refresh()
	l.rows.ScrollToTop()
}

func (l *List) pick(i int) {
	if i < 0 || i >= len(l.matches) {
		return
	}
	l.current = i
	l.rows.Refresh()
	l.choose(l.matches[i])
}

// TypedKey navigates without moving keyboard focus out of the search field.
func (f *Field) TypedKey(event *fyne.KeyEvent) {
	l := f.list
	switch event.Name {
	case fyne.KeyEscape:
		f.SetText("")
		return
	case fyne.KeyUp:
		l.current = max(0, l.current-1)
	case fyne.KeyDown:
		l.current = min(max(0, len(l.matches)-1), l.current+1)
	default:
		f.Entry.TypedKey(event)
		return
	}
	if len(l.matches) > 0 {
		l.rows.ScrollTo(l.current)
		l.rows.Refresh()
	}
}

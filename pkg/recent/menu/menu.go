package menu

import (
	"fyne.io/fyne/v2"

	"github.com/adambrett/go-fyne/pkg/recent"
)

// Recent keeps the same parent item across updates.
type Recent struct {
	Item      *fyne.MenuItem
	OnChanged func()
	history   *recent.Recent
	open      func(recent.Item)
}

// New creates a submenu backed by history.
func New(history *recent.Recent, open func(recent.Item)) *Recent {
	r := &Recent{history: history, open: open, Item: fyne.NewMenuItem("Open Recent", nil)}
	r.Refresh()
	return r
}

// Refresh updates the available items without changing the store.
func (r *Recent) Refresh() {
	items := r.history.Items()
	child := fyne.NewMenu("")
	r.Item.ChildMenu = child
	if len(items) == 0 {
		empty := fyne.NewMenuItem("No recent files", nil)
		empty.Disabled = true
		child.Items = []*fyne.MenuItem{empty}
		return
	}
	counts := make(map[string]int)
	for _, item := range items {
		counts[item.DisplayName()]++
	}
	for _, item := range items {
		label := item.DisplayName()
		if counts[label] > 1 {
			label += " (" + item.Path + ")"
		}
		child.Items = append(child.Items, fyne.NewMenuItem(label, func() { r.open(item) }))
	}
	child.Items = append(child.Items, fyne.NewMenuItemSeparator(), fyne.NewMenuItem("Clear Menu", r.clear))
}

func (r *Recent) clear() {
	r.history.Replace(nil)
	fyne.Do(func() {
		r.Refresh()
		if r.OnChanged != nil {
			r.OnChanged()
		}
	})
}

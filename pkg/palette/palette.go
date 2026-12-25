package palette

import (
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

type action struct {
	path string
	item *fyne.MenuItem
}

func collect(menu *fyne.Menu, prefix string, items *[]action) {
	for _, item := range menu.Items {
		if item.Disabled || item.IsSeparator {
			continue
		}
		path := prefix + item.Label
		if item.ChildMenu != nil {
			collect(item.ChildMenu, path+"  /  ", items)
		} else if item.Action != nil {
			*items = append(*items, action{path, item})
		}
	}
}

// Show opens a searchable menu on the supplied canvas.
func Show(canvas fyne.Canvas, menus *fyne.MainMenu) {
	p := &palette{previous: canvas.Focused(), canvas: canvas}
	for _, m := range menus.Items {
		collect(m, m.Label+"  /  ", &p.actions)
	}
	p.ExtendBaseWidget(p)
	p.SetPlaceHolder("Type a command")
	p.OnChanged = p.filter
	p.OnSubmitted = func(string) { p.run(p.index) }
	p.rows = container.NewVBox()
	body := container.NewBorder(p, nil, nil, nil, p.rows)
	p.popup = widget.NewModalPopUp(container.NewPadded(body), canvas)
	p.filter("")
	p.popup.Show()
	canvas.Focus(p)
}

type palette struct {
	widget.Entry
	canvas           fyne.Canvas
	previous         fyne.Focusable
	popup            *widget.PopUp
	actions, matches []action
	rows             *fyne.Container
	index            int
}

func (p *palette) filter(query string) {
	p.matches = nil
	terms := strings.Fields(strings.ToLower(query))
candidates:
	for _, a := range p.actions {
		path := strings.ToLower(a.path)
		for _, term := range terms {
			if !strings.Contains(path, term) {
				continue candidates
			}
		}
		p.matches = append(p.matches, a)
	}
	p.index = 0
	p.draw()
}

func (p *palette) draw() {
	p.rows.RemoveAll()
	if len(p.matches) == 0 {
		p.rows.Add(widget.NewLabel("No matching commands"))
	}
	limit := min(6, len(p.matches))
	first := max(0, p.index-limit+1)
	for i := first; i < first+limit; i++ {
		a := p.matches[i]
		b := widget.NewButtonWithIcon(a.path, a.item.Icon, func() { p.run(i) })
		b.Alignment = widget.ButtonAlignLeading
		b.Importance = widget.LowImportance
		if i == p.index {
			b.Importance = widget.HighImportance
		}
		p.rows.Add(b)
	}
	p.popup.Resize(fyne.NewSize(min(480, p.canvas.Size().Width), p.popup.MinSize().Height))
}

func (p *palette) dismiss() { p.popup.Hide(); p.canvas.Focus(p.previous) }

func (p *palette) run(i int) {
	if i < 0 || i >= len(p.matches) {
		return
	}
	item := p.matches[i].item
	p.dismiss()
	if !item.Disabled && item.Action != nil {
		item.Action()
	}
}

func (p *palette) TypedKey(e *fyne.KeyEvent) {
	switch e.Name {
	case fyne.KeyEscape:
		p.dismiss()
		return
	case fyne.KeyDown:
		p.index = min(p.index+1, max(0, len(p.matches)-1))
	case fyne.KeyUp:
		p.index = max(0, p.index-1)
	default:
		p.Entry.TypedKey(e)
		return
	}
	p.draw()
}

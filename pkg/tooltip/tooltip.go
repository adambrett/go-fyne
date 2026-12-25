package tooltip

import (
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// Layer manages a single hint and its pending timer on the UI goroutine.
type Layer struct {
	delay     time.Duration
	root, tip *fyne.Container
	label     *widget.Label
	timer     *time.Timer
	owner     *Button
	id        uint64
}

// New creates an unattached layer.
func New(delay time.Duration) *Layer {
	label := widget.NewLabel("")
	label.SizeName = theme.SizeNameCaptionText
	label.Truncation = fyne.TextTruncateEllipsis
	frame := canvas.NewRectangle(theme.Color(theme.ColorNameOverlayBackground))
	frame.CornerRadius = 5
	frame.StrokeWidth = 1
	frame.StrokeColor = theme.Color(theme.ColorNameSeparator)
	tip := container.NewStack(frame, label)
	tip.Hide()
	return &Layer{delay: delay, tip: tip, label: label}
}

// Wrap places the hint above the content without capturing keyboard focus.
func (l *Layer) Wrap(content fyne.CanvasObject) fyne.CanvasObject {
	l.root = container.NewStack(content, container.NewWithoutLayout(l.tip))
	return l.root
}

// Dismiss cancels any pending hint and removes the visible one.
func (l *Layer) Dismiss() {
	l.id++
	if l.timer != nil {
		l.timer.Stop()
		l.timer = nil
	}
	l.owner = nil
	l.tip.Hide()
	if l.root != nil {
		canvas.Refresh(l.root)
	}
}

// Button embeds the normal Fyne button and its keyboard behaviour.
type Button struct {
	widget.Button
	layer *Layer
	hint  string
}

// Button creates a control attached to this layer.
func (l *Layer) Button(text string, icon fyne.Resource, hint string, run func()) *Button {
	b := &Button{layer: l, hint: hint}
	b.Text, b.Icon = text, icon
	b.OnTapped = func() {
		l.Dismiss()
		if run != nil {
			run()
		}
	}
	b.ExtendBaseWidget(b)
	return b
}

func (b *Button) MouseIn(ev *desktop.MouseEvent) {
	b.Button.MouseIn(ev)
	l := b.layer
	l.Dismiss()
	if b.hint == "" || l.root == nil {
		return
	}
	l.owner = b
	id := l.id
	if l.delay <= 0 {
		l.show(b)
		return
	}
	l.timer = time.AfterFunc(l.delay, func() {
		fyne.Do(func() {
			if l.id == id {
				l.show(b)
			}
		})
	})
}

func (b *Button) MouseOut() {
	b.Button.MouseOut()
	if b.layer.owner == b {
		b.layer.Dismiss()
	}
}

// Hide also cancels a queued hint.
func (b *Button) Hide() {
	if b.layer.owner == b {
		b.layer.Dismiss()
	}
	b.Button.Hide()
}

func (l *Layer) show(b *Button) {
	d := fyne.CurrentApp().Driver()
	c := d.CanvasForObject(b)
	if c == nil || !b.Visible() || c.Overlays().Top() != nil {
		return
	}
	p := d.AbsolutePositionForObject(b).Subtract(d.AbsolutePositionForObject(l.root))
	bounds := l.root.Size()
	size := fyne.MeasureText(b.hint, theme.CaptionTextSize(), fyne.TextStyle{}).AddWidthHeight(20, 16)
	size.Width = min(size.Width, bounds.Width)
	x := min(max(0, p.X+(b.Size().Width-size.Width)/2), bounds.Width-size.Width)
	y := p.Y + b.Size().Height + 4
	if y+size.Height > bounds.Height {
		y = max(0, p.Y-size.Height-4)
	}
	l.label.SetText(b.hint)
	l.tip.Resize(size)
	l.tip.Move(fyne.NewPos(x, y))
	l.tip.Show()
	canvas.Refresh(l.root)
}

package statusbar

import (
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

// Bar combines a status label and a determinate progress indicator.
type Bar struct {
	Content    *fyne.Container
	label      *widget.Label
	progress   *widget.ProgressBar
	base       string
	timer      *time.Timer
	generation uint64
}

// New creates a bar with no active task.
func New(text string) *Bar {
	b := &Bar{label: widget.NewLabel(text), progress: widget.NewProgressBar(), base: text}
	b.label.Truncation = fyne.TextTruncateEllipsis
	b.progress.Hide()
	b.Content = container.NewVBox(b.label, b.progress)
	return b
}

// SetText updates the persistent message under any active notice.
func (b *Bar) SetText(text string) {
	b.base = text
	if b.timer == nil {
		b.label.SetText(text)
	}
}

// Notify shows a notice until it expires or a newer notice replaces it.
func (b *Bar) Notify(text string, duration time.Duration) {
	b.Close()
	if duration <= 0 {
		return
	}
	b.label.SetText(text)
	id := b.generation
	b.timer = time.AfterFunc(duration, func() {
		fyne.Do(func() {
			if id == b.generation {
				b.Close()
			}
		})
	})
}

// Progress displays a fraction from zero to one.
func (b *Bar) Progress(value float64) { b.progress.SetValue(min(1, max(0, value))); b.progress.Show() }

// Finish hides the progress indicator.
func (b *Bar) Finish() { b.progress.Hide() }

// Close cancels outstanding notices and restores the persistent message.
func (b *Bar) Close() {
	b.generation++
	if b.timer != nil {
		b.timer.Stop()
		b.timer = nil
	}
	b.label.SetText(b.base)
}

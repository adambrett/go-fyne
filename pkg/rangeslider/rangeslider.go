package rangeslider

import (
	"math"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

const (
	radius = float32(10)
	inset  = radius + 5
)

// Slider selects an ordered pair of values on a horizontal track.
type Slider struct {
	widget.BaseWidget
	// OnChanged runs once per change to the selected interval.
	OnChanged                func(low, high float64)
	minimum, maximum, step   float64
	low, high                float64
	upper, dragging, focused bool
}

// New selects the full range. Bounds must be finite and step must be positive.
func New(low, high, step float64) *Slider {
	if !(low <= high && step > 0) || math.IsInf(high-low, 0) || math.IsInf(step, 0) || math.IsInf(low, 0) || math.IsInf(high, 0) {
		panic("rangeslider: invalid bounds or step")
	}
	s := &Slider{minimum: low, maximum: high, step: step, low: low, high: high}
	s.ExtendBaseWidget(s)
	return s
}

// Values returns the selected interval.
func (s *Slider) Values() (low, high float64) { return s.low, s.high }

// SetValues orders, clamps and snaps both ends before notifying the caller.
// A pair containing NaN is ignored.
func (s *Slider) SetValues(low, high float64) {
	if math.IsNaN(low) || math.IsNaN(high) {
		return
	}
	low, high = s.snap(min(low, high)), s.snap(max(low, high))
	if low == s.low && high == s.high {
		return
	}
	s.low, s.high = low, high
	s.Refresh()
	if s.OnChanged != nil {
		s.OnChanged(low, high)
	}
}

func (s *Slider) snap(v float64) float64 {
	if v <= s.minimum {
		return s.minimum
	}
	if v >= s.maximum {
		return s.maximum
	}
	n := math.Round((v - s.minimum) / s.step)
	value := min(s.maximum, s.minimum+n*s.step)
	if s.maximum-v < math.Abs(value-v) {
		return s.maximum
	}
	return value
}

func (s *Slider) move(v float64) {
	if s.upper {
		s.SetValues(s.low, max(s.low, v))
	} else {
		s.SetValues(min(s.high, v), s.high)
	}
}

func (s *Slider) valueAt(x float32) float64 {
	f := (x - inset) / max(1, s.Size().Width-2*inset)
	return s.minimum + float64(f)*(s.maximum-s.minimum)
}

func (s *Slider) pick(x float32) {
	v := s.valueAt(x)
	s.upper = v > s.low+(s.high-s.low)/2
	if c := fyne.CurrentApp().Driver().CanvasForObject(s); c != nil {
		c.Focus(s)
	}
	s.Refresh()
}

// Tapped moves the nearest thumb.
func (s *Slider) Tapped(e *fyne.PointEvent) {
	s.pick(e.Position.X)
	s.move(s.valueAt(e.Position.X))
}

// Dragged keeps the same thumb active until the gesture ends.
func (s *Slider) Dragged(e *fyne.DragEvent) {
	if !s.dragging {
		start := e.Position.X - e.Dragged.DX
		if s.low == s.high {
			start = e.Position.X
		}
		s.pick(start)
		s.dragging = true
	}
	s.move(s.valueAt(e.Position.X))
}

// DragEnd releases the active thumb.
func (s *Slider) DragEnd() { s.dragging = false }

// FocusGained shows the active thumb.
func (s *Slider) FocusGained() {
	s.focused = true
	s.Refresh()
}

// FocusLost hides the focus ring.
func (s *Slider) FocusLost() {
	s.focused = false
	s.Refresh()
}

// TypedRune ignores text input.
func (s *Slider) TypedRune(rune) {}

// TypedKey switches thumbs with Space and moves the active thumb.
func (s *Slider) TypedKey(e *fyne.KeyEvent) {
	v := s.low
	if s.upper {
		v = s.high
	}
	switch e.Name {
	case fyne.KeySpace:
		s.upper = !s.upper
		s.Refresh()
	case fyne.KeyHome:
		s.move(s.minimum)
	case fyne.KeyEnd:
		s.move(s.maximum)
	case fyne.KeyRight, fyne.KeyUp:
		s.move(v + s.step)
	case fyne.KeyLeft, fyne.KeyDown:
		if v == s.maximum {
			// The maximum can lie between steps or round onto the last tick.
			n := math.Floor((v - s.minimum) / s.step)
			v = s.minimum + n*s.step
			if v >= s.maximum {
				v = s.minimum + (n-1)*s.step
			}
		} else {
			v -= s.step
		}
		s.move(v)
	}
}

// CreateRenderer builds the track, selected interval and focus indicator.
func (s *Slider) CreateRenderer() fyne.WidgetRenderer {
	r := &renderer{
		slider: s,
		track:  &canvas.Rectangle{CornerRadius: 2},
		active: &canvas.Rectangle{CornerRadius: 2},
		ring:   &canvas.Circle{},
		low:    &canvas.Circle{},
		high:   &canvas.Circle{},
	}
	r.Refresh()
	return r
}

type renderer struct {
	slider          *Slider
	track, active   *canvas.Rectangle
	ring, low, high *canvas.Circle
}

func (r *renderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.track, r.active, r.ring, r.low, r.high}
}
func (r *renderer) Destroy()           {}
func (r *renderer) MinSize() fyne.Size { return fyne.NewSize(120, 36) }
func (r *renderer) Layout(size fyne.Size) {
	s := r.slider
	span := max(0, size.Width-2*inset)
	x := func(v float64) float32 {
		if s.minimum == s.maximum {
			return inset
		}
		return inset + float32((v-s.minimum)/(s.maximum-s.minimum))*span
	}
	left, right, y := x(s.low), x(s.high), size.Height/2
	r.track.Move(fyne.NewPos(inset, y-2))
	r.track.Resize(fyne.NewSize(span, 4))
	r.active.Move(fyne.NewPos(left, y-2))
	r.active.Resize(fyne.NewSize(right-left, 4))
	thumb := func(c *canvas.Circle, x, rad float32) {
		c.Move(fyne.NewPos(x-rad, y-rad))
		c.Resize(fyne.NewSize(2*rad, 2*rad))
	}
	thumb(r.low, left, radius)
	thumb(r.high, right, radius)
	if s.upper {
		left = right
	}
	thumb(r.ring, left, inset)
}

func (r *renderer) Refresh() {
	s := r.slider
	r.track.FillColor = theme.Color(theme.ColorNameDisabled)
	r.active.FillColor = theme.Color(theme.ColorNamePrimary)
	r.low.FillColor, r.high.FillColor = r.active.FillColor, r.active.FillColor
	r.ring.FillColor = theme.Color(theme.ColorNameFocus)
	if s.focused {
		r.ring.Show()
	} else {
		r.ring.Hide()
	}
	r.Layout(s.Size())
	canvas.Refresh(s)
}

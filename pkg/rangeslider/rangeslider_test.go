package rangeslider_test

import (
	"math"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"github.com/stretchr/testify/require"

	"github.com/adambrett/go-fyne/pkg/rangeslider"
)

func TestSlider_SnapAndNotify(t *testing.T) {
	// Given
	test.NewTempApp(t)
	s := rangeslider.New(3, 14, 4)
	var changes [][2]float64
	s.OnChanged = func(a, b float64) { changes = append(changes, [2]float64{a, b}) }
	// When
	s.SetValues(10, 1)
	s.SetValues(4, 11)
	s.SetValues(math.NaN(), 12)
	s.SetValues(7, 13)
	// Then
	require.Equal(t, [][2]float64{{3, 11}, {7, 14}}, changes)
	require.Panics(t, func() { rangeslider.New(0, 1, 0) })
}

func TestSlider_Keyboard(t *testing.T) {
	// Given
	test.NewTempApp(t)
	s := rangeslider.New(3, 14, 4)
	key := func(name fyne.KeyName) { s.TypedKey(&fyne.KeyEvent{Name: name}) }
	// When
	s.FocusGained()
	key(fyne.KeyRight)
	key(fyne.KeySpace)
	key(fyne.KeyLeft)
	// Then
	a, b := s.Values()
	require.Equal(t, 7.0, a)
	require.Equal(t, 11.0, b)
	key(fyne.KeyHome)
	_, b = s.Values()
	require.Equal(t, 7.0, b)
	key(fyne.KeyEnd)
	_, b = s.Values()
	require.Equal(t, 14.0, b)
	s.FocusLost()
}

func TestSlider_DragAndSeparateOverlappingThumbs(t *testing.T) {
	// Given
	test.NewTempApp(t)
	s := rangeslider.New(0, 100, 1)
	w := test.NewWindow(s)
	defer w.Close()
	s.Resize(fyne.NewSize(130, 36))
	point := func(x float32) fyne.PointEvent { return fyne.PointEvent{Position: fyne.NewPos(x, 18)} }
	drag := func(x, dx float32) { s.Dragged(&fyne.DragEvent{PointEvent: point(x), Dragged: fyne.Delta{DX: dx}}) }
	// When
	tap := point(95)
	s.Tapped(&tap)
	drag(40, 30)
	drag(105, 65)
	s.DragEnd()
	// Then
	low, high := s.Values()
	require.Equal(t, 80.0, low)
	require.Equal(t, 80.0, high)
	drag(130, 40)
	s.DragEnd()
	low, high = s.Values()
	require.Equal(t, 80.0, low)
	require.Equal(t, 100.0, high)
	fixed := rangeslider.New(4, 4, 1)
	fixed.Resize(fyne.NewSize(150, 36))
	fixed.Tapped(&tap)
	low, high = fixed.Values()
	require.Equal(t, low, high)
}

func TestSlider_FractionalStepFromMaximum(t *testing.T) {
	// Given
	test.NewTempApp(t)
	s := rangeslider.New(0.1, 0.4, 0.1)
	s.TypedKey(&fyne.KeyEvent{Name: fyne.KeySpace})
	// When
	s.TypedKey(&fyne.KeyEvent{Name: fyne.KeyLeft})
	// Then
	_, high := s.Values()
	require.InDelta(t, 0.3, high, 1e-12)
}

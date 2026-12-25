package editor

import (
	"image/color"
	"math"
	"sort"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// surface is the scrolling document plane, but its children cover only the viewport.
type surface struct {
	widget.BaseWidget
	editor   *Editor
	drawing  *fyne.Container
	focused  bool
	shift    bool
	dragging bool
	goalX    float32
	haveGoal bool
}

func newSurface(editor *Editor) *surface {
	s := &surface{editor: editor, drawing: container.NewWithoutLayout()}
	s.ExtendBaseWidget(s)
	return s
}

func (s *surface) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(s.drawing)
}

func (s *surface) MinSize() fyne.Size {
	return fyne.NewSize(1, 2*inset+float32(len(s.editor.layout.rows))*s.editor.height)
}

func (s *surface) Refresh() { s.paint() }

func (s *surface) paint() {
	e := s.editor
	start, end := e.visibleRows()
	objects := make([]fyne.CanvasObject, 0, (end-start)*4+1)
	selection := e.Selection()
	caretRow := e.layout.rowAt(e.Caret())
	base := color.NRGBAModel.Convert(theme.Color(theme.ColorNameForeground)).(color.NRGBA)
	for i := start; i < end; i++ {
		r := e.layout.rows[i]
		y := inset + float32(i)*e.height
		if selection.Start != selection.End && selection.Start <= r.last() && selection.End > r.first() {
			x := r.column(selection.Start)
			right := r.column(selection.End)
			advance := i+1 < len(e.layout.rows) && e.layout.rows[i+1].first() > r.last()
			if selection.End > r.last() && advance {
				right += e.fontSize / 3
			}
			if right > x {
				fill := theme.Color(theme.ColorNameSelection)
				if !s.focused {
					fill = theme.Color(theme.ColorNameHover)
				}
				objects = append(objects, block(x+inset, y, right-x, e.height, fill))
			}
		}
		objects = e.drawRow(objects, r, y, base)
		if s.focused && i == caretRow {
			objects = append(objects, block(inset+r.column(e.Caret()), y+1, 1.5, e.height-2, theme.Color(theme.ColorNamePrimary)))
		}
	}
	s.drawing.Objects = objects
	s.drawing.Refresh()
}

func block(x, y, width, height float32, col color.Color) *canvas.Rectangle {
	rect := canvas.NewRectangle(col)
	rect.Move(fyne.NewPos(x, y))
	rect.Resize(fyne.NewSize(width, height))
	return rect
}

type ink struct {
	text, wave color.NRGBA
}

func (e *Editor) drawRow(objects []fyne.CanvasObject, r row, y float32, base color.NRGBA) []fyne.CanvasObject {
	stops := r.stops
	from := 0
	active := ink{text: base}
	for i := range len(stops) - 1 {
		first, last := r.start+stops[i].at, r.start+stops[i+1].at
		style := e.inkFor(first, last, base)
		if i > 0 && style != active {
			objects = e.drawRun(objects, r, from, i, y, active)
			from = i
		}
		active = style
	}
	if from < len(stops)-1 {
		objects = e.drawRun(objects, r, from, len(stops)-1, y, active)
	}
	return objects
}

func (e *Editor) inkFor(start, end int, base color.NRGBA) ink {
	style := ink{text: base}
	i := sort.Search(len(e.prefixEnds), func(i int) bool { return e.prefixEnds[i] > start })
	for ; i < len(e.decorations) && e.decorations[i].Start < end; i++ {
		d := e.decorations[i]
		if d.End <= start {
			continue
		}
		if d.Foreground != nil {
			style.text = color.NRGBAModel.Convert(d.Foreground).(color.NRGBA)
		}
		if d.Squiggle != nil {
			style.wave = color.NRGBAModel.Convert(d.Squiggle).(color.NRGBA)
		}
	}
	return style
}

func (e *Editor) drawRun(objects []fyne.CanvasObject, r row, first, last int, y float32, style ink) []fyne.CanvasObject {
	a, b := r.stops[first], r.stops[last]
	text := canvas.NewText(display(e.buffer.text[r.start+a.at:r.start+b.at]), style.text)
	text.TextSize, text.TextStyle = e.fontSize, mono
	text.Move(fyne.NewPos(inset+a.x, y))
	objects = append(objects, text)
	if style.wave.A != 0 && b.x > a.x {
		objects = append(objects, squiggle(inset+a.x, y+e.height-4, b.x-a.x, style.wave))
	}
	return objects
}

func squiggle(x, y, length float32, tint color.NRGBA) *canvas.Raster {
	wave := canvas.NewRasterWithPixels(func(x, y, width, height int) color.Color {
		position := float64(x) * float64(length) / float64(width)
		target := float64(height) * (0.48 + 0.25*math.Sin(position*math.Pi/3))
		var pixel color.NRGBA
		if coverage := 1 - math.Abs(float64(y)+0.5-target)*3/float64(height); coverage > 0 {
			pixel = tint
			pixel.A = uint8(float64(tint.A) * coverage)
		}
		return pixel
	})
	wave.Move(fyne.NewPos(x, y))
	wave.Resize(fyne.NewSize(length, 3))
	return wave
}

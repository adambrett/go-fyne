package editor

import (
	"image/color"
	"math"
	"slices"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

const (
	inset        = float32(18)
	scrollGutter = float32(16)
)

var mono = fyne.TextStyle{Monospace: true}

// Snapshot lets a host analyse immutable text off the UI goroutine.
type Snapshot struct {
	Text     string
	Revision uint64
}

// Decoration changes how a range is painted, without editing or formatting it.
// For each channel, the most specific (latest-starting) decoration wins.
// At the same start offset, the later supplied decoration wins.
type Decoration struct {
	Range
	Foreground color.Color
	Squiggle   color.Color
}

// Editor holds plain UTF-8 text. Like other Fyne widgets, call its methods from
// the UI goroutine. It does not own file I/O, syntax rules, or search controls.
type Editor struct {
	widget.BaseWidget

	OnChanged          func(Snapshot)
	OnSelectionChanged func(Range)
	OnViewportChanged  func(Range)

	buffer      buffer
	layout      documentLayout
	decorations []Decoration
	prefixEnds  []int
	surface     *surface
	scroll      *container.Scroll
	fontSize    float32
	height      float32
	measure     map[string]float32
	viewport    Range
}

// New creates an editor using the active Fyne theme.
func New(text string) *Editor {
	e := &Editor{}
	e.buffer.reset(text)
	e.surface = newSurface(e)
	e.scroll = container.NewVScroll(e.surface)
	e.scroll.OnScrolled = func(fyne.Position) { e.redraw() }
	e.ExtendBaseWidget(e)
	return e
}

// Snapshot returns the current source and revision.
func (e *Editor) Snapshot() Snapshot { return Snapshot{e.buffer.text, e.buffer.revision} }

// Selection returns the ordered byte range. Caret returns its moving end.
func (e *Editor) Selection() Range { return e.buffer.cursor.selection() }
func (e *Editor) Caret() int       { return e.buffer.cursor.caret }

// Select sets the selection without scrolling. Positions are clamped to
// grapheme boundaries. Reveal can scroll separately.
func (e *Editor) Select(anchor, caret int) {
	old := e.buffer.cursor
	e.buffer.selectRange(anchor, caret)
	if old != e.buffer.cursor {
		e.notifySelection()
		e.surface.paint()
	}
}

// SetText loads another document and resets undo, decorations, and scroll.
func (e *Editor) SetText(text string) {
	e.decorations, e.prefixEnds = nil, nil
	e.buffer.reset(text)
	e.afterEdit(false)
	e.scroll.ScrollToTop()
	e.redraw()
}

// Replace applies a single undoable edit.
func (e *Editor) Replace(r Range, text string) bool {
	r.Start = boundary(e.buffer.text, r.Start)
	r.End = boundary(e.buffer.text, r.End)
	if !e.buffer.replace(r, text) {
		return false
	}
	e.shiftDecorations(r, len(text))
	e.afterEdit(true)
	return true
}

// Undo reverses the last edit.
func (e *Editor) Undo() { e.history(true) }

// Redo reapplies the last undone edit.
func (e *Editor) Redo() { e.history(false) }

func (e *Editor) history(undo bool) {
	records := e.buffer.redo
	if undo {
		records = e.buffer.undo
	}
	if len(records) == 0 {
		return
	}
	record := records[len(records)-1]
	removed, inserted := record.removed, record.inserted
	if undo {
		removed, inserted = inserted, removed
	}
	e.buffer.step(undo)
	e.shiftDecorations(Range{record.at, record.at + len(removed)}, len(inserted))
	e.afterEdit(true)
}

// SetDecorations repaints the current revision and ignores stale analysis.
// It leaves text, viewport, selection, and undo unchanged.
func (e *Editor) SetDecorations(revision uint64, decorations []Decoration) bool {
	if revision != e.buffer.revision {
		return false
	}
	e.decorations = e.decorations[:0]
	for _, d := range decorations {
		if d.Start >= 0 && d.Start < d.End && d.End <= len(e.buffer.text) {
			e.decorations = append(e.decorations, d)
		}
	}
	slices.SortStableFunc(e.decorations, func(a, b Decoration) int { return a.Start - b.Start })
	e.indexDecorations()
	e.surface.paint()
	return true
}

func (e *Editor) shiftDecorations(edit Range, inserted int) {
	shift := inserted - (edit.End - edit.Start)
	retained := e.decorations[:0]
	for _, d := range e.decorations {
		switch {
		case d.End <= edit.Start:
			retained = append(retained, d)
		case d.Start >= edit.End:
			d.Start, d.End = d.Start+shift, d.End+shift
			retained = append(retained, d)
		}
	}
	e.decorations = retained
	e.indexDecorations()
}

func (e *Editor) indexDecorations() {
	e.prefixEnds = e.prefixEnds[:0]
	end := 0
	for _, d := range e.decorations {
		end = max(end, d.End)
		e.prefixEnds = append(e.prefixEnds, end)
	}
}

// Reveal scrolls the byte offset into view without taking focus or selecting text.
func (e *Editor) Reveal(offset int) {
	e.scrollTo(offset, true)
}

// VisibleRange returns the byte range covered by the viewport.
func (e *Editor) VisibleRange() Range { return e.viewport }

// Focus takes keyboard focus if the editor is attached to a canvas.
func (e *Editor) Focus() {
	if canvas := fyne.CurrentApp().Driver().CanvasForObject(e.surface); canvas != nil {
		canvas.Focus(e.surface)
	}
}

func (e *Editor) CreateRenderer() fyne.WidgetRenderer {
	return &editorRenderer{editor: e}
}

func (e *Editor) reflow() {
	size := theme.TextSize()
	if e.fontSize != size || e.measure == nil {
		e.fontSize = size
		e.height = fyne.MeasureText("M", size, mono).Height + 5
		e.measure = make(map[string]float32)
		e.layout = documentLayout{}
	}
	width := max(e.Size().Width-2*inset-scrollGutter, 1)
	e.layout.rebuild(e.buffer.text, width, e.measureCluster)
}

func (e *Editor) measureCluster(value string) float32 {
	if width, ok := e.measure[value]; ok {
		return width
	}
	width := fyne.MeasureText(display(value), e.fontSize, mono).Width
	if len(e.measure) < 2048 {
		e.measure[value] = width
	}
	return width
}

func display(text string) string { return strings.ReplaceAll(text, "\t", "    ") }

func (e *Editor) afterEdit(caretVisible bool) {
	if e.Size().Width > 0 {
		e.reflow()
		e.scroll.Refresh()
		if caretVisible {
			e.scrollTo(e.Caret(), false)
		} else {
			e.redraw()
		}
	}
	e.notifySelection()
	if e.OnChanged != nil {
		e.OnChanged(e.Snapshot())
	}
}

func (e *Editor) notifySelection() {
	if e.OnSelectionChanged != nil {
		e.OnSelectionChanged(e.Selection())
	}
}

func (e *Editor) scrollTo(offset int, center bool) {
	if len(e.layout.rows) == 0 {
		return
	}
	top := e.scroll.Offset.Y
	y := inset + float32(e.layout.rowAt(offset))*e.height
	height := e.scroll.Size().Height
	if center {
		top = y - (height-e.height)/2
	} else if y < top {
		top = y
	} else if y+e.height > top+height {
		top = y + e.height - height
	}
	top = min(max(top, 0), max(e.surface.MinSize().Height-height, 0))
	e.scroll.ScrollToOffset(fyne.NewPos(0, top))
	e.redraw()
}

func (e *Editor) visibleRows() (int, int) {
	if e.height <= 0 {
		return 0, 0
	}
	top := (e.scroll.Offset.Y - inset) / e.height
	start := max(int(math.Floor(float64(top))), 0)
	end := int(math.Ceil(float64(top + e.scroll.Size().Height/e.height)))
	return min(start, len(e.layout.rows)), min(max(start, end), len(e.layout.rows))
}

func (e *Editor) redraw() {
	e.surface.paint()
	from, to := e.visibleRows()
	if from == to {
		return
	}
	next := Range{e.layout.rows[from].first(), e.layout.rows[to-1].last()}
	if next != e.viewport {
		e.viewport = next
		if e.OnViewportChanged != nil {
			e.OnViewportChanged(next)
		}
	}
}

type editorRenderer struct{ editor *Editor }

func (r *editorRenderer) Layout(size fyne.Size) {
	e := r.editor
	e.reflow()
	e.scroll.Resize(size)
	e.scroll.Refresh()
	e.redraw()
}

func (r *editorRenderer) MinSize() fyne.Size { return fyne.NewSize(130, 90) }
func (r *editorRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.editor.scroll}
}
func (r *editorRenderer) Refresh() { r.Layout(r.editor.Size()) }
func (r *editorRenderer) Destroy() {}

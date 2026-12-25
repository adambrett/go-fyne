package editor

import (
	"strings"
	"unicode"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
	"github.com/clipperhouse/uax29/v2/words"
)

var (
	_ desktop.Keyable   = (*surface)(nil)
	_ fyne.Shortcutable = (*surface)(nil)
	_ fyne.Tabbable     = (*surface)(nil)
)

// Leave Shift+Tab available for backward focus traversal.
func (s *surface) AcceptsTab() bool { return !s.shift }

func (s *surface) FocusGained() {
	s.focused = true
	s.paint()
}

func (s *surface) FocusLost() {
	s.focused, s.shift, s.dragging = false, false, false
	s.paint()
}

func (s *surface) KeyDown(event *fyne.KeyEvent) {
	if event.Name == desktop.KeyShiftLeft || event.Name == desktop.KeyShiftRight {
		s.shift = true
	}
}

func (s *surface) KeyUp(event *fyne.KeyEvent) {
	if event.Name == desktop.KeyShiftLeft || event.Name == desktop.KeyShiftRight {
		s.shift = false
	}
}

func (s *surface) TypedRune(r rune) {
	if !unicode.IsControl(r) {
		s.replaceSelection(string(r))
	}
}

func (s *surface) replaceSelection(text string) {
	s.haveGoal = false
	s.editor.Replace(s.editor.Selection(), text)
}

func (s *surface) TypedKey(event *fyne.KeyEvent) {
	e := s.editor
	if len(e.layout.rows) == 0 {
		return
	}
	caret := e.Caret()
	text := e.buffer.text
	selection := e.Selection()
	index := e.layout.rowAt(caret)
	r := e.layout.rows[index]
	key := event.Name
	switch key {
	case fyne.KeyBackspace, fyne.KeyDelete:
		if selection.Start == selection.End {
			if key == fyne.KeyBackspace {
				selection.Start = adjacent(text, caret, -1)
			} else {
				selection.End = adjacent(text, caret, 1)
			}
		}
		s.haveGoal = false
		e.Replace(selection, "")
	case fyne.KeyReturn, fyne.KeyEnter:
		s.replaceSelection("\n")
	case fyne.KeyTab:
		s.replaceSelection("\t")
	case fyne.KeyLeft, fyne.KeyRight:
		direction := -1
		if key == fyne.KeyRight {
			direction = 1
		}
		if !s.shift && selection.Start != selection.End {
			next := selection.Start
			if direction > 0 {
				next = selection.End
			}
			s.move(next, false)
			return
		}
		s.move(adjacent(text, caret, direction), false)
	case fyne.KeyHome:
		s.move(lineStart(text, caret), false)
	case fyne.KeyEnd:
		end := strings.IndexByte(text[caret:], '\n')
		if end < 0 {
			end = len(text) - caret
		}
		s.move(caret+end, false)
	case fyne.KeyUp, fyne.KeyDown, fyne.KeyPageUp, fyne.KeyPageDown:
		if !s.haveGoal {
			s.goalX, s.haveGoal = r.column(caret), true
		}
		step := 1
		if key == fyne.KeyPageUp || key == fyne.KeyPageDown {
			step = max(int(e.scroll.Size().Height/e.height)-1, 1)
		}
		if key == fyne.KeyUp || key == fyne.KeyPageUp {
			step = -step
		}
		target := min(max(index+step, 0), len(e.layout.rows)-1)
		if target != index {
			to := e.layout.rows[target]
			offset := to.position(s.goalX)
			if target+1 < len(e.layout.rows) && offset == to.last() && offset == e.layout.rows[target+1].first() {
				offset = adjacent(text, offset, -1)
			}
			s.move(offset, true)
		} else if step < 0 {
			s.move(0, true)
		} else {
			s.move(len(text), true)
		}
	}
}

func (s *surface) move(to int, keepGoal bool) {
	e := s.editor
	s.haveGoal = keepGoal
	anchor := to
	if s.shift {
		anchor = e.buffer.cursor.anchor
	}
	e.Select(anchor, to)
	e.scrollTo(e.Caret(), false)
}

func (s *surface) TypedShortcut(shortcut fyne.Shortcut) {
	e := s.editor
	pick := e.Selection()
	switch action := shortcut.(type) {
	case *fyne.ShortcutSelectAll:
		e.Select(0, len(e.buffer.text))
	case *fyne.ShortcutCopy:
		if pick.Start != pick.End {
			action.Clipboard.SetContent(e.buffer.text[pick.Start:pick.End])
		}
	case *fyne.ShortcutCut:
		if pick.Start != pick.End {
			action.Clipboard.SetContent(e.buffer.text[pick.Start:pick.End])
			s.replaceSelection("")
		}
	case *fyne.ShortcutPaste:
		s.replaceSelection(action.Clipboard.Content())
	case *fyne.ShortcutUndo:
		e.Undo()
	case *fyne.ShortcutRedo:
		e.Redo()
	case *desktop.CustomShortcut:
		if action.KeyName == fyne.KeyZ && action.Modifier == fyne.KeyModifierShortcutDefault|fyne.KeyModifierShift {
			e.Redo()
		}
	}
}

func (s *surface) sourceAt(pos fyne.Position) int {
	e := s.editor
	if len(e.layout.rows) == 0 || e.height <= 0 {
		return 0
	}
	i := min(max(int((pos.Y-inset)/e.height), 0), len(e.layout.rows)-1)
	return e.layout.rows[i].position(pos.X - inset)
}

func (s *surface) pointerSelect(pos fyne.Position, extend bool) {
	e := s.editor
	offset := s.sourceAt(pos)
	anchor := offset
	if extend {
		anchor = e.buffer.cursor.anchor
	}
	s.haveGoal = false
	e.Select(anchor, offset)
}

func (s *surface) MouseDown(event *desktop.MouseEvent) {
	if event.Button == desktop.MouseButtonPrimary {
		s.editor.Focus()
		s.pointerSelect(event.Position, event.Modifier&fyne.KeyModifierShift != 0)
		s.dragging = true
	}
}

func (s *surface) MouseUp(*desktop.MouseEvent) { s.dragging = false }

func (s *surface) Tapped(event *fyne.PointEvent) {
	// Desktop clicks are handled on mouse down so shift and drag share one anchor.
	if fyne.CurrentApp().Driver().Device().IsMobile() {
		s.editor.Focus()
		s.pointerSelect(event.Position, false)
	}
}

func (s *surface) DoubleTapped(event *fyne.PointEvent) {
	e := s.editor
	offset := s.sourceAt(event.Position)
	start := lineStart(e.buffer.text, offset)
	line, _, _ := strings.Cut(e.buffer.text[start:], "\n")
	tokens := words.FromString(line)
	for tokens.Next() {
		if offset >= start+tokens.Start() && offset < start+tokens.End() {
			e.Select(start+tokens.Start(), start+tokens.End())
			return
		}
	}
}

func (s *surface) Dragged(event *fyne.DragEvent) {
	if s.dragging {
		s.pointerSelect(event.Position, true)
		e := s.editor
		top := e.scroll.Offset.Y
		if event.Position.Y < top || event.Position.Y > top+e.scroll.Size().Height {
			e.scrollTo(e.Caret(), false)
		}
	}
}

func (s *surface) DragEnd() { s.dragging = false }

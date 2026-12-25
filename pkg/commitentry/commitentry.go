package commitentry

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/widget"
)

// Entry keeps a draft separate from the last committed text.
type Entry struct {
	widget.Entry
	committed string
	apply     func(string)
}

// New starts an entry with the supplied value already committed.
func New(value string, apply func(string)) *Entry {
	e := &Entry{committed: value, apply: apply}
	e.ExtendBaseWidget(e)
	e.SetText(value)
	e.OnSubmitted = func(string) { e.Commit() }
	return e
}

// Commit reports whether a valid change was accepted.
func (e *Entry) Commit() bool {
	if e.Text == e.committed || e.Validate() != nil {
		return false
	}
	e.committed = e.Text
	if e.apply != nil {
		e.apply(e.committed)
	}
	return true
}

// FocusLost commits a valid draft before focus moves on.
func (e *Entry) FocusLost() { e.Entry.FocusLost(); e.Commit() }

// TypedKey restores the last committed value on Escape.
func (e *Entry) TypedKey(key *fyne.KeyEvent) {
	if key.Name == fyne.KeyEscape {
		e.SetText(e.committed)
		return
	}
	e.Entry.TypedKey(key)
}

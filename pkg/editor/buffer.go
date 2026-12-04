package editor

import (
	"strings"

	"github.com/clipperhouse/uax29/v2/graphemes"
)

const historyLimit = 500

// Range describes a half-open range in the document's UTF-8 bytes.
type Range struct{ Start, End int }

type cursor struct{ anchor, caret int }

func (c cursor) selection() Range {
	return Range{min(c.anchor, c.caret), max(c.anchor, c.caret)}
}

type edit struct {
	at                int
	removed, inserted string
	before, after     cursor
}

type buffer struct {
	text       string
	revision   uint64
	cursor     cursor
	undo, redo []edit
}

func (b *buffer) reset(text string) {
	b.text, b.cursor = text, cursor{}
	b.revision++
	b.undo, b.redo = nil, nil
}

func (b *buffer) selectRange(anchor, caret int) {
	b.cursor = cursor{boundary(b.text, anchor), boundary(b.text, caret)}
}

func (b *buffer) replace(r Range, value string) bool {
	start, end := boundary(b.text, r.Start), boundary(b.text, r.End)
	if end < start || b.text[start:end] == value {
		return false
	}
	replaced := edit{
		at: start, removed: b.text[start:end], inserted: value, before: b.cursor,
	}
	// Keep small undo records from retaining old whole-document allocations.
	replaced.removed = strings.Clone(replaced.removed)
	replaced.inserted = strings.Clone(replaced.inserted)
	b.splice(start, end, value)
	b.selectRange(start+len(value), start+len(value))
	replaced.after = b.cursor
	if len(b.undo) == historyLimit {
		copy(b.undo, b.undo[1:])
		b.undo = b.undo[:historyLimit-1]
	}
	b.undo = append(b.undo, replaced)
	b.redo = nil
	return true
}

func (b *buffer) splice(start, end int, text string) {
	b.text = b.text[:start] + text + b.text[end:]
	b.revision++
}

func (b *buffer) step(undo bool) bool {
	from, to := &b.redo, &b.undo
	if undo {
		from, to = to, from
	}
	n := len(*from)
	if n == 0 {
		return false
	}
	record := (*from)[n-1]
	(*from)[n-1] = edit{}
	*from = (*from)[:n-1]
	*to = append(*to, record)
	if undo {
		b.splice(record.at, record.at+len(record.inserted), record.removed)
		b.cursor = record.before
	} else {
		b.splice(record.at, record.at+len(record.removed), record.inserted)
		b.cursor = record.after
	}
	return true
}

func boundary(text string, offset int) int {
	offset = min(max(0, offset), len(text))
	if offset == 0 || offset == len(text) {
		return offset
	}
	start := lineStart(text, offset)
	g := graphemes.FromString(text[start:])
	for g.Next() {
		if start+g.End() > offset {
			return start + g.Start()
		}
	}
	return offset
}

func adjacent(text string, offset, direction int) int {
	if direction < 0 {
		return boundary(text, offset-1)
	}
	if offset == len(text) {
		return offset
	}
	g := graphemes.FromString(text[offset:])
	g.Next()
	return offset + g.End()
}

# Editor

Editor provides a plain-text editing widget for Fyne applications. It supports
soft wrapping, selection, clipboard shortcuts, undo and redo, and optional
colours and wavy underlines. The source stays plain UTF-8.

The widget owns editing and display. Your application owns file I/O, highlighting
rules, and any search or document controls around the editor.

# Installation

Editor is part of `github.com/adambrett/go-fyne`:

```sh
go get github.com/adambrett/go-fyne
```

# Basic Usage

Create the editor from a string and use it as window content or put it in a
Fyne container:

```go
import "github.com/adambrett/go-fyne/pkg/editor"

view := editor.New("# A draft\n\nSome text.")
window.SetContent(view)
```

Read the current source with `view.Snapshot().Text`. Use `view.SetText(source)`
when opening a different document. Loading a document resets the selection,
scroll position, decorations, and undo history.

# Selection and Navigation

Positions use UTF-8 byte offsets. A range includes its start and excludes its
end. Caret movement and deletion respect grapheme clusters.

```go
offset := strings.Index(view.Snapshot().Text, "# Chapter 2")
if offset >= 0 {
	view.Reveal(offset)
}
```

`Reveal` scrolls without changing the selection or taking keyboard focus. Use
`Select(start, end)` to set the selection, and `Focus()` to take keyboard focus
after the widget is attached to a canvas.

Set `OnChanged`, `OnSelectionChanged`, or `OnViewportChanged` to react separately
to edits, selection changes, and the source range currently on screen.

# Highlighting

Pass the revision of the text you analysed and the ranges you want to draw:

```go
import (
	"image/color"

	"github.com/adambrett/go-fyne/pkg/editor"
)

view := editor.New("It is very old.")
snapshot := view.Snapshot()
view.SetDecorations(snapshot.Revision, []editor.Decoration{
	{
		Range:    editor.Range{Start: 6, End: 10},
		Squiggle: color.NRGBA{R: 105, G: 168, B: 229, A: 255},
	},
})
```

A decoration can set a foreground colour, a wavy underline, or both. It never
changes the text or adds an undo entry. When text changes, the widget keeps
decorations on unaffected text and drops those that cross the edit.

Call widget methods on the Fyne UI goroutine. For larger documents, take a
`Snapshot` on that goroutine, analyse it in the background, and apply the result
with `fyne.Do`. `SetDecorations` returns `false` if the revision is no longer current.
The optional [Highlight package](../highlight) provides Markdown and prose rules.

# Find and Replace

Use the [Text Search package](../textsearch) or supply your own search logic.
Matches use the same byte offsets as the editor. Select and reveal a match to
show it, or call `Replace` with a range to make one undoable edit.

# Example

Run the editor example with:

```sh
make run-editor
```

To load a file, use `go run ./examples/editor path/to/book.md`. The example
doesn't write changes back to disk. **Command/Ctrl+F** opens Find, and
**Command/Ctrl+Shift+F** opens Find and Replace.

# Testing

Run `make test` for the regular test suite, including editing, highlighting
and scrolling a generated long document on Fyne's test canvas. To benchmark
editing and undo on that document, use:

```sh
go test ./pkg/editor -run '^$' -bench '^BenchmarkLongDocumentEdit$'
```

# Limitations

The editor accepts input through Fyne's desktop keyboard and clipboard events.
It does not support live system IME composition or bidirectional layout.

The viewport rendering approach was inspired by
[Gaze](https://github.com/AmirrezaSaadi/gaze-editor). The editor does not use
Gaze source or packages.

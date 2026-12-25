# Find and replace

Search an editor, step through matches in either direction and replace one or all matches. Each replacement action takes one undo.

![Example of Find and replace](preview.png)

## Usage

Import `github.com/adambrett/go-fyne/pkg/findbar`.

```go
view := editor.New("Notes from the field")
bar := findbar.New(view)
view.OnChanged = func(editor.Snapshot) { bar.Refresh() }
view.OnSelectionChanged = func(editor.Range) { bar.Refresh() }
w.SetContent(container.NewBorder(bar.Content, nil, nil, nil, view))
```

Use `pkg/editor` for the document. Call `Refresh` from your existing callbacks to update the count after external edits or selection changes. The bar leaves those callbacks alone.

Type to select the first match. Press Enter for the next result or use the arrows to wrap in either direction. Search ignores case and treats both fields as literal text. Matches must span whole graphemes. Replace only changes a selected match.

## Try it

Run `make run-findbar` from the repository root. [View the example](../../examples/findbar/main.go).

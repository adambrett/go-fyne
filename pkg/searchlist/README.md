# Searchable selection list

Narrow a list as you type, move with the arrow keys and choose a result with Enter or a click. The callback receives the original index even when labels repeat.

![Example of Searchable selection list](preview.png)

## Usage

Import `github.com/adambrett/go-fyne/pkg/searchlist`.

```go
list := searchlist.New(names, func(i int) { openDocument(paths[i]) })
window.SetContent(list.Content)
window.Canvas().Focus(list.Search)
```

The list keeps its own snapshot of the labels. Filtering is case-insensitive and preserves order. Escape clears the query. Keep the corresponding application data in the same order.

## Try it

Run `make run-searchlist` from the repository root. [View the example](../../examples/searchlist/main.go).

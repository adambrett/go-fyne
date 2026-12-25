# Shared file picker settings

Reuse titles, file filters, suggested extensions and overwrite prompts across open and save dialogs. Keep one dialog active per picker.

![Example of Shared file picker settings](preview.png)

## Usage

Import `github.com/adambrett/go-fyne/pkg/browse`.

```go
picker := browse.NewConfigured(native.New(w), browse.Defaults{
    Extension: ".md",
    ConfirmOverwrite: true,
    Filters: browse.FileFilters{{Name: "Markdown", Patterns: []string{"*.md"}}},
})
picker.Save(browse.SaveOptions{Filename: "Notes"}, showPath)
```

Import `github.com/adambrett/go-fyne/pkg/browse/native` for the native backend. A non-empty title or non-nil filter list overrides its default. Use an empty list to show all files. Folder dialogs skip default filters. Either the defaults or the request can require overwrite confirmation.

The extension applies only to a suggested name without a suffix. The selected path always matches the dialog result, so overwrite confirmation covers the actual destination. While a dialog is open, another request only calls its own `OnClosed`. Backends must call `OnClosed` on cancellation and errors too.

## Try it

Run `make run-browse` from the repository root. [View the example](../../examples/browse/main.go).

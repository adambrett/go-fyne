# Commit entry

Apply a changed value on Enter or focus loss. Escape restores the last accepted value without triggering the callback.

![Example of Commit entry](preview.png)

## Usage

Import `github.com/adambrett/go-fyne/pkg/commitentry`.

```go
name := commitentry.New("Untitled", renameDocument)
window.SetContent(name)
```

Set `Validator` as on a normal Fyne entry. Invalid text remains editable. `SetText` changes the draft. `Commit` accepts it only when valid and changed.

## Try it

Run `make run-commitentry` from the repository root. [View the example](../../examples/commitentry/main.go).

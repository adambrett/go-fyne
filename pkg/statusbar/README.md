# Status bar

Give a task a persistent status line, show a temporary notice without losing it, and report progress independently.

![Example of Status bar](preview.png)

## Usage

Import `github.com/adambrett/go-fyne/pkg/statusbar`.

```go
bar := statusbar.New("Ready")
window.SetContent(container.NewBorder(nil, bar.Content, nil, nil, editor))
bar.Progress(0.4)
bar.Notify("Draft saved", 2*time.Second)
window.SetOnClosed(bar.Close)
```

Call these methods on the UI goroutine. `SetText` changes the message that returns after the notice. Use `Finish` to hide progress. `Close` cancels pending expiry callbacks when removing the view.

## Try it

Run `make run-statusbar` from the repository root. [View the example](../../examples/statusbar/main.go).

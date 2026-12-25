# Delayed tooltips

Share one passive tooltip across a toolbar. Hovering starts a delay, leaving or clicking dismisses it, and the tip stays inside the available space.

![Example of Delayed tooltips](preview.png)

## Usage

Import `github.com/adambrett/go-fyne/pkg/tooltip`.

```go
tips := tooltip.New(350*time.Millisecond)
save := tips.Button("Save", theme.DocumentSaveIcon(), "Save this draft", saveDraft)
window.SetContent(tips.Wrap(save))
window.SetOnClosed(tips.Dismiss)
```

Use one layer per view. Call `Dismiss` before replacing a toolbar or closing its window. A zero delay shows the hint immediately. Labels remain available when using a keyboard or touch screen.

## Try it

Run `make run-tooltip` from the repository root. [View the example](../../examples/tooltip/main.go).

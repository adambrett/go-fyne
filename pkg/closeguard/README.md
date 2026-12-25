# Unsaved changes guard

Route window close, navigation and document replacement through one guard. Repeated requests share a single pending decision.

![Example of Unsaved changes guard](preview.png)

## Usage

Import `github.com/adambrett/go-fyne/pkg/closeguard`.

```go
guard := closeguard.New(hasChanges, askToLeave)
window.SetCloseIntercept(func() {
    guard.Request(window.Close)
})
```

Call `Request` and the decision callback on the UI goroutine. The first request wins. Answer `true` after saving successfully or choosing to discard. Answer `false` to stay, including after a failed save. Clean views proceed immediately.

## Try it

Run `make run-closeguard` from the repository root. [View the example](../../examples/closeguard/main.go).

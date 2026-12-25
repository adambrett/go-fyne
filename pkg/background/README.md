# Cancellable background jobs

Run the latest preview or search off the UI goroutine. Starting another job cancels its predecessor and drops stale results, even if the old worker ignores cancellation.

![Example of Cancellable background jobs](preview.png)

## Usage

Import `github.com/adambrett/go-fyne/pkg/background`.

```go
var preview background.Job
preview.Start(ctx, func(ctx context.Context) func() {
    text := render(ctx)
    return func() { label.SetText(text) }
})
window.SetOnClosed(preview.Close)
```

Use one `Job` per independent result. Call `Start`, `Cancel` and `Close` on the UI goroutine. Only the returned function may touch widgets. Cancellation is cooperative. Use ordered writes for operations that must all finish.

## Try it

Run `make run-background` from the repository root. [View the example](../../examples/background/main.go).

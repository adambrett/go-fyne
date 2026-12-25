# Range slider

Choose a numeric interval on a single track. Tap the nearest thumb, drag either end or adjust the focused thumb with the keyboard.

![Example of Range slider](preview.png)

## Usage

Import `github.com/adambrett/go-fyne/pkg/rangeslider`.

```go
slider := rangeslider.New(0, 100, 5)
slider.OnChanged = func(low, high float64) {
    label.SetText(fmt.Sprintf("%.0f to %.0f", low, high))
}
slider.SetValues(25, 75)
```

Use `Values()` to read the ordered endpoints. Values snap to steps measured from the minimum. Both limits are reachable even when the final step is shorter. `SetValues` orders and clamps its inputs. Dragging stops at the other thumb.

Tab to focus the slider. Space switches thumbs. Arrow keys move one step. Home and End move to the active thumb’s limits.

## Try it

Run `make run-rangeslider` from the repository root. [View the example](../../examples/rangeslider/main.go).

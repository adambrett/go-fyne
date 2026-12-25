package main

import (
	"context"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/adambrett/go-fyne/pkg/background"
)

func main() {
	a := app.New()

	w := a.NewWindow("Cancellable background jobs")

	w.Resize(fyne.NewSize(520, 224))
	var job background.Job
	w.SetOnClosed(job.Close)
	state := widget.NewLabel("Select a chapter to generate a preview.")
	run := func(name string) {
		state.SetText("Rendering " + name + "…")
		job.Start(context.Background(), func(ctx context.Context) func() {
			select {
			case <-ctx.Done():
				return nil
			case <-time.After(1200 * time.Millisecond):
				return func() { state.SetText(name + " is ready.") }
			}
		})
	}
	first := widget.NewButton("Introduction", func() { run("Introduction") })
	second := widget.NewButton("Fieldwork", func() { run("Fieldwork") })
	stop := widget.NewButtonWithIcon("Cancel", theme.CancelIcon(), func() { job.Cancel(); state.SetText("Preview cancelled.") })
	w.SetContent(panel("Chapter preview", container.NewVBox(widget.NewLabel("Choose another chapter to replace a running job."), container.NewHBox(first, second), widget.NewSeparator(), container.NewBorder(nil, nil, nil, stop, state))))
	w.ShowAndRun()
}

func panel(title string, body fyne.CanvasObject) fyne.CanvasObject {
	heading := widget.NewLabel(title)
	heading.SizeName = theme.SizeNameHeadingText
	heading.TextStyle.Bold = true
	return container.New(layout.NewCustomPaddedLayout(18, 18, 20, 20), container.NewBorder(container.NewVBox(heading, widget.NewSeparator()), nil, nil, nil, body))
}

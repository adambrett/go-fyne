package main

import (
	"log"
	"os"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"

	"github.com/adambrett/go-fyne/pkg/editor"
	"github.com/adambrett/go-fyne/pkg/highlight"
)

func main() {
	source := "# A working draft\n\nShe quickly opened the very old book.\n"
	if len(os.Args) > 1 {
		data, err := os.ReadFile(os.Args[1])
		if err != nil {
			log.Fatal(err)
		}
		source = string(data)
	}
	tagger, err := highlight.NewTagger()
	if err != nil {
		log.Fatal(err)
	}
	filler := highlight.NewFillerMatcher([]string{
		"actually", "basically", "in order to", "just", "needless to say", "really", "simply", "very",
	})
	a := app.NewWithID("dev.adbr.go-fyne.editor-example")
	w := a.NewWindow("Plain Text Editor")
	view := editor.New(source)
	w.SetContent(newFindBar(w, view))
	w.Resize(fyne.NewSize(760, 640))

	analyze := func(snapshot editor.Snapshot) []highlight.Span {
		structure := highlight.Markdown(snapshot.Text)
		spans := append(structure.Spans, tagger.PartsOfSpeech(snapshot.Text, structure.Excluded)...)
		return append(spans, filler.Matches(snapshot.Text, structure.Excluded)...)
	}
	var pending *time.Timer
	view.OnChanged = func(snapshot editor.Snapshot) {
		if pending != nil {
			pending.Stop()
		}
		pending = time.AfterFunc(140*time.Millisecond, func() {
			spans := analyze(snapshot)
			fyne.Do(func() {
				if view.Snapshot().Revision == snapshot.Revision {
					view.SetDecorations(snapshot.Revision, palette(spans))
				}
			})
		})
	}
	view.SetDecorations(view.Snapshot().Revision, palette(analyze(view.Snapshot())))
	w.SetOnClosed(func() {
		if pending != nil {
			pending.Stop()
		}
	})
	w.Show()
	view.Focus()
	a.Run()
}

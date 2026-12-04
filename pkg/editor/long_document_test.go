package editor_test

import (
	"fmt"
	"image/color"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"github.com/stretchr/testify/require"

	"github.com/adambrett/go-fyne/pkg/editor"
	"github.com/adambrett/go-fyne/pkg/highlight"
	"github.com/adambrett/go-fyne/pkg/textsearch"
)

func longDocument() string {
	const paragraph = "The amber lantern really shines at dusk. A **trail marker** stands beside the café. " +
		"The sign points toward [the footbridge](https://example.test/bridge), where the creek flows under old stones.\n\n"
	body := strings.Repeat(paragraph, 32)

	var document strings.Builder
	for chapter := 1; chapter <= 32; chapter++ {
		fmt.Fprintf(&document, "# Checkpoint %02d\n\n", chapter)
		document.WriteString(body)
	}

	return document.String()
}

func TestEditor_LongDocumentKeepsHighlightingAndSelectionThroughEdits(t *testing.T) {
	// Given
	source := longDocument()
	require.Greater(t, len(source), 145_000)
	e, w := mount(t, source)
	input := focusEditor(t, e, w)
	tagger, err := highlight.NewTagger()
	require.NoError(t, err)
	markup := highlight.Markdown(source)
	prose := tagger.PartsOfSpeech(source, markup.Excluded)
	filler := highlight.NewFillerMatcher([]string{"very", "really"}).Matches(source, markup.Excluded)
	require.Greater(t, len(prose), 7000)
	require.Greater(t, len(filler), 100)

	ink := color.NRGBA{R: 145, G: 68, B: 129, A: 255}
	blue := color.NRGBA{R: 105, G: 168, B: 229, A: 255}
	toPaint := make([]editor.Decoration, 0, len(prose)+len(filler)+len(markup.Spans))
	for _, span := range append(markup.Spans, prose...) {
		toPaint = append(toPaint, editor.Decoration{
			Range: editor.Range{Start: span.Start, End: span.End}, Foreground: ink,
		})
	}
	for _, span := range filler {
		toPaint = append(toPaint, editor.Decoration{
			Range: editor.Range{Start: span.Start, End: span.End}, Squiggle: blue,
		})
	}
	snapshot := e.Snapshot()

	// When
	require.True(t, e.SetDecorations(snapshot.Revision, toPaint))
	s := editor.Range{Start: 7, End: 12}
	e.Select(s.Start, s.End)

	// Then
	for _, chapter := range []string{"# Checkpoint 02", "# Checkpoint 16", "# Checkpoint 31", "# Checkpoint 32"} {
		offset := strings.Index(source, chapter)
		require.Positive(t, offset)
		e.Reveal(offset)
		require.LessOrEqual(t, e.VisibleRange().Start, offset)
		require.Greater(t, e.VisibleRange().End, offset)
		require.Equal(t, s, e.Selection(), "scrolling must not select or edit text")
		require.Less(t, len(canvasLeaves(e)), 800, "only visible rows should be drawn")
	}
	last := strings.Index(source, "# Checkpoint 31")
	e.Reveal(last)
	start := e.VisibleRange()
	test.Scroll(w.Canvas(), fyne.NewPos(80, 140), 0, -32)
	require.NotEqual(t, start, e.VisibleRange(), "an actual scroll event should move the viewport")
	require.Equal(t, s, e.Selection())
	e.Select(last, last)
	originalViewport := e.VisibleRange()
	before := paintedText(e, "really")
	require.NotNil(t, before)
	require.Equal(t, ink, before.Color)
	require.Same(t, input, w.Canvas().Focused())
	test.Type(input, "É")
	require.Equal(t, source[:last]+"É"+source[last:], e.Snapshot().Text)
	require.Equal(t, originalViewport.Start, e.VisibleRange().Start)
	require.False(t, e.SetDecorations(snapshot.Revision, toPaint))
	after := paintedText(e, "really")
	require.NotNil(t, after)
	require.Equal(t, before.Color, after.Color, "typing should not clear unrelated highlights")
	e.Undo()
	require.Equal(t, source, e.Snapshot().Text)

	search, err := textsearch.Compile(textsearch.Query{Pattern: "trail marker"})
	require.NoError(t, err)
	require.Len(t, search.Matches(source), 32*32)
	changed := search.ReplaceAll(source, "signpost")
	require.True(t, e.Replace(editor.Range{Start: 0, End: len(source)}, changed))
	require.NotContains(t, e.Snapshot().Text, "trail marker")
	e.Undo()
	require.Equal(t, source, e.Snapshot().Text)
}

func BenchmarkLongDocumentEdit(b *testing.B) {
	source := longDocument()
	e, w := mount(b, source)
	at := strings.Index(source, "# Checkpoint 16")
	e.Reveal(at)
	e.Select(at, at)
	input := focusEditor(b, e, w)
	for b.Loop() {
		input.TypedRune('A')
		e.Undo()
	}
}

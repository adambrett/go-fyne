package highlight_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/adambrett/go-fyne/pkg/highlight"
)

func TestMarkupExcludesControlsButKeepsVisibleLinkLabels(t *testing.T) {
	text := "---\r\ntitle: Very\r\n---\r\n# Very bright\n<!-- very -->\n[Very](https://very.test)\n" +
		"::: very\nBody.\n---\n" + "\x60\x60\x60 go\nvery\n\x60\x60\x60\n\x60very\x60\n"
	m := highlight.Markdown(text)
	filler := highlight.NewFillerMatcher([]string{"very"})
	matches := filler.Matches(text, m.Excluded)
	require.Len(t, matches, 2)
	require.Equal(t, strings.Index(text, "Very bright"), matches[0].Start)
	require.Equal(t, strings.Index(text, "[Very]")+1, matches[1].Start)
	require.NotEmpty(t, m.Spans)
	require.Empty(t, filler.Matches("~~~\nvery", highlight.Markdown("~~~\nvery").Excluded))
	require.Len(t, filler.Matches("---\nvery\n---", highlight.Markdown("---\nvery\n---").Excluded), 1)
}

func TestFillerVocabularyUsesUnicodeBoundariesAndLongestPhrases(t *testing.T) {
	f := highlight.NewFillerMatcher([]string{"", "order", "in order to", "very"})
	text := "évery veryfish Very IN ORDER TO, very\u0301 _very very2"
	matches := f.Matches(text, nil)
	require.Len(t, matches, 2)
	require.Equal(t, "Very", text[matches[0].Start:matches[0].End])
	require.Equal(t, "IN ORDER TO", text[matches[1].Start:matches[1].End])
	require.Empty(t, highlight.NewFillerMatcher(nil).Matches(text, nil))
}

func TestAnUnclosedCommentInsideCodeDoesNotHideFollowingProse(t *testing.T) {
	filler := highlight.NewFillerMatcher([]string{"very"})
	for _, source := range []string{
		"~~~\n<!-- very\n~~~\nvery",
		"\x60<!-- very\x60\nvery",
		"<!--\n~~~\nvery\n-->\nvery",
		"[Label](<!--very)\nvery",
	} {
		matches := filler.Matches(source, highlight.Markdown(source).Excluded)
		require.Equal(t, []highlight.Span{
			{Range: highlight.Range{Start: len(source) - 4, End: len(source)}, Kind: highlight.Filler},
		}, matches)
	}
}

func TestPartOfSpeechUsesContextAndReturnsSourceByteRanges(t *testing.T) {
	tagger, err := highlight.NewTagger()
	require.NoError(t, err)
	text := "“They book the trip.” Read the book. The curious cat quickly slept and dreamed. <!-- quiet -->"
	var books []highlight.Kind
	parts := make(map[string]highlight.Kind)
	for _, span := range tagger.PartsOfSpeech(text, highlight.Markdown(text).Excluded) {
		word := text[span.Start:span.End]
		require.NotEqual(t, "quiet", word)
		parts[word] = span.Kind
		if word == "book" {
			books = append(books, span.Kind)
		}
	}
	require.Equal(t, []highlight.Kind{highlight.Verb, highlight.Noun}, books)
	require.Equal(t, highlight.Adjective, parts["curious"])
	require.Equal(t, highlight.Adverb, parts["quickly"])
	require.Equal(t, highlight.Conjunction, parts["and"])
}

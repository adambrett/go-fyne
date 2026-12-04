package textsearch_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/adambrett/go-fyne/pkg/textsearch"
)

func TestLiteralSearchPreservesUnicodeByteOffsetsAndReplacement(t *testing.T) {
	s, err := textsearch.Compile(textsearch.Query{Pattern: "café."})
	require.NoError(t, err)
	text := "茶 CAFÉ. caféx café."
	require.Equal(t, []textsearch.Match{{Start: 4, End: 10}, {Start: 18, End: 24}}, s.Matches(text))
	require.Equal(t, "茶 $1 caféx $1", s.ReplaceAll(text, "$1"))
}

func TestRegexSearchAndEmptyQuery(t *testing.T) {
	s, err := textsearch.Compile(textsearch.Query{Pattern: "(cat)s?", Regex: true, CaseSensitive: true})
	require.NoError(t, err)
	require.Equal(t, "Cats pet:cat pet:cat", s.ReplaceAll("Cats cats cat", "pet:$1"))
	_, err = textsearch.Compile(textsearch.Query{Pattern: "(", Regex: true})
	require.Error(t, err)
	empty, err := textsearch.Compile(textsearch.Query{})
	require.NoError(t, err)
	require.Empty(t, empty.Matches("a"))
	require.Equal(t, "a", empty.ReplaceAll("a", "b"))
}

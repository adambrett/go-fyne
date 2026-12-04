package highlight

import (
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/jdkato/prose/v3/tag"
	"github.com/jdkato/prose/v3/tokenize"
)

// Tagger classifies English prose using a local, reusable language model.
type Tagger struct {
	tokens *tokenize.Tokenizer
	model  *tag.Tagger
}

// NewTagger loads the English part-of-speech model.
func NewTagger() (*Tagger, error) {
	model, err := tag.New()
	if err != nil {
		return nil, err
	}
	return &Tagger{tokens: tokenize.New(), model: model}, nil
}

// PartsOfSpeech classifies complete regions of prose, in source order.
// Excluded ranges split the input so their contents cannot affect the tagger.
func (t *Tagger) PartsOfSpeech(source string, excluded []Range) []Span {
	var annotated []Span
	for _, r := range proseRanges(source, excluded) {
		tokens := t.tokens.Tokenize(source[r.Start:r.End])
		t.model.TagTokens(tokens)
		for _, token := range tokens {
			if kind, ok := part(token.Tag); ok {
				annotated = append(annotated, Span{Range{r.Start + token.Start, r.Start + token.End()}, kind})
			}
		}
	}
	return annotated
}

func part(tag string) (Kind, bool) {
	switch {
	case strings.HasPrefix(tag, "NN"):
		return Noun, true
	case strings.HasPrefix(tag, "VB"), tag == "MD":
		return Verb, true
	case strings.HasPrefix(tag, "JJ"):
		return Adjective, true
	case strings.HasPrefix(tag, "RB"), tag == "WRB":
		return Adverb, true
	case tag == "CC":
		return Conjunction, true
	}
	return 0, false
}

// FillerMatcher matches a caller-supplied writing vocabulary.
type FillerMatcher struct{ phrases *regexp.Regexp }

// NewFillerMatcher matches phrases case-insensitively and prefers longer phrases
// over overlapping shorter ones.
func NewFillerMatcher(phrases []string) *FillerMatcher {
	var literal []string
	for _, phrase := range phrases {
		if phrase = strings.TrimSpace(phrase); phrase != "" {
			literal = append(literal, regexp.QuoteMeta(phrase))
		}
	}
	if len(literal) == 0 {
		return &FillerMatcher{}
	}
	slices.SortStableFunc(literal, func(a, b string) int { return len(b) - len(a) })
	return &FillerMatcher{regexp.MustCompile("(?i:" + strings.Join(literal, "|") + ")")}
}

// Matches finds whole words and phrases without colouring excluded regions.
func (f *FillerMatcher) Matches(source string, excluded []Range) []Span {
	var matches []Span
	if f.phrases == nil {
		return matches
	}
	for _, r := range proseRanges(source, excluded) {
		for _, loc := range f.phrases.FindAllStringIndex(source[r.Start:r.End], -1) {
			start, end := r.Start+loc[0], r.Start+loc[1]
			before, _ := utf8.DecodeLastRuneInString(source[:start])
			after, _ := utf8.DecodeRuneInString(source[end:])
			if !wordRune(before) && !wordRune(after) {
				matches = append(matches, Span{Range{start, end}, Filler})
			}
		}
	}
	return matches
}

func wordRune(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsNumber(r) || unicode.IsMark(r) || r == '_'
}

func proseRanges(source string, excluded []Range) []Range {
	cursor := 0
	var ranges []Range
	for _, r := range mergeRanges(slices.Clone(excluded)) {
		start := min(max(r.Start, cursor), len(source))
		if start > cursor {
			ranges = append(ranges, Range{cursor, start})
		}
		cursor = min(max(r.End, start), len(source))
	}
	if cursor < len(source) {
		ranges = append(ranges, Range{cursor, len(source)})
	}
	return ranges
}

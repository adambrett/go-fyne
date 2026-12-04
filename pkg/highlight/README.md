# Highlight

Highlight identifies ranges in plain UTF-8 text. It can mark Markdown syntax,
classify English words by part of speech, and match a list of filler phrases.
It doesn't depend on Fyne or decide how to display the results.

# Installation

Highlight is part of `github.com/adambrett/go-fyne`:

```sh
go get github.com/adambrett/go-fyne
```

# Basic Usage

Analyse Markdown separately from its prose:

```go
import "github.com/adambrett/go-fyne/pkg/highlight"

source := "# A draft\n\nIt is very old."
markup := highlight.Markdown(source)
filler := highlight.NewFillerMatcher([]string{"very", "in order to"})
matches := filler.Matches(source, markup.Excluded)
```

Each match has a `Kind` and a half-open UTF-8 byte range. For example,
`source[matches[0].Start:matches[0].End]` is `"very"` in this example.
Map kinds to colours or underlines in your application.

# Markdown

`Markdown` returns two sets of ranges:

- `Spans` marks visible syntax that the application can dim independently.
- `Excluded` marks regions to skip in prose analysis, such as front matter,
  comments, code, link destinations, and section control lines.

Visible link labels remain eligible for prose analysis. The Markdown pass
recognises common source markers. It isn't a full CommonMark parser.

# Parts of Speech

Create the tagger once and reuse it for later snapshots:

```go
tagger, err := highlight.NewTagger()
if err != nil {
	return err
}

parts := tagger.PartsOfSpeech(source, markup.Excluded)
```

The tagger uses the English model from [prose/v3](https://github.com/jdkato/prose).
It runs locally and reports nouns, verbs, adjectives, adverbs, and conjunctions.
Word classification depends on context: the same word can receive different
tags in different sentences.

# Filler Phrases

Pass your own vocabulary to `NewFillerMatcher`. Matching is case-insensitive,
checks Unicode word boundaries, and prefers longer phrases when matches
overlap. Pass `nil` as the excluded ranges to analyse plain prose without a
Markdown pass.

# Example

```sh
make run-editor
```

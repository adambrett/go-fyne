# Text Search

Text Search finds and replaces text without depending on Fyne. The application
owns the search controls, wrap-around navigation, and undo behaviour.

# Installation

Text Search is part of `github.com/adambrett/go-fyne`:

```sh
go get github.com/adambrett/go-fyne
```

# Basic Usage

Compile the query once, then apply it to any version of the text:

```go
import "github.com/adambrett/go-fyne/pkg/textsearch"

source := "Read the Book. Close the book."
search, err := textsearch.Compile(textsearch.Query{Pattern: "book"})
if err != nil {
	return err
}

matches := search.Matches(source)
updated := search.ReplaceAll(source, "guide")
```

Queries are literal and case-insensitive by default. Set `CaseSensitive` for
exact casing or `Regex` to use Go's regular expression syntax. An empty
pattern matches nothing.

`Matches` returns non-overlapping, half-open UTF-8 byte ranges in document
order. In this example, `source[matches[0].Start:matches[0].End]` is `"Book"`.

# Regular Expressions

Use a regex when matching a pattern rather than a literal word:

```go
search, err := textsearch.Compile(textsearch.Query{
	Pattern:       "(Chapter) ([0-9]+)",
	CaseSensitive: true,
	Regex:         true,
})
if err != nil {
	return err
}

updated := search.ReplaceAll("Chapter 2", "$1 $2: Draft")
```

Invalid expressions return an error from `Compile`. Replacement strings
expand captures such as `$1` only in regex mode. `ReplaceAll` returns a new
string and doesn't edit the source.

# Example

Run `make run-editor` to see Text Search used by the example's Find and Replace
bar. The [Editor README](../editor) shows how to use match ranges for selection
and navigation.

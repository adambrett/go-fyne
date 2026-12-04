package highlight

// Kind is the semantic meaning of a display annotation.
type Kind uint8

const (
	Structure Kind = iota
	Noun
	Verb
	Adjective
	Adverb
	Conjunction
	Filler
)

// Range is a half-open UTF-8 byte range in the original text.
type Range struct{ Start, End int }

// Span associates a source range with a highlighting category.
type Span struct {
	Range
	Kind Kind
}

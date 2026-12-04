package textsearch

import "regexp"

// Match identifies a half-open byte range in the source.
type Match struct{ Start, End int }

// Query describes a literal or regular expression search.
type Query struct {
	Pattern       string
	CaseSensitive bool
	Regex         bool
}

// Search is a compiled query, reusable across document revisions.
type Search struct {
	pattern *regexp.Regexp
	regex   bool
}

// Compile prepares a query. An empty query never matches.
func Compile(query Query) (*Search, error) {
	if query.Pattern == "" {
		return &Search{}, nil
	}
	pattern := query.Pattern
	if !query.Regex {
		pattern = regexp.QuoteMeta(pattern)
	}
	if !query.CaseSensitive {
		pattern = "(?i)" + pattern
	}
	compiled, err := regexp.Compile(pattern)
	if err != nil {
		return nil, err
	}
	return &Search{pattern: compiled, regex: query.Regex}, nil
}

// Matches returns non-overlapping matches in document order.
func (s *Search) Matches(source string) []Match {
	if s.pattern == nil {
		return nil
	}
	indexes := s.pattern.FindAllStringIndex(source, -1)
	matches := make([]Match, 0, len(indexes))
	for _, index := range indexes {
		matches = append(matches, Match{index[0], index[1]})
	}
	return matches
}

// ReplaceAll replaces every match. $1 and named captures expand only in regex mode.
func (s *Search) ReplaceAll(source, replacement string) string {
	if s.pattern == nil {
		return source
	}
	if s.regex {
		return s.pattern.ReplaceAllString(source, replacement)
	}
	return s.pattern.ReplaceAllLiteralString(source, replacement)
}

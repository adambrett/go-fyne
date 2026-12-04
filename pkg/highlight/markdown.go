package highlight

import (
	"regexp"
	"slices"
	"strings"
)

var (
	inlineCode  = regexp.MustCompile("\x60[^\x60\\n]+\x60")
	linkTail    = regexp.MustCompile("\\]\\([^\\n)]*\\)")
	punctuation = regexp.MustCompile("(?m)^[\\t ]*(?:#{1,6}|>|[-+*]|[0-9]+[.)])[\\t ]+|[*_~]+|!?\\[")
)

// Markup separates visible source decorations from regions to skip in prose analysis.
type Markup struct {
	Spans    []Span
	Excluded []Range
}

// Markdown identifies source markers without replacing them with rendered Markdown.
// It keeps link labels in prose, but excludes link destinations, YAML, comments,
// code, and section-control lines.
func Markdown(source string) Markup {
	var result Markup
	add := func(start, end int, exclude bool) {
		result.Spans = append(result.Spans, Span{Range{start, end}, Structure})
		if exclude {
			result.Excluded = append(result.Excluded, Range{start, end})
		}
	}
	matterEnd := frontMatterEnd(source)
	if matterEnd > 0 {
		add(0, matterEnd, true)
	}
	fenceStart, fenceWidth := 0, 0
	var fenceByte byte
	commentStart := -1
	start := 0
	for raw := range strings.SplitSeq(source, "\n") {
		line := strings.TrimSpace(raw)
		end := start + len(raw)
		if start >= matterEnd {
			char, width := fencePrefix(line)
			switch {
			case commentStart >= 0:
				commentStart = scanInline(raw, start, commentStart, add)
			case fenceWidth > 0:
				if char == fenceByte && width >= fenceWidth && strings.TrimSpace(line[width:]) == "" {
					add(fenceStart, end, true)
					fenceWidth = 0
				}
			case width >= 3:
				fenceStart, fenceByte, fenceWidth = start, char, width
			case line == "---" || strings.HasPrefix(line, ":::"):
				add(start, end, true)
			default:
				commentStart = scanInline(raw, start, -1, add)
			}
		}
		start = end + 1
	}
	if fenceWidth > 0 {
		add(fenceStart, len(source), true)
	}
	if commentStart >= 0 {
		add(commentStart, len(source), true)
	}
	for _, location := range punctuation.FindAllStringIndex(source, -1) {
		add(location[0], location[1], false)
	}
	result.Excluded = mergeRanges(result.Excluded)
	return result
}

// Skip block-looking syntax inside comments and ignore comment openers in code
// or link destinations. Inline tokens are evaluated from left to right.
func scanInline(line string, offset, comment int, add func(int, int, bool)) int {
	consumed := 0
	for consumed < len(line) {
		if comment >= 0 {
			end := strings.Index(line[consumed:], "-->")
			if end < 0 {
				return comment
			}
			consumed += end + len("-->")
			add(comment, offset+consumed, true)
			comment = -1
			continue
		}
		next := line[consumed:]
		switch {
		case next[0] == '\\':
			consumed += min(2, len(next))
		case strings.HasPrefix(next, "<!--"):
			comment = offset + consumed
			consumed += len("<!--")
		case next[0] == '\x60':
			if match := inlineCode.FindStringIndex(next); match != nil && match[0] == 0 {
				add(offset+consumed, offset+consumed+match[1], true)
				consumed += match[1]
			} else {
				consumed++
			}
		case strings.HasPrefix(next, "]("):
			if match := linkTail.FindStringIndex(next); match != nil && match[0] == 0 {
				add(offset+consumed, offset+consumed+match[1], true)
				consumed += match[1]
			} else {
				consumed++
			}
		default:
			consumed++
		}
	}
	return comment
}

func frontMatterEnd(source string) int {
	first, rest, found := strings.Cut(source, "\n")
	if !found || strings.TrimRight(first, "\t \r") != "---" {
		return 0
	}
	offset := len(first) + 1
	hasKey := false
	for line := range strings.SplitSeq(rest, "\n") {
		offset += len(line)
		if strings.TrimRight(line, "\t \r") == "---" {
			if hasKey {
				return offset
			}
			return 0
		}
		hasKey = hasKey || strings.Contains(line, ":")
		offset++
	}
	return 0
}

func fencePrefix(line string) (byte, int) {
	if line == "" || line[0] != '\x60' && line[0] != '~' {
		return 0, 0
	}
	return line[0], len(line) - len(strings.TrimLeft(line, line[:1]))
}

func mergeRanges(ranges []Range) []Range {
	slices.SortFunc(ranges, func(a, b Range) int { return a.Start - b.Start })
	var merged []Range
	for _, r := range ranges {
		if n := len(merged); n > 0 && r.Start <= merged[n-1].End {
			merged[n-1].End = max(merged[n-1].End, r.End)
		} else {
			merged = append(merged, r)
		}
	}
	return merged
}

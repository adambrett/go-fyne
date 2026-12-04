package editor

import (
	"sort"
	"strings"
	"unicode"

	"github.com/clipperhouse/uax29/v2/graphemes"
)

// stop records a caret position within a logical line.
type stop struct {
	at int
	x  float32
}

type row struct {
	start int
	stops []stop
}

func (r row) first() int { return r.start + r.stops[0].at }
func (r row) last() int  { return r.start + r.stops[len(r.stops)-1].at }

func (r row) column(offset int) float32 {
	i := sort.Search(len(r.stops), func(i int) bool { return r.start+r.stops[i].at >= offset })
	return r.stops[min(i, len(r.stops)-1)].x
}

func (r row) position(x float32) int {
	i := sort.Search(len(r.stops)-1, func(i int) bool {
		return x < (r.stops[i].x+r.stops[i+1].x)/2
	})
	return r.start + r.stops[i].at
}

type documentLayout struct {
	width float32
	lines map[string][][]stop
	rows  []row
}

func (l *documentLayout) rebuild(source string, width float32, measure func(string) float32) {
	previous := l.lines
	if l.width != width {
		previous = nil
	}
	next := make(map[string][][]stop)
	l.width = width
	l.rows = l.rows[:0]
	start := 0
	for logical := range strings.SplitSeq(source, "\n") {
		line := strings.TrimSuffix(logical, "\r")
		wrapped, ok := next[line]
		if !ok {
			wrapped, ok = previous[line]
		}
		if !ok {
			wrapped = wrap(line, width, measure)
		}
		next[line] = wrapped
		for _, stops := range wrapped {
			l.rows = append(l.rows, row{start, stops})
		}
		start += len(logical) + 1
	}
	l.lines = next
}

func (l *documentLayout) rowAt(offset int) int {
	i := sort.Search(len(l.rows), func(i int) bool { return l.rows[i].first() > offset })
	return max(i-1, 0)
}

type cluster struct {
	end        int
	width      float32
	breakAfter bool
}

func wrap(line string, width float32, measure func(string) float32) [][]stop {
	var clusters []cluster
	g := graphemes.FromString(line)
	for g.Next() {
		part := g.Value()
		clusters = append(clusters, cluster{g.End(), measure(part), strings.TrimFunc(part, unicode.IsSpace) == ""})
	}
	if len(clusters) == 0 {
		return [][]stop{{{}}}
	}
	var rows [][]stop
	from, offset := 0, 0
	for from < len(clusters) {
		to, wordEnd := from, from
		var x float32
		for to < len(clusters) && (to == from || x+clusters[to].width <= width) {
			x += clusters[to].width
			to++
			if clusters[to-1].breakAfter {
				wordEnd = to
			}
		}
		if to < len(clusters) && wordEnd > from {
			to = wordEnd
		}
		stops := make([]stop, 1, to-from+1)
		stops[0].at = offset
		x = 0
		for _, c := range clusters[from:to] {
			x += c.width
			stops = append(stops, stop{c.end, x})
		}
		rows = append(rows, stops)
		from, offset = to, clusters[to-1].end
	}
	return rows
}

func lineStart(text string, offset int) int {
	return strings.LastIndexByte(text[:offset], '\n') + 1
}

package shelix

import (
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"

	"go.hasen.dev/shirei/widgets"
)

func (p Position) lp() widgets.LinePos { return widgets.LinePos{Line: p.Line, Rune: p.Rune} }

func fromLinePos(p widgets.LinePos) Position { return Position{Line: p.Line, Rune: p.Rune} }

// snapshot is a frame-local flattened view of a document. Lines are joined
// with '\n' so motions can cross line boundaries without special cases.
// Positions remain LinePos-compatible gap indices.
type snapshot struct {
	doc    *widgets.TextDocument
	lines  []string
	starts []int
	runes  []rune
}

func newSnapshot(doc *widgets.TextDocument) *snapshot {
	n := doc.LineCount()
	s := &snapshot{doc: doc, lines: make([]string, n), starts: make([]int, n)}
	total := 0
	for i := 0; i < n; i++ {
		line := doc.Line(i)
		s.lines[i] = line
		s.starts[i] = total
		total += utf8.RuneCountInString(line)
		if i+1 < n {
			total++ // newline
		}
	}
	s.runes = make([]rune, 0, total)
	for i, line := range s.lines {
		if i > 0 {
			s.runes = append(s.runes, '\n')
		}
		s.runes = append(s.runes, []rune(line)...)
	}
	return s
}

func (s *snapshot) len() int { return len(s.runes) }

func (s *snapshot) lineCount() int { return len(s.lines) }

func (s *snapshot) lineLen(line int) int {
	if line < 0 || line >= len(s.lines) {
		return 0
	}
	return len([]rune(s.lines[line]))
}

func (s *snapshot) flat(p Position) int {
	p = s.clamp(p)
	return s.starts[p.Line] + min(p.Rune, s.lineLen(p.Line))
}

func (s *snapshot) pos(flat int) Position {
	if flat <= 0 {
		return Position{}
	}
	if flat >= s.len() {
		last := len(s.lines) - 1
		return Position{Line: last, Rune: s.lineLen(last)}
	}
	line := sort.Search(len(s.starts), func(i int) bool { return s.starts[i] > flat }) - 1
	return Position{Line: line, Rune: flat - s.starts[line]}
}

func (s *snapshot) clamp(p Position) Position {
	if p.Line < 0 {
		p.Line = 0
		p.Rune = 0
	}
	if p.Line >= len(s.lines) {
		p.Line = max(0, len(s.lines)-1)
		p.Rune = s.lineLen(p.Line)
	}
	if p.Rune < 0 {
		p.Rune = 0
	}
	p.Rune = min(p.Rune, s.lineLen(p.Line))
	return p
}

// lineStartFlat is the first rune of a line.
func (s *snapshot) lineStartFlat(line int) int {
	line = min(max(0, line), len(s.lines)-1)
	return s.starts[line]
}

// lineEndFlat is the gap before the line terminator (or the end of text).
func (s *snapshot) lineEndFlat(line int) int {
	line = min(max(0, line), len(s.lines)-1)
	return s.starts[line] + s.lineLen(line)
}

// lineEndInclusive is one past the terminator, i.e. the start of the next
// line; the full line including its newline is [lineStartFlat, lineEndInclusive).
func (s *snapshot) lineEndInclusive(line int) int {
	if line+1 < len(s.lines) {
		return s.starts[line+1]
	}
	return s.lineEndFlat(line)
}

func (s *snapshot) firstNonWhitespaceFlat(line int) int {
	start := s.lineStartFlat(line)
	end := s.lineEndFlat(line)
	for i := start; i < end; i++ {
		if !isSpaceRune(s.runes[i]) {
			return i
		}
	}
	return end
}

func (s *snapshot) lineOf(flat int) int { return s.pos(flat).Line }

func (s *snapshot) textFlat(from, to int) string {
	from = min(max(0, from), s.len())
	to = min(max(from, to), s.len())
	return string(s.runes[from:to])
}

func (s *snapshot) cursorFlat(sel Selection) int {
	a, h := s.flat(sel.Anchor), s.flat(sel.Head)
	if h > a {
		return h - 1
	}
	return h
}

func (s *snapshot) selRange(sel Selection) (from, to int) {
	a, h := s.flat(sel.Anchor), s.flat(sel.Head)
	if a > h {
		return h, a
	}
	return a, h
}

// pointSel is Helix's block cursor: a one-grapheme selection, or a zero-width
// caret at the end of the document.
func (s *snapshot) pointSel(flat int) Selection {
	flat = min(max(0, flat), s.len())
	p := s.pos(flat)
	if flat >= s.len() {
		return Selection{Anchor: p, Head: p}
	}
	return Selection{Anchor: p, Head: s.pos(flat + 1)}
}

// extendSel applies Helix's put_cursor(extend) rule to a target character.
// Crossing the anchor flips it to the old head so the selection keeps both
// sides, exactly like a block cursor extending in the other direction.
func (s *snapshot) extendSel(sel Selection, target int) Selection {
	if s.len() == 0 {
		return Selection{}
	}
	target = min(max(0, target), s.len()-1)
	a, h := s.flat(sel.Anchor), s.flat(sel.Head)
	anchor := a
	switch {
	case h >= a && target < a:
		anchor = min(a+1, s.len())
	case h < a && target >= a:
		anchor = max(a-1, 0)
	}
	var head Position
	if anchor <= target {
		head = s.pos(min(target+1, s.len()))
	} else {
		head = s.pos(target)
	}
	return Selection{Anchor: s.pos(anchor), Head: head}
}

// forwardSel is a directional range from start to target (exclusive).
func (s *snapshot) forwardSel(start, target int) Selection {
	start = min(max(0, start), s.len())
	target = min(max(0, target), s.len())
	if target < start {
		start, target = target, start
	}
	if target == start && target < s.len() {
		target++
	}
	return Selection{Anchor: s.pos(start), Head: s.pos(target)}
}

// backwardSel is a directional range whose head is at target (start is the
// original head gap).
func (s *snapshot) backwardSel(start, target int) Selection {
	start = min(max(0, start), s.len())
	target = min(max(0, target), s.len())
	if target > start {
		start, target = target, start
	}
	if target == start && start > 0 {
		target--
	}
	return Selection{Anchor: s.pos(start), Head: s.pos(target)}
}

func isSpaceRune(r rune) bool {
	return r == '\n' || r == '\r' || r == '\t' || r == ' ' || unicode.IsSpace(r)
}

type runeClass uint8

const (
	classSpace runeClass = iota
	classWord
	classPunct
)

func classify(r rune) runeClass {
	switch {
	case unicode.IsSpace(r):
		return classSpace
	case r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r):
		return classWord
	default:
		return classPunct
	}
}

func isWordRune(r rune) bool { return classify(r) == classWord }

// nextWordStart leaves the current word, crosses whitespace, and stops at the
// first non-space rune of the next word.
func (s *snapshot) nextWordStart(from int, big bool) int {
	n := s.len()
	if from >= n {
		return n
	}
	i := from
	if !spaceAt(s.runes, i) {
		class := classAt(s.runes, i, big)
		for i < n && !spaceAt(s.runes, i) && classAt(s.runes, i, big) == class {
			i++
		}
	}
	for i < n && spaceAt(s.runes, i) {
		i++
	}
	return i
}

func (s *snapshot) nextWordEnd(from int, big bool) int {
	n := s.len()
	if from >= n {
		return n
	}
	i := from
	if spaceAt(s.runes, i) {
		for i < n && spaceAt(s.runes, i) {
			i++
		}
		if i >= n {
			return n - 1
		}
	}
	class := classAt(s.runes, i, big)
	for i+1 < n && !spaceAt(s.runes, i+1) && classAt(s.runes, i+1, big) == class {
		i++
	}
	return i
}

func (s *snapshot) prevWordStart(from int, big bool) int {
	if from <= 0 {
		return 0
	}
	i := from - 1
	for i > 0 && spaceAt(s.runes, i) {
		i--
	}
	if spaceAt(s.runes, i) {
		return i
	}
	class := classAt(s.runes, i, big)
	for i > 0 && !spaceAt(s.runes, i-1) && classAt(s.runes, i-1, big) == class {
		i--
	}
	return i
}

func spaceAt(runes []rune, i int) bool {
	return i >= len(runes) || isSpaceRune(runes[i])
}

func classAt(runes []rune, i int, big bool) runeClass {
	if i >= len(runes) || isSpaceRune(runes[i]) {
		return classSpace
	}
	if big {
		return classWord
	}
	return classify(runes[i])
}

// paragraph helpers: a paragraph is a run of non-empty lines.
func (s *snapshot) nextParagraphFlat(from int) int {
	line := s.lineOf(from)
	for line < len(s.lines) && strings.TrimSpace(s.lines[line]) != "" {
		line++
	}
	for line < len(s.lines) && strings.TrimSpace(s.lines[line]) == "" {
		line++
	}
	if line >= len(s.lines) {
		return s.len()
	}
	return s.firstNonWhitespaceFlat(line)
}

func (s *snapshot) prevParagraphFlat(from int) int {
	line := s.lineOf(from)
	// Walk to the start of the current paragraph.
	for line > 0 && strings.TrimSpace(s.lines[line-1]) != "" {
		line--
	}
	// Cross the blank separator, then walk up the previous paragraph.
	for line > 0 && strings.TrimSpace(s.lines[line-1]) == "" {
		line--
	}
	for line > 0 && strings.TrimSpace(s.lines[line-1]) != "" {
		line--
	}
	return s.firstNonWhitespaceFlat(line)
}

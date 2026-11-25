package shelix

import (
	"strings"

	"go.hasen.dev/shirei/widgets"
)

func surroundPair(r rune) (open, close rune, ok bool) {
	switch r {
	case '(':
		return '(', ')', true
	case '[':
		return '[', ']', true
	case '{':
		return '{', '}', true
	case '<':
		return '<', '>', true
	case ')':
		return '(', ')', true
	case ']':
		return '[', ']', true
	case '}':
		return '{', '}', true
	case '>':
		return '<', '>', true
	case '\'', '"', '`':
		return r, r, true
	}
	return 0, 0, false
}

func (s *State) surroundAdd(doc *widgets.TextDocument, r rune) {
	open, close, ok := surroundPair(r)
	if !ok {
		s.message = "not a surround character: " + string(r)
		return
	}
	sn := newSnapshot(doc)
	from, to := sn.selRange(s.Sel)
	// Insert the closing character first so the opening insertion does not
	// shift its position.
	s.replaceRange(doc, sn.pos(to), sn.pos(to), string(close))
	s.replaceRange(doc, sn.pos(from), sn.pos(from), string(open))
	sn = newSnapshot(doc)
	s.Sel = Selection{Anchor: sn.pos(from + 1), Head: sn.pos(to + 1)}
	s.message = "surrounded with " + string(open) + string(close)
}

func (s *State) surroundDelete(doc *widgets.TextDocument, r rune) {
	open, close, ok := surroundPair(r)
	if !ok {
		s.message = "not a surround character: " + string(r)
		return
	}
	sn := newSnapshot(doc)
	from, to := sn.selRange(s.Sel)
	fromChar, toChar := -1, -1
	if from > 0 && sn.runes[from-1] == open {
		fromChar = from - 1
	} else if from < sn.len() && sn.runes[from] == open {
		fromChar = from
		from++
	}
	if to < sn.len() && sn.runes[to] == close {
		toChar = to
	} else if to > 0 && sn.runes[to-1] == close {
		toChar = to - 1
		to--
	}
	if open == close {
		// Quotes: if the selection is between a pair, use the facing ones.
		if fromChar < 0 && to < sn.len() && sn.runes[to] == close {
			toChar = to
		}
	}
	if fromChar < 0 && toChar < 0 {
		s.message = "no surround to delete"
		return
	}
	if toChar >= 0 {
		s.replaceRange(doc, sn.pos(toChar), sn.pos(toChar+1), "")
		to--
	}
	if fromChar >= 0 {
		s.replaceRange(doc, sn.pos(fromChar), sn.pos(fromChar+1), "")
		from--
		to--
	}
	sn = newSnapshot(doc)
	s.Sel = Selection{Anchor: sn.pos(max(0, from)), Head: sn.pos(max(0, to))}
	s.message = "deleted surround " + string(open) + string(close)
}

func (s *State) surroundReplace(doc *widgets.TextDocument, fromCh, toCh rune) {
	open, close, ok := surroundPair(toCh)
	if !ok {
		s.message = "not a surround character: " + string(toCh)
		return
	}
	sn := newSnapshot(doc)
	from, to := sn.selRange(s.Sel)
	oldOpen, oldClose, ok := surroundPair(fromCh)
	if !ok {
		s.message = "not a surround character: " + string(fromCh)
		return
	}
	replaced := false
	if from > 0 && sn.runes[from-1] == oldOpen {
		s.replaceRange(doc, sn.pos(from-1), sn.pos(from), string(open))
		replaced = true
	}
	if to < sn.len() && sn.runes[to] == oldClose {
		s.replaceRange(doc, sn.pos(to), sn.pos(to+1), string(close))
		replaced = true
	}
	if !replaced {
		s.message = "no surround to replace"
		return
	}
	sn = newSnapshot(doc)
	s.Sel = Selection{Anchor: sn.pos(max(0, from)), Head: sn.pos(min(sn.len(), to))}
	s.message = "replaced surround"
}

func (s *State) selectTextObject(doc *widgets.TextDocument, r rune, around bool) {
	sn := newSnapshot(doc)
	cursor := sn.cursorFlat(s.Sel)
	from, to := sn.selRange(s.Sel)
	if from == to {
		from, to = cursor, cursor
	}
	var a, b int
	found := false
	switch r {
	case 'w':
		a, b, found = wordObject(sn, cursor, false, around)
	case 'W':
		a, b, found = wordObject(sn, cursor, true, around)
	case 'p':
		a, b, found = paragraphObject(sn, cursor, around)
	case 'b', '(', ')':
		a, b, found = bracketObject(sn, from, to, '(', ')', around)
	case 'B', '{', '}':
		a, b, found = bracketObject(sn, from, to, '{', '}', around)
	case '[', ']':
		a, b, found = bracketObject(sn, from, to, '[', ']', around)
	case '<', '>':
		a, b, found = bracketObject(sn, from, to, '<', '>', around)
	case '\'', '"', '`':
		a, b, found = quoteObject(sn, cursor, r, around)
	default:
		s.message = "text object is not supported: " + string(r)
		return
	}
	if !found {
		s.message = "no text object here"
		return
	}
	s.Sel = Selection{Anchor: sn.pos(a), Head: sn.pos(b)}
}

func wordObject(sn *snapshot, pos int, big, around bool) (int, int, bool) {
	if pos >= sn.len() {
		pos = sn.len() - 1
	}
	if pos < 0 || spaceAt(sn.runes, pos) {
		return 0, 0, false
	}
	class := classAt(sn.runes, pos, big)
	a, b := pos, pos+1
	for a > 0 && !spaceAt(sn.runes, a-1) && classAt(sn.runes, a-1, big) == class {
		a--
	}
	for b < sn.len() && !spaceAt(sn.runes, b) && classAt(sn.runes, b, big) == class {
		b++
	}
	if around {
		for b < sn.len() && spaceAt(sn.runes, b) && sn.runes[b] != '\n' {
			b++
		}
		if b == pos+1 {
			for a > 0 && spaceAt(sn.runes, a-1) && sn.runes[a-1] != '\n' {
				a--
			}
		}
	}
	return a, b, true
}

func paragraphObject(sn *snapshot, pos int, around bool) (int, int, bool) {
	line := sn.lineOf(pos)
	if strings.TrimSpace(sn.lines[line]) == "" {
		return 0, 0, false
	}
	first, last := line, line
	for first > 0 && strings.TrimSpace(sn.lines[first-1]) != "" {
		first--
	}
	for last+1 < sn.lineCount() && strings.TrimSpace(sn.lines[last+1]) != "" {
		last++
	}
	a := sn.lineStartFlat(first)
	b := sn.lineEndFlat(last)
	if around {
		b = sn.lineEndInclusive(last)
	}
	return a, b, true
}

func bracketObject(sn *snapshot, from, to int, open, close rune, around bool) (int, int, bool) {
	// The selection may already be the bracket pair or start on its opener.
	if from < sn.len() && sn.runes[from] == open {
		depth := 0
		for j := from; j < sn.len(); j++ {
			switch sn.runes[j] {
			case open:
				depth++
			case close:
				depth--
				if depth == 0 {
					if around {
						return from, j + 1, true
					}
					return from + 1, j, true
				}
			}
		}
	}
	depth := 0
	for i := from - 1; i >= 0; i-- {
		switch sn.runes[i] {
		case close:
			depth++
		case open:
			if depth == 0 {
				for j := to; j < sn.len(); j++ {
					if sn.runes[j] == close {
						if around {
							return i, j + 1, true
						}
						return i + 1, j, true
					}
				}
				return 0, 0, false
			}
			depth--
		}
	}
	return 0, 0, false
}

func quoteObject(sn *snapshot, pos int, quote rune, around bool) (int, int, bool) {
	// Count quotes before the cursor to know whether we are inside a pair.
	before := -1
	for i := pos - 1; i >= 0; i-- {
		if sn.runes[i] == quote && (i == 0 || sn.runes[i-1] != '\\') {
			before = i
			break
		}
	}
	if before < 0 {
		return 0, 0, false
	}
	after := -1
	for i := pos; i < sn.len(); i++ {
		if sn.runes[i] == quote && (i == 0 || sn.runes[i-1] != '\\') {
			after = i
			break
		}
	}
	if after < 0 {
		return 0, 0, false
	}
	if around {
		return before, after + 1, true
	}
	return before + 1, after, true
}

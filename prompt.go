package shelix

import (
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	. "go.hasen.dev/shirei"
	"go.hasen.dev/shirei/widgets"
)

func (s *State) openPrompt(kind promptKind, initial string) {
	s.prompt = prompt{kind: kind, text: []rune(initial), cursor: len([]rune(initial))}
}

func (s *State) closePrompt() {
	s.prompt = prompt{}
}

func (s *State) handlePromptInput(doc *widgets.TextDocument, input *FrameInputData, mods Modifiers) {
	stroke, ok := strokeFor(input, mods)
	text := input.Text
	input.Key = 0
	input.Text = ""
	p := &s.prompt
	if ok {
		switch stroke {
		case "esc", "C-c":
			s.closePrompt()
			return
		case "enter":
			s.submitPrompt(doc)
			return
		case "backspace":
			if p.cursor > 0 {
				p.text = append(p.text[:p.cursor-1], p.text[p.cursor:]...)
				p.cursor--
			}
			return
		case "delete":
			if p.cursor < len(p.text) {
				p.text = append(p.text[:p.cursor], p.text[p.cursor+1:]...)
			}
			return
		case "left", "C-b":
			if p.cursor > 0 {
				p.cursor--
			}
			return
		case "right", "C-f":
			if p.cursor < len(p.text) {
				p.cursor++
			}
			return
		case "home", "C-a":
			p.cursor = 0
			return
		case "end", "C-e":
			p.cursor = len(p.text)
			return
		case "C-u":
			p.text = p.text[p.cursor:]
			p.cursor = 0
			return
		case "C-k":
			p.text = p.text[:p.cursor]
			return
		case "C-w", "A-backspace":
			for p.cursor > 0 && unicode.IsSpace(p.text[p.cursor-1]) {
				p.text = append(p.text[:p.cursor-1], p.text[p.cursor:]...)
				p.cursor--
			}
			for p.cursor > 0 && !unicode.IsSpace(p.text[p.cursor-1]) {
				p.text = append(p.text[:p.cursor-1], p.text[p.cursor:]...)
				p.cursor--
			}
			return
		}
	}
	if text != "" {
		// Committed IME text arrives as Text even when it is not a single
		// command stroke; append it verbatim.
		for _, r := range text {
			if r == '\n' || r == '\r' {
				s.submitPrompt(doc)
				return
			}
			s.insertPromptRune(r)
		}
		return
	}
	r, ok := strokeRune(stroke)
	if !ok {
		return
	}
	s.insertPromptRune(r)
}

func (s *State) insertPromptRune(r rune) {
	p := &s.prompt
	p.text = append(p.text, 0)
	copy(p.text[p.cursor+1:], p.text[p.cursor:])
	p.text[p.cursor] = r
	p.cursor++
}

func (s *State) submitPrompt(doc *widgets.TextDocument) {
	kind := s.prompt.kind
	text := strings.TrimSpace(s.prompt.string())
	line := s.prompt.string()
	s.closePrompt()
	switch kind {
	case promptSearchForward, promptSearchBackward:
		if text == "" {
			return
		}
		s.SearchPattern = text
		s.lastSearchForward = kind == promptSearchForward
		if s.search(doc, text, s.lastSearchForward) {
			s.message = s.promptPrefixFor(kind) + text
		} else {
			s.message = "pattern not found: " + text
		}
	case promptCommand:
		s.runCommand(doc, line)
	case promptSelectRegex:
		s.selectRegexInSelection(doc, text)
	case promptKeepRegex:
		s.filterSelection(doc, text, false)
	case promptRemoveRegex:
		s.filterSelection(doc, text, true)
	case promptShellPipe:
		s.message = "shell commands need an app-provided handler"
	}
}

func (s *State) promptPrefixFor(kind promptKind) string {
	if kind == promptSearchBackward {
		return "?"
	}
	return "/"
}

func (s *State) runCommand(doc *widgets.TextDocument, line string) {
	line = strings.TrimSpace(line)
	if line == "" {
		return
	}
	if n, err := strconv.Atoi(line); err == nil {
		if n > 0 {
			s.gotoLine(doc, n)
		}
		s.message = ""
		return
	}
	if s.cfg.Command != nil && s.cfg.Command(s, line) {
		return
	}
	fields := strings.Fields(line)
	cmd := fields[0]
	switch cmd {
	case "w", "write":
		if s.cfg.Save == nil {
			s.message = "no save handler configured"
			return
		}
		if err := s.cfg.Save(s, doc); err != nil {
			s.message = err.Error()
		} else {
			s.message = "saved"
		}
	case "q", "quit":
		if doc.Modified() && !strings.Contains(line, "!") {
			s.message = "unsaved changes; use :q! to discard"
			return
		}
		if s.cfg.Quit == nil {
			s.message = "no quit handler configured"
			return
		}
		s.cfg.Quit(s, doc)
	case "wq", "x", "exit":
		if s.cfg.Save == nil {
			s.message = "no save handler configured"
			return
		}
		if err := s.cfg.Save(s, doc); err != nil {
			s.message = err.Error()
			return
		}
		if s.cfg.Quit == nil {
			s.message = "saved (no quit handler configured)"
			return
		}
		s.cfg.Quit(s, doc)
	case "q!":
		if s.cfg.Quit != nil {
			s.cfg.Quit(s, doc)
		}
	default:
		s.message = "unknown command: " + cmd
	}
}

func (s *State) selectRegexInSelection(doc *widgets.TextDocument, pattern string) {
	if pattern == "" {
		return
	}
	re, err := regexp.Compile(pattern)
	if err != nil {
		s.message = err.Error()
		return
	}
	text := doc.Text()
	from := positionToByte(text, s.Sel.From())
	to := positionToByte(text, s.Sel.To())
	if from > to {
		from, to = to, from
	}
	loc := re.FindStringIndex(text[from:to])
	if loc == nil {
		s.message = "no match: " + pattern
		return
	}
	a := s.byteToPosition(text, from+loc[0])
	b := s.byteToPosition(text, from+loc[1])
	if a == b {
		b = nextPosition(doc, b)
	}
	s.Sel = Selection{Anchor: a, Head: b}
	s.message = "selected match (single selection)"
}

func (s *State) filterSelection(doc *widgets.TextDocument, pattern string, remove bool) {
	if pattern == "" {
		return
	}
	re, err := regexp.Compile(pattern)
	if err != nil {
		s.message = err.Error()
		return
	}
	selected := s.selectedText(doc)
	matches := re.MatchString(selected)
	if matches != remove {
		s.message = "selection kept"
		return
	}
	sn := newSnapshot(doc)
	s.Sel = sn.pointSel(sn.flat(s.Sel.From()))
	s.message = "selection removed"
}

func (s *State) searchFromSelection(doc *widgets.TextDocument, word bool) {
	text := s.selectedText(doc)
	if text == "" {
		s.message = "nothing selected"
		return
	}
	pattern := text
	if word {
		pattern = regexp.QuoteMeta(pattern)
		r := []rune(text)
		if len(r) > 0 && isWordRune(r[0]) {
			pattern = `\b` + pattern
		}
		if len(r) > 0 && isWordRune(r[len(r)-1]) {
			pattern = pattern + `\b`
		}
	}
	s.SearchPattern = pattern
	s.lastSearchForward = true
	if s.search(doc, pattern, true) {
		s.message = "/" + pattern
	} else {
		s.message = "pattern not found: " + pattern
	}
}

func (s *State) searchNext(doc *widgets.TextDocument, reverse bool) {
	if s.SearchPattern == "" {
		s.message = "no previous search"
		return
	}
	forward := s.lastSearchForward
	if reverse {
		forward = !forward
	}
	if !s.search(doc, s.SearchPattern, forward) {
		s.message = "pattern not found: " + s.SearchPattern
	}
}

// search selects the next (or previous) regex match, wrapping around.
func (s *State) search(doc *widgets.TextDocument, pattern string, forward bool) bool {
	re, err := regexp.Compile(pattern)
	if err != nil {
		s.message = err.Error()
		return false
	}
	text := doc.Text()
	matches := re.FindAllStringIndex(text, -1)
	if len(matches) == 0 {
		return false
	}
	start := positionToByte(text, s.Sel.To())
	if !forward {
		start = positionToByte(text, s.Sel.From())
	}
	pick := -1
	if forward {
		for i, loc := range matches {
			if loc[0] >= start {
				pick = i
				break
			}
		}
		if pick < 0 {
			pick = 0
		}
	} else {
		for i := len(matches) - 1; i >= 0; i-- {
			if matches[i][1] <= start {
				pick = i
				break
			}
		}
		if pick < 0 {
			pick = len(matches) - 1
		}
	}
	loc := matches[pick]
	a := s.byteToPosition(text, loc[0])
	b := s.byteToPosition(text, loc[1])
	if a == b {
		b = nextPosition(doc, b)
	}
	s.Sel = Selection{Anchor: a, Head: b}
	s.hasGoal = false
	return true
}

func (s *State) byteToPosition(text string, off int) Position {
	off = min(max(0, off), len(text))
	line := 0
	lineStart := 0
	for i := 0; i < off; i++ {
		if text[i] == '\n' {
			line++
			lineStart = i + 1
		}
	}
	return Position{Line: line, Rune: utf8.RuneCountInString(text[lineStart:off])}
}

func positionToByte(text string, p Position) int {
	line := 0
	i := 0
	for line < p.Line && i < len(text) {
		j := strings.IndexByte(text[i:], '\n')
		if j < 0 {
			i = len(text)
			break
		}
		i += j + 1
		line++
	}
	runes := []rune(text[i:])
	r := min(max(0, p.Rune), len(runes))
	return i + len(string(runes[:r]))
}

func nextPosition(doc *widgets.TextDocument, p Position) Position {
	sn := newSnapshot(doc)
	f := sn.flat(p)
	return sn.pos(min(f+1, sn.len()))
}

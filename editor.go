package shelix

import (
	"unicode/utf8"

	. "go.hasen.dev/shirei"
	"go.hasen.dev/shirei/widgets"
)

const stateHook = "shelix.state"

type editorFrameKey struct {
	doc *widgets.TextDocument
}

func widgetsState(doc *widgets.TextDocument) *State {
	return UseData[State](doc, stateHook)
}

// TextEditor renders a Helix-modal document editor. It accepts the same
// placement rules as widgets.TextEditor: put it under a parent that gives it
// a height (the window root, or a Grow(1), Expand, Clip wrapper in a panel).
func TextEditor(doc *widgets.TextDocument, opts ...Option) widgets.TextEditorState {
	cfg := defaultConfig()
	for _, opt := range opts {
		opt(&cfg)
	}
	return TextEditorExt(doc, cfg)
}

// TextEditorExt is TextEditor with an explicit Config.
func TextEditorExt(doc *widgets.TextDocument, cfg Config) (out widgets.TextEditorState) {
	if doc == nil {
		return out
	}
	st := StateOf(doc)
	st.cfg = cfg
	if cfg.ReadOnly && st.Mode == ModeInsert {
		st.leaveInsert(doc)
	}

	ContainerWithKey(editorFrameKey{doc}, Attrs(Grow(1), Expand, Clip, NoAnimate), func() {
		savedModifiers := GetInputState().Modifiers
		st.edited = false
		if st.focused {
			st.handleFrameInput(doc)
		}

		readOnly := cfg.ReadOnly || st.Mode != ModeInsert
		attrs := widgets.TextEditorAttrs{
			TextStyle:      cfg.TextStyle,
			LineNumbers:    cfg.LineNumbers,
			ReadOnly:       readOnly,
			NoAutoFocus:    cfg.NoAutoFocus,
			GutterWidth:    cfg.GutterWidth,
			GutterView:     cfg.GutterView,
			LineBackground: cfg.LineBackground,
			LineSpans:      cfg.LineSpans,
			OnPointer: func(pos widgets.LinePos) bool {
				if GetFrameInput().Mouse.Has(MouseClick) || GetFrameInput().Mouse.Has(MouseRelease) || IsActive() {
					st.mouseSelecting = true
					if st.Mode == ModeInsert {
						st.insertNavigated = true
					}
				}
				if cfg.Pointer != nil {
					return cfg.Pointer(pos)
				}
				return false
			},
		}

		if st.Mode != ModeInsert && st.Sel.IsEmpty() {
			sn := newSnapshot(doc)
			if sn.flat(st.Sel.Head) < sn.len() {
				st.Sel = sn.pointSel(sn.flat(st.Sel.Head))
			}
		}
		if st.Mode != ModeInsert {
			wantAnchor, wantHead := st.displaySelection(doc)
			a, h := doc.Selection()
			if fromLinePos(a) != wantAnchor || fromLinePos(h) != wantHead {
				doc.SetSelection(wantAnchor.lp(), wantHead.lp())
			}
		}
		if st.scrollRequest != nil {
			widgets.TextEditorScrollToLine(doc, st.scrollRequest.line, st.scrollRequest.frac)
			st.scrollRequest = nil
		}

		Container(Attrs(Grow(1), Expand), func() {
			if cfg.Styled {
				out = widgets.TextEditorStyled(doc, attrs, cfg.TextInputStyle, cfg.ScrollBarStyle)
			} else {
				out = widgets.TextEditorExt(doc, attrs)
			}
		})
		// Insert-mode chords may rewrite modifiers to reuse the stock editor's
		// grouping; restore the frame's real modifier state for other widgets.
		GetInputState().Modifiers = savedModifiers
		// Commands run before the stock editor captures its revision, so its
		// Changed flag would miss engine edits. Report them explicitly.
		if st.edited {
			out.Changed = true
			st.edited = false
		}

		if out.HasFocus && st.Mode == ModeInsert {
			a, h := doc.Selection()
			st.Sel = Selection{Anchor: fromLinePos(a), Head: fromLinePos(h)}
		}
		if st.mouseSelecting {
			a, h := doc.Selection()
			pa, ph := fromLinePos(a), fromLinePos(h)
			if pa != st.Sel.Anchor || ph != st.Sel.Head {
				st.Sel = Selection{Anchor: pa, Head: ph}
			}
			if st.Sel.IsEmpty() {
				sn := newSnapshot(doc)
				st.Sel = sn.pointSel(sn.flat(st.Sel.Head))
			}
			st.mouseSelecting = false
			st.hasGoal = false
		}

		st.focused = out.HasFocus
		st.lastView = out
		if !out.HasFocus && st.prompt.kind != promptNone {
			st.closePrompt()
		}
		if cfg.StatusLine {
			st.statusView(doc, cfg)
		}
	})
	return out
}

// handleFrameInput consumes keys according to the current mode. The stock
// editor is read-only outside insert mode, so normal-mode keys must be taken
// before it renders; insert mode forwards everything except Escape and the
// insert-specific chords shelix implements itself.
func (s *State) handleFrameInput(doc *widgets.TextDocument) {
	input := GetFrameInput()
	mods := GetInputState().Modifiers

	if s.prompt.kind != promptNone {
		s.handlePromptInput(doc, input, mods)
		return
	}

	if s.Mode == ModeInsert {
		if s.pending == pendingInsertRegister {
			stroke, ok := strokeFor(input, mods)
			if ok {
				s.consumeInsertRegister(doc, stroke)
			}
			input.Key = 0
			input.Text = ""
			return
		}
		switch input.Key {
		case KeyLeft, KeyRight, KeyUp, KeyDown, KeyHome, KeyEnd, KeyPageUp, KeyPageDown:
			s.insertNavigated = true
		}
		switch {
		case input.Key == KeyEscape:
			input.Key = 0
			input.Text = ""
			s.leaveInsert(doc)
			return
		case input.Key == KeyS && mods&ModCtrl != 0:
			input.Key = 0
			input.Text = ""
			a, h := doc.Selection()
			doc.SetSelection(a, h) // resets the typing undo group
			s.message = "undo checkpoint"
			return
		case input.Key == KeyR && mods&ModCtrl != 0:
			input.Key = 0
			input.Text = ""
			s.pending = pendingInsertRegister
			return
		}
		if s.insertEdit(doc, input, mods) {
			return
		}
		if input.Key == KeyEnter {
			s.insertPending += "\n"
		}
		if input.Key == KeyTab && mods == 0 {
			s.insertPending += "\t"
		}
		if input.Key == KeyDeleteBackward && s.insertPending != "" {
			_, size := lastRune(s.insertPending)
			s.insertPending = s.insertPending[:len(s.insertPending)-size]
		}
		if text := input.Text; text != "" {
			s.insertPending += text
		}
		return
	}

	if s.clipboardPending != clipboardNone {
		if input.Text != "" {
			s.applyClipboard(doc, input.Text)
			input.Key = 0
			input.Text = ""
			return
		}
		if input.Key != 0 {
			s.clipboardPending = clipboardNone
		}
	}

	stroke, ok := strokeFor(input, mods)
	input.Key = 0
	input.Text = ""
	if !ok {
		return
	}
	if s.Mode == ModeSpace && s.cfg.Space != nil {
		if _, bound := s.keys[ModeSpace][stroke]; !bound {
			if s.cfg.Space(s, stroke) {
				if s.Mode == ModeSpace {
					s.leaveMinor()
				}
				return
			}
		}
	}
	s.dispatch(doc, stroke)
}

func lastRune(s string) (rune, int) {
	if s == "" {
		return 0, 0
	}
	r, size := utf8.DecodeLastRuneInString(s)
	return r, size
}

func (s *State) consumeInsertRegister(doc *widgets.TextDocument, stroke string) {
	s.pending = pendingNone
	r, ok := strokeRune(stroke)
	if !ok {
		return
	}
	if text, ok := s.Registers[r]; ok && text != "" {
		doc.ReplaceSelection(text)
		s.edited = true
		s.insertPending += text
	}
}

// insertEdit implements the Helix insert-mode editing chords. Chords that
// match an action the stock editor already performs are rewritten so typing
// and deletion share the same undo grouping; the line kills are applied here.
// It reports whether the input was consumed.
func (s *State) insertEdit(doc *widgets.TextDocument, input *FrameInputData, mods Modifiers) bool {
	switch {
	case input.Key == KeyK && mods == ModCtrl:
		s.killToLineEnd(doc)
		return true
	case input.Key == KeyU && mods == ModCtrl:
		s.killToLineStart(doc)
		return true
	case input.Key == KeyX && mods == ModCtrl:
		s.message = "completion is not available"
		return true
	case (input.Key == KeyH && mods == ModCtrl) ||
		(input.Key == KeyDeleteBackward && (mods == ModShift || mods == ModCtrl)):
		input.Key = KeyDeleteBackward
		GetInputState().Modifiers = 0
	case (input.Key == KeyD && mods == ModCtrl) ||
		(input.Key == KeyDeleteForward && mods == ModCtrl):
		input.Key = KeyDeleteForward
		GetInputState().Modifiers = 0
	case (input.Key == KeyJ && mods == ModCtrl) ||
		(input.Key == KeyEnter && mods == ModCtrl):
		input.Key = KeyEnter
		GetInputState().Modifiers = 0
	case input.Key == KeyW && mods == ModCtrl:
		input.Key = KeyDeleteBackward
		GetInputState().Modifiers = ModAlt
	case input.Key == KeyD && mods == ModAlt:
		input.Key = KeyDeleteForward
		GetInputState().Modifiers = ModAlt
	}
	return false
}

func (s *State) insertCursor(doc *widgets.TextDocument) (*snapshot, int) {
	sn := newSnapshot(doc)
	_, cursor := doc.Selection()
	return sn, sn.flat(fromLinePos(cursor))
}

func (s *State) deleteFlatRange(doc *widgets.TextDocument, sn *snapshot, from, to int) {
	from = min(max(0, from), sn.len())
	to = min(max(from, to), sn.len())
	if from == to {
		return
	}
	s.edited = true
	doc.SetSelection(sn.pos(from).lp(), sn.pos(to).lp())
	doc.ReplaceSelection("")
}

// killToLineEnd deletes from the caret to the end of the line, or joins the
// next line when the caret already sits on the newline.
func (s *State) killToLineEnd(doc *widgets.TextDocument) {
	sn, cursor := s.insertCursor(doc)
	line := sn.lineOf(cursor)
	lineEnd := sn.lineEndFlat(line)
	if cursor == lineEnd {
		if line+1 < sn.lineCount() {
			s.deleteFlatRange(doc, sn, lineEnd, lineEnd+1)
		}
		return
	}
	s.deleteFlatRange(doc, sn, cursor, lineEnd)
}

// killToLineStart deletes back to the first non-whitespace character, or to
// the line start when the caret is already at or before it. At a line start it
// joins the previous line.
func (s *State) killToLineStart(doc *widgets.TextDocument) {
	sn, cursor := s.insertCursor(doc)
	line := sn.lineOf(cursor)
	lineStart := sn.lineStartFlat(line)
	if cursor == lineStart {
		if line > 0 {
			s.deleteFlatRange(doc, sn, sn.lineEndFlat(line-1), cursor)
		}
		return
	}
	firstNonWhitespace := sn.firstNonWhitespaceFlat(line)
	if firstNonWhitespace < cursor {
		s.deleteFlatRange(doc, sn, firstNonWhitespace, cursor)
		return
	}
	s.deleteFlatRange(doc, sn, lineStart, cursor)
}

func (s *State) applyClipboard(doc *widgets.TextDocument, text string) {
	action := s.clipboardPending
	s.clipboardPending = clipboardNone
	if text == "" {
		return
	}
	sn := newSnapshot(doc)
	switch action {
	case clipboardReplace:
		from := sn.flat(s.Sel.From())
		s.replaceRange(doc, s.Sel.From(), s.Sel.To(), text)
		sn = newSnapshot(doc)
		s.Sel = Selection{Anchor: sn.pos(from), Head: sn.pos(min(from+len([]rune(text)), sn.len()))}
		s.message = "replaced with clipboard"
	case clipboardBefore:
		at := sn.flat(s.Sel.From())
		s.replaceRange(doc, sn.pos(at), sn.pos(at), text)
		sn = newSnapshot(doc)
		s.Sel = Selection{Anchor: sn.pos(at), Head: sn.pos(min(at+len([]rune(text)), sn.len()))}
		s.message = "pasted clipboard before selection"
	case clipboardAfter:
		at := sn.flat(s.Sel.To())
		s.replaceRange(doc, sn.pos(at), sn.pos(at), text)
		sn = newSnapshot(doc)
		s.Sel = Selection{Anchor: sn.pos(at), Head: sn.pos(min(at+len([]rune(text)), sn.len()))}
		s.message = "pasted clipboard after selection"
	}
}

package shelix

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"unicode"

	"go.hasen.dev/shirei"
	"go.hasen.dev/shirei/widgets"
)

// dispatch turns one canonical stroke into a command, applying pending
// arguments and numeric counts.
func (s *State) dispatch(doc *widgets.TextDocument, stroke string) {
	if s.Mode == ModeInsert {
		if stroke == "esc" {
			s.leaveInsert(doc)
		}
		return
	}
	if s.pending != pendingNone {
		s.consumePending(doc, stroke)
		return
	}
	if len(stroke) == 1 {
		r := rune(stroke[0])
		if r >= '1' && r <= '9' {
			s.count = s.count*10 + int(r-'0')
			return
		}
		if r == '0' && s.count > 0 {
			s.count *= 10
			return
		}
	}
	table := s.keys[s.Mode]
	cmd, ok := table[stroke]
	if !ok {
		s.count = 0
		if s.Mode != ModeNormal && s.Mode != ModeSelect && s.Mode != ModeStickyView {
			s.leaveMinor()
		}
		return
	}
	count := s.count
	s.countGiven = count > 0
	if count == 0 {
		count = 1
	}
	s.count = 0
	s.execute(doc, cmd, count)
	s.countGiven = false
}

func (s *State) consumePending(doc *widgets.TextDocument, stroke string) {
	kind := s.pending
	s.pending = pendingNone
	if stroke == "esc" {
		s.clearPending()
		return
	}
	r, ok := strokeRune(stroke)
	if !ok {
		// Some pending actions accept a key name (surround delete accepts a
		// bracket; text objects accept letters only).
		s.clearPending()
		return
	}
	switch kind {
	case pendingFindChar:
		s.lastFind = r
		s.findMotion(doc, s.lastFindCmd, r, s.pendCount)
	case pendingReplaceChar:
		s.replaceWith(doc, r)
	case pendingRegister:
		s.Register = r
	case pendingSurroundAdd:
		s.surroundAdd(doc, r)
	case pendingSurroundDelete:
		s.surroundDelete(doc, r)
	case pendingSurroundReplaceFrom:
		s.pendFrom = r
		s.pending = pendingSurroundReplaceTo
		return
	case pendingSurroundReplaceTo:
		s.surroundReplace(doc, s.pendFrom, r)
	case pendingTextObject:
		s.selectTextObject(doc, r, s.pendFrom == 'a')
	case pendingInsertRegister:
		if text, ok := s.Registers[r]; ok {
			s.insertText(doc, text)
		}
	}
	s.clearPending()
}

func strokeRune(stroke string) (rune, bool) {
	if len([]rune(stroke)) != 1 {
		return 0, false
	}
	r := []rune(stroke)[0]
	if unicode.IsControl(r) {
		return 0, false
	}
	return r, true
}

func (s *State) clearPending() {
	s.pending = pendingNone
	s.pendCount = 0
	s.pendRune = 0
	s.pendFrom = 0
}

func (s *State) leaveMinor() {
	mode := s.returnMode
	if mode == 0 {
		mode = ModeNormal
	}
	if s.Mode == ModeUnimpaired {
		s.pendRune = 0
	}
	s.Mode = mode
}

func (s *State) keepCount(count int) {
	if count > 1 {
		s.count = count
	}
}

func (s *State) enterMinor(mode Mode) {
	if s.Mode == ModeNormal || s.Mode == ModeSelect {
		s.returnMode = s.Mode
	}
	s.Mode = mode
}

func (s *State) snapshot(doc *widgets.TextDocument) *snapshot {
	return newSnapshot(doc)
}

func (s *State) execute(doc *widgets.TextDocument, cmd Command, count int) {
	before := s.Mode
	defer func() {
		if s.Mode == before && oneShotMode(before) {
			s.leaveMinor()
		}
	}()
	if s.cfg.ReadOnly && mutatingCommand(cmd) {
		s.message = "buffer is read-only"
		return
	}
	if fn, ok := s.commands[cmd]; ok {
		fn(s, doc)
		return
	}
	switch cmd {
	case CmdMoveCharLeft, CmdMoveCharRight:
		s.moveHorizontal(doc, cmd == CmdMoveCharRight, count)
	case CmdMoveDown, CmdMoveUp, CmdMoveLineDown, CmdMoveLineUp:
		s.moveVertical(doc, cmd == CmdMoveDown || cmd == CmdMoveLineDown, count)
	case CmdNextWordStart:
		s.wordMotion(doc, cmd, count)
	case CmdPrevWordStart:
		s.wordMotion(doc, cmd, count)
	case CmdNextWordEnd:
		s.wordMotion(doc, cmd, count)
	case CmdNextLongWordStart:
		s.wordMotion(doc, cmd, count)
	case CmdPrevLongWordStart:
		s.wordMotion(doc, cmd, count)
	case CmdNextLongWordEnd:
		s.wordMotion(doc, cmd, count)
	case CmdFindNextChar, CmdFindTillChar, CmdFindPrevChar, CmdFindTillPrevChar:
		s.lastFindCmd = cmd
		s.pending = pendingFindChar
		s.pendCount = count
	case CmdRepeatLastMotion:
		if s.lastFind != 0 {
			s.findMotion(doc, s.lastFindCmd, s.lastFind, count)
		}
	case CmdGotoLineStart:
		s.gotoLineEdge(doc, false, count)
	case CmdGotoLineEnd:
		s.gotoLineEdge(doc, true, count)
	case CmdGotoFirstNonWhitespace:
		sn := s.snapshot(doc)
		s.moveTo(sn, sn.firstNonWhitespaceFlat(sn.lineOf(sn.cursorFlat(s.Sel))), false)
	case CmdGotoFileStart:
		sn := s.snapshot(doc)
		s.moveTo(sn, 0, false)
	case CmdGotoLastLine:
		sn := s.snapshot(doc)
		line := sn.lineCount() - 1
		for line > 0 && strings.TrimSpace(sn.lines[line]) == "" {
			line--
		}
		s.moveTo(sn, sn.firstNonWhitespaceFlat(line), false)
	case CmdGotoLine:
		if !s.countGiven {
			s.message = "use <n>G to jump to a line"
			return
		}
		s.gotoLine(doc, count)
	case CmdGotoColumn:
		if !s.countGiven {
			s.message = "use <n>g| to jump to a column"
			return
		}
		s.gotoColumn(doc, count)
	case CmdGotoWindowTop:
		s.gotoWindow(doc, 0)
	case CmdGotoWindowCenter:
		s.gotoWindow(doc, 1)
	case CmdGotoWindowBottom:
		s.gotoWindow(doc, 2)
	case CmdPageUp, CmdPageDown, CmdHalfPageUp, CmdHalfPageDown:
		s.pageMotion(doc, cmd, count)
	case CmdScrollDown, CmdScrollUp:
		s.scrollView(doc, cmd == CmdScrollDown, count)
	case CmdAlignViewCenter:
		s.alignView(doc, .5)
	case CmdAlignViewTop:
		s.alignView(doc, 0)
	case CmdAlignViewBottom:
		s.alignView(doc, 1)
	case CmdAlignViewMiddle:
		s.message = "horizontal centering is not supported"
	case CmdMatchBrackets:
		s.matchBrackets(doc)
	case CmdInsertMode:
		s.enterInsertAt(doc, s.selFromFlat(doc), false)
		s.insertKind = CmdInsertMode
	case CmdAppendMode:
		s.enterInsertAt(doc, s.selToFlat(doc), true)
		s.insertKind = CmdAppendMode
	case CmdInsertAtLineStart:
		sn := s.snapshot(doc)
		s.enterInsertAt(doc, sn.firstNonWhitespaceFlat(sn.lineOf(sn.cursorFlat(s.Sel))), false)
		s.insertKind = CmdInsertAtLineStart
	case CmdInsertAtLineEnd:
		sn := s.snapshot(doc)
		s.enterInsertAt(doc, sn.lineEndFlat(sn.lineOf(sn.cursorFlat(s.Sel))), true)
		s.insertKind = CmdInsertAtLineEnd
	case CmdOpenBelow:
		s.openLine(doc, true)
		s.insertKind = CmdOpenBelow
	case CmdOpenAbove:
		s.openLine(doc, false)
		s.insertKind = CmdOpenAbove
	case CmdNormalMode, CmdEscape:
		if s.Mode != ModeNormal {
			if s.Mode == ModeInsert {
				s.leaveInsert(doc)
			} else {
				s.Mode = ModeNormal
			}
		}
	case CmdUndo, CmdRedo:
		changed := false
		for i := 0; i < count; i++ {
			var ok bool
			if cmd == CmdRedo {
				ok = doc.Redo()
			} else {
				ok = doc.Undo()
			}
			if !ok {
				break
			}
			changed = true
		}
		if changed {
			s.edited = true
			s.adoptDocumentSelection(doc)
			s.Mode = ModeNormal
		} else if cmd == CmdRedo {
			s.message = "already at newest change"
		} else {
			s.message = "already at oldest change"
		}
	case CmdEarlier:
		s.execute(doc, CmdUndo, count)
	case CmdLater:
		s.execute(doc, CmdRedo, count)
	case CmdYank:
		s.yankSelection(doc)
	case CmdPasteAfter:
		s.paste(doc, true, count)
	case CmdPasteBefore:
		s.paste(doc, false, count)
	case CmdSelectRegister:
		s.pending = pendingRegister
	case CmdIndent:
		s.indentSelection(doc, true)
	case CmdUnindent:
		s.indentSelection(doc, false)
	case CmdFormatSelections:
		if s.cfg.Format != nil {
			s.cfg.Format(s, doc)
		} else {
			s.message = "formatting requires an app-provided formatter"
		}
	case CmdDeleteSelection:
		s.deleteSelection(doc, true, false)
	case CmdDeleteSelectionNoYank:
		s.deleteSelection(doc, false, false)
	case CmdChangeSelection:
		s.deleteSelection(doc, true, true)
	case CmdChangeSelectionNoYank:
		s.deleteSelection(doc, false, true)
	case CmdReplace:
		s.pending = pendingReplaceChar
	case CmdReplaceWithYanked:
		s.replaceSelectionWith(doc, s.registerText())
	case CmdSwitchCase:
		s.caseSelection(doc, func(r rune) rune {
			switch {
			case unicode.IsUpper(r):
				return unicode.ToLower(r)
			case unicode.IsLower(r):
				return unicode.ToUpper(r)
			default:
				return r
			}
		})
	case CmdToLowercase:
		s.caseSelection(doc, unicode.ToLower)
	case CmdToUppercase:
		s.caseSelection(doc, unicode.ToUpper)
	case CmdIncrement:
		s.incrementNumber(doc, 1, count)
	case CmdDecrement:
		s.incrementNumber(doc, -1, count)
	case CmdRepeatLastInsert:
		if s.lastInsert == "" {
			return
		}
		s.repeatInsert(doc, strings.Repeat(s.lastInsert, count))
	case CmdSelectAll:
		sn := s.snapshot(doc)
		s.Sel = Selection{Anchor: sn.pos(0), Head: sn.pos(sn.len())}
		s.hasGoal = false
	case CmdExtendLineBelow:
		s.extendLineBelow(doc, count)
	case CmdExtendToLineBounds:
		s.extendToLineBounds(doc)
	case CmdShrinkToLineBounds:
		s.shrinkToLineBounds(doc)
	case CmdCollapseSelection:
		s.collapse(doc)
	case CmdFlipSelections:
		s.Sel = Selection{Anchor: s.Sel.Head, Head: s.Sel.Anchor}
	case CmdEnsureForward:
		s.Sel = s.Sel.Normalized()
	case CmdKeepPrimary, CmdRemovePrimary, CmdRotateBackward, CmdRotateForward,
		CmdRotateContentsBackward, CmdRotateContentsForward, CmdMergeSelections,
		CmdMergeConsecutive, CmdAlignSelections:
		// Single-selection no-ops. Keeping the only selection is already true,
		// and rotating/merging/aligning needs at least two.

	case CmdJoinSelections:
		s.joinSelection(doc, false)
	case CmdJoinSelectionsSpace:
		s.joinSelection(doc, true)
	case CmdTrimSelections:
		s.trimSelection(doc)
	case CmdSplitOnNewline:
		s.selectFirstLine(doc)
		s.message = "split on newline selected the first line (single selection)"
	case CmdSelectRegex:
		s.openPrompt(promptSelectRegex, "")
	case CmdSplitSelection:
		s.openPrompt(promptSelectRegex, "")
	case CmdKeepSelections:
		s.openPrompt(promptKeepRegex, "")
	case CmdRemoveSelections:
		s.openPrompt(promptRemoveRegex, "")
	case CmdCopyOnNextLine, CmdCopyOnPrevLine:
		s.message = "multiple cursors are not supported"
	case CmdSearch:
		s.openPrompt(promptSearchForward, "")
	case CmdRSearch:
		s.openPrompt(promptSearchBackward, "")
	case CmdSearchNext:
		for i := 0; i < count; i++ {
			s.searchNext(doc, false)
		}
	case CmdSearchPrev:
		for i := 0; i < count; i++ {
			s.searchNext(doc, true)
		}
	case CmdSearchSelectionWord:
		s.searchFromSelection(doc, true)
	case CmdSearchSelection:
		s.searchFromSelection(doc, false)
	case CmdSelectMode:
		if s.Mode == ModeSelect {
			s.Mode = ModeNormal
		} else {
			s.enterMinor(ModeSelect)
			s.Mode = ModeSelect
			s.returnMode = ModeNormal
			s.ensureSelectionWidth(doc)
		}
	case CmdEnterGoto:
		s.enterMinor(ModeGoto)
		s.keepCount(count)
	case CmdEnterMatch:
		s.enterMinor(ModeMatch)
		s.keepCount(count)
	case CmdEnterView:
		s.enterMinor(ModeView)
		s.keepCount(count)
	case CmdEnterStickyView:
		s.enterMinor(ModeStickyView)
		s.keepCount(count)
	case CmdEnterWindow:
		s.enterMinor(ModeWindow)
		s.keepCount(count)
	case CmdEnterSpace:
		s.enterMinor(ModeSpace)
		s.keepCount(count)
	case CmdEnterUnimpairedForward:
		s.pendRune = ']'
		s.enterMinor(ModeUnimpaired)
		s.keepCount(count)
	case CmdEnterUnimpairedBackward:
		s.pendRune = '['
		s.enterMinor(ModeUnimpaired)
		s.keepCount(count)
	case CmdCommandMode:
		s.openPrompt(promptCommand, "")
	case CmdToggleComments:
		if s.cfg.ToggleComments != nil {
			s.cfg.ToggleComments(s, doc)
			break
		}
		s.defaultToggleComments(doc)
	case CmdToggleBlockComments, CmdToggleLineComments:
		if s.cfg.ToggleComments != nil {
			s.cfg.ToggleComments(s, doc)
		} else {
			s.defaultToggleComments(doc)
		}
	case CmdYankToClipboard:
		text := s.selectedText(doc)
		if text != "" {
			shirei.RequestTextCopy(text)
			s.message = "copied to clipboard"
		}
	case CmdYankMainToClipboard:
		s.execute(doc, CmdYankToClipboard, 1)
	case CmdPasteClipboardAfter:
		shirei.RequestPaste()
		s.clipboardPending = clipboardAfter
	case CmdPasteClipboardBefore:
		shirei.RequestPaste()
		s.clipboardPending = clipboardBefore
	case CmdReplaceClipboard:
		shirei.RequestPaste()
		s.clipboardPending = clipboardReplace
	case CmdSurroundAdd:
		s.pending = pendingSurroundAdd
	case CmdSurroundDelete:
		s.pending = pendingSurroundDelete
	case CmdSurroundReplace:
		s.pending = pendingSurroundReplaceFrom
	case CmdTextObjectAround:
		s.pending = pendingTextObject
		s.pendFrom = 'a'
	case CmdTextObjectInner:
		s.pending = pendingTextObject
		s.pendFrom = 'i'
	case CmdGotoNextParagraph, CmdGotoPrevParagraph:
		sn := s.snapshot(doc)
		prev := cmd == CmdGotoPrevParagraph || s.pendRune == '['
		if prev {
			s.moveTo(sn, sn.prevParagraphFlat(sn.cursorFlat(s.Sel)), false)
		} else {
			s.moveTo(sn, sn.nextParagraphFlat(sn.cursorFlat(s.Sel)), false)
		}
	case CmdAddNewlineBelow, CmdAddNewlineAbove:
		below := cmd == CmdAddNewlineBelow
		if s.pendRune == '[' {
			below = !below
		}
		s.addNewline(doc, below)
	case CmdRotateView:
		s.message = "only one pane is supported"
	case CmdWindowClose:
		if s.cfg.Quit != nil {
			s.cfg.Quit(s, doc)
		} else {
			s.message = "window commands need an app-provided handler"
		}
	case CmdWindowOnly:
		s.message = "only one pane is supported"
	case CmdUnsupported:
		s.message = "command is not available in this editor"
	default:
		if strings.HasPrefix(string(cmd), "custom.") {
			return
		}
		s.message = fmt.Sprintf("%s is not implemented", cmd)
	}
}

func oneShotMode(m Mode) bool {
	switch m {
	case ModeGoto, ModeMatch, ModeView, ModeWindow, ModeSpace, ModeUnimpaired:
		return true
	}
	return false
}

func mutatingCommand(cmd Command) bool {
	switch cmd {
	case CmdInsertMode, CmdAppendMode, CmdInsertAtLineStart, CmdInsertAtLineEnd,
		CmdOpenBelow, CmdOpenAbove, CmdUndo, CmdRedo, CmdEarlier, CmdLater,
		CmdPasteAfter, CmdPasteBefore, CmdIndent, CmdUnindent, CmdFormatSelections,
		CmdDeleteSelection, CmdDeleteSelectionNoYank, CmdChangeSelection,
		CmdChangeSelectionNoYank, CmdReplace, CmdReplaceWithYanked, CmdSwitchCase,
		CmdToLowercase, CmdToUppercase, CmdIncrement, CmdDecrement,
		CmdRepeatLastInsert, CmdJoinSelections, CmdJoinSelectionsSpace,
		CmdTrimSelections, CmdSurroundAdd, CmdSurroundReplace, CmdSurroundDelete,
		CmdToggleComments, CmdToggleBlockComments, CmdToggleLineComments,
		CmdAddNewlineBelow, CmdAddNewlineAbove,
		CmdPasteClipboardAfter, CmdPasteClipboardBefore, CmdReplaceClipboard:
		return true
	}
	return false
}

func (s *State) extending() bool {
	if s.Mode == ModeSelect {
		return true
	}
	return oneShotMode(s.Mode) && s.returnMode == ModeSelect
}

func (s *State) moveTo(sn *snapshot, target int, extend bool) {
	if extend || s.extending() {
		s.Sel = sn.extendSel(s.Sel, target)
	} else {
		s.Sel = sn.pointSel(target)
	}
	s.hasGoal = false
}

func (s *State) moveHorizontal(doc *widgets.TextDocument, right bool, count int) {
	sn := s.snapshot(doc)
	cursor := sn.cursorFlat(s.Sel)
	target := cursor - count
	if right {
		target = cursor + count
	}
	s.moveTo(sn, target, false)
}

func (s *State) moveVertical(doc *widgets.TextDocument, down bool, count int) {
	sn := s.snapshot(doc)
	cursor := sn.cursorFlat(s.Sel)
	line := sn.lineOf(cursor)
	if !s.hasGoal {
		s.goalCol = cursor - sn.lineStartFlat(line)
		s.hasGoal = true
	}
	targetLine := line - count
	if down {
		targetLine = line + count
	}
	targetLine = min(max(0, targetLine), sn.lineCount()-1)
	if s.extending() && sn.lineLen(targetLine) == 0 {
		return
	}
	target := sn.lineStartFlat(targetLine) + min(s.goalCol, sn.lineLen(targetLine))
	if s.extending() {
		s.Sel = sn.extendSel(s.Sel, target)
	} else {
		s.Sel = sn.pointSel(target)
	}
}

func (s *State) wordMotion(doc *widgets.TextDocument, cmd Command, count int) {
	sn := s.snapshot(doc)
	backward := cmd == CmdPrevWordStart || cmd == CmdPrevLongWordStart
	big := cmd == CmdNextLongWordStart || cmd == CmdPrevLongWordStart || cmd == CmdNextLongWordEnd
	startFlat := s.wordStart(sn, backward)
	target := startFlat
	for i := 0; i < count; i++ {
		var next int
		switch cmd {
		case CmdNextWordStart, CmdNextLongWordStart:
			next = sn.nextWordStart(target, big)
		case CmdPrevWordStart, CmdPrevLongWordStart:
			next = sn.prevWordStart(target, big)
		case CmdNextWordEnd, CmdNextLongWordEnd:
			next = sn.nextWordEnd(target, big)
		}
		if next == target {
			break
		}
		target = next
	}
	inclusive := cmd == CmdNextWordEnd || cmd == CmdNextLongWordEnd
	if s.extending() {
		switch {
		case backward:
			s.Sel = sn.extendSel(s.Sel, target)
		case inclusive:
			s.Sel = sn.extendSel(s.Sel, target)
		default:
			if target > 0 {
				s.Sel = sn.extendSel(s.Sel, target-1)
			}
		}
	} else if backward {
		s.Sel = sn.backwardSel(startFlat, target)
	} else {
		end := target
		if inclusive {
			end++
		}
		s.Sel = sn.forwardSel(startFlat, end)
	}
	s.hasGoal = false
}

// wordStart picks the gap a word motion travels from. Helix anchors the
// motion at the block cursor, except when the cursor sits on whitespace just
// before a word, where the motion starts at the word itself.
func (s *State) wordStart(sn *snapshot, backward bool) int {
	head := sn.flat(s.Sel.Head)
	from, to := sn.selRange(s.Sel)
	width := to - from
	if head <= 0 {
		return 0
	}
	if width <= 1 {
		return head - 1
	}
	if !backward && head > 0 && head < sn.len() && spaceAt(sn.runes, head-1) && !spaceAt(sn.runes, head) {
		return head
	}
	if backward {
		return head
	}
	return head - 1
}

func (s *State) findMotion(doc *widgets.TextDocument, cmd Command, r rune, count int) {
	sn := s.snapshot(doc)
	cursor := sn.cursorFlat(s.Sel)
	forward := cmd == CmdFindNextChar || cmd == CmdFindTillChar
	inclusive := cmd == CmdFindNextChar || cmd == CmdFindPrevChar
	target := cursor
	for i := 0; i < count; i++ {
		found := -1
		if forward {
			for j := target + 1; j < sn.len(); j++ {
				if sn.runes[j] == r {
					found = j
					break
				}
			}
		} else {
			for j := target - 1; j >= 0; j-- {
				if sn.runes[j] == r {
					found = j
					break
				}
			}
		}
		if found < 0 {
			break
		}
		target = found
	}
	if target == cursor {
		return
	}
	var sel Selection
	if forward {
		end := target
		if inclusive {
			end++
		}
		sel = sn.forwardSel(cursor, end)
	} else {
		start := target
		if !inclusive {
			start++
		}
		sel = sn.backwardSel(cursor+1, start)
	}
	if s.extending() {
		switch {
		case forward && inclusive:
			s.Sel = sn.extendSel(s.Sel, target)
		case forward:
			if target > 0 {
				s.Sel = sn.extendSel(s.Sel, target-1)
			}
		case inclusive:
			s.Sel = sn.extendSel(s.Sel, target)
		default:
			s.Sel = sn.extendSel(s.Sel, target+1)
		}
	} else {
		s.Sel = sel
	}
	s.hasGoal = false
}

func (s *State) gotoLineEdge(doc *widgets.TextDocument, end bool, count int) {
	sn := s.snapshot(doc)
	line := sn.lineOf(sn.cursorFlat(s.Sel)) + count - 1
	line = min(max(0, line), sn.lineCount()-1)
	target := sn.lineStartFlat(line)
	if end {
		target = sn.lineEndFlat(line)
		if target > sn.lineStartFlat(line) {
			target--
		}
	}
	s.moveTo(sn, target, false)
}

func (s *State) gotoLine(doc *widgets.TextDocument, count int) {
	sn := s.snapshot(doc)
	line := min(max(0, count-1), sn.lineCount()-1)
	if line == sn.lineCount()-1 && strings.TrimSpace(sn.lines[line]) == "" && line > 0 {
		line--
	}
	s.moveTo(sn, sn.lineStartFlat(line), false)
}

func (s *State) gotoColumn(doc *widgets.TextDocument, count int) {
	sn := s.snapshot(doc)
	cursor := sn.cursorFlat(s.Sel)
	line := sn.lineOf(cursor)
	target := sn.lineStartFlat(line) + max(0, count-1)
	s.moveTo(sn, min(target, sn.lineEndFlat(line)), false)
}

func (s *State) pageMotion(doc *widgets.TextDocument, cmd Command, count int) {
	lines := s.lastView.LastVisible - s.lastView.FirstVisible + 1
	if lines < 2 {
		lines = 10
	}
	switch cmd {
	case CmdHalfPageUp, CmdHalfPageDown:
		lines = max(1, lines/2)
	}
	down := cmd == CmdPageDown || cmd == CmdHalfPageDown
	s.moveVertical(doc, down, lines*count)
}

func (s *State) scrollView(doc *widgets.TextDocument, down bool, count int) {
	sn := s.snapshot(doc)
	line := s.lastView.FirstVisible
	if down {
		line += count
	} else {
		line -= count
	}
	line = min(max(0, line), sn.lineCount()-1)
	s.scrollRequest = &scrollRequest{line: line, frac: 0}
}

func (s *State) gotoWindow(doc *widgets.TextDocument, pos int) {
	sn := s.snapshot(doc)
	first, last := s.lastView.FirstVisible, s.lastView.LastVisible
	if last < first {
		last = first
	}
	line := first
	switch pos {
	case 1:
		line = (first + last) / 2
	case 2:
		line = last
	}
	line = min(max(0, line), sn.lineCount()-1)
	s.moveTo(sn, sn.lineStartFlat(line), false)
}

func (s *State) alignView(doc *widgets.TextDocument, frac float32) {
	sn := s.snapshot(doc)
	line := sn.lineOf(sn.cursorFlat(s.Sel))
	s.scrollRequest = &scrollRequest{line: line, frac: frac}
}

func (s *State) selFromFlat(doc *widgets.TextDocument) int {
	return s.snapshot(doc).flat(s.Sel.From())
}

func (s *State) selToFlat(doc *widgets.TextDocument) int {
	return s.snapshot(doc).flat(s.Sel.To())
}

func (s *State) selectedText(doc *widgets.TextDocument) string {
	if doc == nil {
		return ""
	}
	doc.SetSelection(s.Sel.Anchor.lp(), s.Sel.Head.lp())
	return doc.SelectedText()
}

func (s *State) activeRegister() rune {
	if s.Register != 0 {
		return s.Register
	}
	return 0
}

func (s *State) registerText() string { return s.Registers[s.activeRegister()] }

func (s *State) storeRegister(text string, linewise bool) {
	if s.Registers == nil {
		s.Registers = make(map[rune]string)
	}
	if s.linewiseRegisters == nil {
		s.linewiseRegisters = make(map[rune]bool)
	}
	s.Registers[s.Register] = text
	s.Registers[0] = text
	s.linewiseRegisters[s.Register] = linewise
	s.linewiseRegisters[0] = linewise
}

// selectionLinewise reports whether the selection covers whole lines,
// including the final line terminator.
func (s *State) selectionLinewise(doc *widgets.TextDocument) bool {
	sn := newSnapshot(doc)
	from, to := sn.selRange(s.Sel)
	if from == to {
		return false
	}
	first := sn.lineOf(from)
	last := sn.lineOf(max(from, to-1))
	return from == sn.lineStartFlat(first) && to >= sn.lineEndInclusive(last)
}

func (s *State) replaceRange(doc *widgets.TextDocument, from, to Position, text string) {
	if from == to && text == "" {
		return
	}
	s.edited = true
	doc.SetSelection(from.lp(), to.lp())
	doc.ReplaceSelection(text)
}

func (s *State) yankSelection(doc *widgets.TextDocument) {
	linewise := s.selectionLinewise(doc)
	text := s.selectedText(doc)
	if text == "" {
		s.message = "nothing to yank"
		return
	}
	s.storeRegister(text, linewise)
	s.message = fmt.Sprintf("yanked %d bytes", len(text))
}

func (s *State) deleteSelection(doc *widgets.TextDocument, yank, change bool) {
	sn := s.snapshot(doc)
	from, to := sn.selRange(s.Sel)
	linewise := s.selectionLinewise(doc)
	text := s.selectedText(doc)
	if text != "" && yank {
		s.storeRegister(text, linewise)
	}
	s.replaceRange(doc, sn.pos(from), sn.pos(to), "")
	if change {
		s.enterInsertAt(doc, from, false)
		return
	}
	sn = newSnapshot(doc)
	s.Sel = sn.pointSel(min(from, sn.len()))
	s.Mode = ModeNormal
}

func (s *State) paste(doc *widgets.TextDocument, after bool, count int) {
	text := s.registerText()
	if text == "" {
		s.message = "register is empty"
		return
	}
	if s.linewiseRegisters[s.activeRegister()] {
		base := strings.TrimSuffix(text, "\n")
		text = strings.Repeat(base+"\n", count)
		s.pasteLinewise(doc, text, after)
		return
	}
	if count > 1 {
		text = strings.Repeat(text, count)
	}
	sn := s.snapshot(doc)
	at := sn.flat(s.Sel.From())
	if after {
		at = sn.flat(s.Sel.To())
	}
	s.replaceRange(doc, sn.pos(at), sn.pos(at), text)
	sn = s.snapshot(doc)
	added := len([]rune(text))
	s.Sel = Selection{Anchor: sn.pos(at), Head: sn.pos(min(at+added, sn.len()))}
	if s.Mode != ModeSelect {
		s.Mode = ModeNormal
	}
	s.message = fmt.Sprintf("pasted %d bytes", len(text))
}

func (s *State) pasteLinewise(doc *widgets.TextDocument, text string, after bool) {
	text = strings.TrimSuffix(text, "\n") + "\n"
	sn := s.snapshot(doc)
	from, to := sn.selRange(s.Sel)
	var at int
	if after {
		line := sn.lineOf(max(from, to-1))
		at = sn.lineEndInclusive(line)
		if at == sn.len() && at > 0 && sn.runes[at-1] != '\n' {
			text = "\n" + text
		}
	} else {
		line := sn.lineOf(from)
		at = sn.lineStartFlat(line)
	}
	prefix := len([]rune(text))
	s.replaceRange(doc, sn.pos(at), sn.pos(at), text)
	sn = newSnapshot(doc)
	if strings.HasPrefix(text, "\n") {
		at++
		prefix--
	}
	s.Sel = Selection{Anchor: sn.pos(at), Head: sn.pos(min(at+prefix, sn.len()))}
	s.Mode = ModeNormal
	s.message = "pasted line"
}

func (s *State) insertAtCursor(doc *widgets.TextDocument, text string) {
	sn := s.snapshot(doc)
	at := sn.flat(s.Sel.To())
	s.replaceRange(doc, sn.pos(at), sn.pos(at), text)
	sn = newSnapshot(doc)
	added := len([]rune(text))
	s.Sel = Selection{Anchor: sn.pos(at), Head: sn.pos(min(at+added, sn.len()))}
}

func (s *State) insertText(doc *widgets.TextDocument, text string) {
	s.insertAtCursor(doc, text)
}

func (s *State) replaceWith(doc *widgets.TextDocument, r rune) {
	sn := s.snapshot(doc)
	from, to := sn.selRange(s.Sel)
	text := strings.Map(func(c rune) rune {
		if c == '\n' || c == '\r' {
			return c
		}
		return r
	}, sn.textFlat(from, to))
	s.replaceRange(doc, s.Sel.From(), s.Sel.To(), text)
	s.Sel = Selection{Anchor: sn.pos(from), Head: sn.pos(to)}
	s.Mode = ModeNormal
}

func (s *State) replaceSelectionWith(doc *widgets.TextDocument, text string) {
	if text == "" {
		return
	}
	sn := s.snapshot(doc)
	from := sn.flat(s.Sel.From())
	s.replaceRange(doc, s.Sel.From(), s.Sel.To(), text)
	sn = newSnapshot(doc)
	s.Sel = Selection{Anchor: sn.pos(from), Head: sn.pos(min(from+len([]rune(text)), sn.len()))}
}

func (s *State) caseSelection(doc *widgets.TextDocument, fn func(rune) rune) {
	sn := s.snapshot(doc)
	from, to := sn.selRange(s.Sel)
	text := strings.Map(fn, sn.textFlat(from, to))
	s.replaceRange(doc, sn.pos(from), sn.pos(to), text)
	sn = newSnapshot(doc)
	s.Sel = Selection{Anchor: sn.pos(from), Head: sn.pos(min(from+len([]rune(text)), sn.len()))}
}

func (s *State) enterInsertAt(doc *widgets.TextDocument, at int, appendMode bool) {
	if s.cfg.ReadOnly {
		s.message = "buffer is read-only"
		return
	}
	sn := s.snapshot(doc)
	at = min(max(0, at), sn.len())
	p := sn.pos(at)
	s.insertFrom = s.Sel.From()
	s.insertAppend = appendMode
	s.insertPending = ""
	s.insertLinewise = false
	s.insertNavigated = false
	s.Sel = Selection{Anchor: p, Head: p}
	doc.SetSelection(p.lp(), p.lp())
	s.Mode = ModeInsert
	s.count = 0
	s.hasGoal = false
}

// leaveInsert returns to normal mode at the current caret. Append mode keeps
// the original selection plus the typed text selected, like Helix, unless the
// caret was moved first.
func (s *State) leaveInsert(doc *widgets.TextDocument) {
	sn := s.snapshot(doc)
	_, cursor := doc.Selection()
	at := sn.flat(fromLinePos(cursor))
	target := at
	keepAppendRange := false
	switch {
	case s.insertNavigated:
		// Arrows, Home/End, paging or the mouse moved the insertion point;
		// exit on the character at the current caret.
	case s.insertLinewise:
		target = sn.lineEndFlat(sn.lineOf(at))
	case s.insertAppend:
		// Appending keeps the original selection and the newly typed text
		// selected, exactly like Helix's append mode.
		keepAppendRange = true
	}
	if s.insertPending != "" {
		s.lastInsert = s.insertPending
		s.lastInsertKind = s.insertKind
	}
	s.insertPending = ""
	s.insertNavigated = false
	s.Mode = ModeNormal
	if keepAppendRange {
		head := sn.pos(min(max(0, at), sn.len()))
		if head.Before(s.insertFrom) {
			s.Sel = sn.pointSel(min(max(0, target), sn.len()))
		} else {
			s.Sel = Selection{Anchor: s.insertFrom, Head: head}
		}
	} else {
		s.Sel = sn.pointSel(min(max(0, target), sn.len()))
	}
	doc.SetSelection(s.Sel.Anchor.lp(), s.Sel.Head.lp())
}

func (s *State) repeatInsert(doc *widgets.TextDocument, text string) {
	sn := s.snapshot(doc)
	line := sn.lineOf(sn.cursorFlat(s.Sel))
	added := len([]rune(text))
	var at int
	switch s.lastInsertKind {
	case CmdOpenBelow:
		at = sn.lineEndFlat(line)
		s.replaceRange(doc, sn.pos(at), sn.pos(at), "\n"+text)
		at++
	case CmdOpenAbove:
		at = sn.lineStartFlat(line)
		s.replaceRange(doc, sn.pos(at), sn.pos(at), text+"\n")
	case CmdInsertAtLineStart:
		at = sn.firstNonWhitespaceFlat(line)
		s.replaceRange(doc, sn.pos(at), sn.pos(at), text)
	case CmdInsertAtLineEnd:
		at = sn.lineEndFlat(line)
		s.replaceRange(doc, sn.pos(at), sn.pos(at), text)
	case CmdInsertMode:
		at = sn.flat(s.Sel.From())
		s.replaceRange(doc, sn.pos(at), sn.pos(at), text)
	default:
		at = sn.flat(s.Sel.To())
		s.replaceRange(doc, sn.pos(at), sn.pos(at), text)
	}
	sn = newSnapshot(doc)
	s.Sel = Selection{Anchor: sn.pos(at), Head: sn.pos(min(at+added, sn.len()))}
}

func (s *State) openLine(doc *widgets.TextDocument, below bool) {
	sn := s.snapshot(doc)
	cursor := sn.cursorFlat(s.Sel)
	line := sn.lineOf(cursor)
	var at int
	if below {
		at = sn.lineEndFlat(line) + 1
		s.replaceRange(doc, sn.pos(sn.lineEndFlat(line)), sn.pos(sn.lineEndFlat(line)), "\n")
	} else {
		at = sn.lineStartFlat(line)
		s.replaceRange(doc, sn.pos(at), sn.pos(at), "\n")
	}
	s.enterInsertAt(doc, at, true)
	s.insertLinewise = true
}

func (s *State) indentSelection(doc *widgets.TextDocument, indent bool) {
	sn := s.snapshot(doc)
	from, to := sn.selRange(s.Sel)
	firstLine := sn.lineOf(from)
	lastLine := sn.lineOf(max(from, to-1))
	unit := s.cfg.indentUnit()
	for line := firstLine; line <= lastLine; line++ {
		start := sn.lineStartFlat(line)
		if indent {
			s.replaceRange(doc, sn.pos(start), sn.pos(start), unit)
			continue
		}
		lineText := sn.lines[line]
		remove := 0
		if strings.HasPrefix(lineText, "\t") {
			remove = 1
		} else {
			limit := len(unit)
			if unit == "\t" {
				limit = max(1, s.cfg.TabWidth)
			}
			for remove < len(lineText) && remove < limit && lineText[remove] == ' ' {
				remove++
			}
		}
		if remove > 0 {
			s.replaceRange(doc, sn.pos(start), sn.pos(start+remove), "")
		}
	}
	sn = s.snapshot(doc)
	s.Sel = Selection{Anchor: sn.pos(sn.lineStartFlat(firstLine)), Head: sn.pos(sn.lineEndInclusive(lastLine))}
}

func (s *State) joinSelection(doc *widgets.TextDocument, keepSpace bool) {
	sn := s.snapshot(doc)
	from, to := sn.selRange(s.Sel)
	firstLine := sn.lineOf(from)
	lastLine := sn.lineOf(max(from, to-1))
	if firstLine == lastLine && firstLine+1 < sn.lineCount() {
		lastLine++
	}
	from = sn.lineStartFlat(firstLine)
	to = sn.lineEndFlat(lastLine)
	text := sn.textFlat(from, to)
	if !strings.Contains(text, "\n") {
		return
	}
	lines := strings.Split(text, "\n")
	firstLen := len([]rune(lines[0]))
	for i := 1; i < len(lines); i++ {
		lines[i] = strings.TrimLeft(lines[i], " \t")
	}
	joined := strings.Join(lines, " ")
	s.replaceRange(doc, sn.pos(from), sn.pos(to), joined)
	sn = newSnapshot(doc)
	end := from + len([]rune(joined))
	if keepSpace {
		at := from + firstLen
		s.Sel = Selection{Anchor: sn.pos(at), Head: sn.pos(min(at+1, sn.len()))}
		return
	}
	s.Sel = Selection{Anchor: sn.pos(from), Head: sn.pos(min(end, sn.len()))}
}

func (s *State) trimSelection(doc *widgets.TextDocument) {
	sn := s.snapshot(doc)
	from, to := sn.selRange(s.Sel)
	text := sn.textFlat(from, to)
	trimmed := strings.TrimSpace(text)
	lead := len([]rune(text)) - len([]rune(strings.TrimLeftFunc(text, unicode.IsSpace)))
	s.replaceRange(doc, sn.pos(from), sn.pos(to), trimmed)
	sn = s.snapshot(doc)
	n := len([]rune(trimmed))
	s.Sel = Selection{Anchor: sn.pos(from + lead), Head: sn.pos(from + lead + n)}
}

func (s *State) selectFirstLine(doc *widgets.TextDocument) {
	sn := s.snapshot(doc)
	from, _ := sn.selRange(s.Sel)
	line := sn.lineOf(from)
	s.Sel = Selection{Anchor: sn.pos(sn.lineStartFlat(line)), Head: sn.pos(sn.lineEndInclusive(line))}
}

func (s *State) extendLineBelow(doc *widgets.TextDocument, count int) {
	sn := s.snapshot(doc)
	from, to := sn.selRange(s.Sel)
	fromLine := sn.lineOf(from)
	toLine := sn.lineOf(max(from, to-1))
	fromStart := sn.lineStartFlat(fromLine)
	toEnd := sn.lineEndInclusive(toLine)
	already := from == fromStart && to == toEnd
	if !already {
		count--
	}
	if count > 0 {
		toLine = min(toLine+count, sn.lineCount()-1)
		toEnd = sn.lineEndInclusive(toLine)
	}
	s.Sel = Selection{Anchor: sn.pos(fromStart), Head: sn.pos(toEnd)}
}

func (s *State) extendToLineBounds(doc *widgets.TextDocument) {
	sn := s.snapshot(doc)
	from, to := sn.selRange(s.Sel)
	fromLine := sn.lineOf(from)
	toLine := sn.lineOf(max(from, to-1))
	s.Sel = Selection{Anchor: sn.pos(sn.lineStartFlat(fromLine)), Head: sn.pos(sn.lineEndInclusive(toLine))}
}

func (s *State) shrinkToLineBounds(doc *widgets.TextDocument) {
	sn := s.snapshot(doc)
	from, to := sn.selRange(s.Sel)
	fromLine := sn.lineOf(from)
	toLine := sn.lineOf(max(from, to-1))
	fromStart := sn.lineStartFlat(fromLine)
	toEnd := sn.lineEndFlat(toLine)
	if to <= sn.lineStartFlat(toLine) && toLine > fromLine {
		toLine--
		toEnd = sn.lineEndFlat(toLine)
	}
	s.Sel = Selection{Anchor: sn.pos(fromStart), Head: sn.pos(toEnd)}
}

func (s *State) collapse(doc *widgets.TextDocument) {
	sn := s.snapshot(doc)
	cursor := sn.cursorFlat(s.Sel)
	s.Sel = sn.pointSel(cursor)
	s.Mode = ModeNormal
}

func (s *State) ensureSelectionWidth(doc *widgets.TextDocument) {
	if !s.Sel.IsEmpty() {
		return
	}
	sn := s.snapshot(doc)
	s.Sel = sn.pointSel(sn.flat(s.Sel.Head))
}

func (s *State) adoptDocumentSelection(doc *widgets.TextDocument) {
	a, h := doc.Selection()
	s.Sel = Selection{Anchor: fromLinePos(a), Head: fromLinePos(h)}
	s.hasGoal = false
}

func (s *State) incrementNumber(doc *widgets.TextDocument, delta, count int) {
	sn := s.snapshot(doc)
	from, to := sn.selRange(s.Sel)
	cursor := -1
	if to-from <= 1 {
		cursor = sn.cursorFlat(s.Sel)
		line := sn.lineOf(cursor)
		from = sn.lineStartFlat(line)
		to = sn.lineEndFlat(line)
	}
	s.incrementInRange(doc, sn, from, to, cursor, delta*count)
}

func (s *State) incrementInRange(doc *widgets.TextDocument, sn *snapshot, from, to, cursor, delta int) {
	text := sn.textFlat(from, to)
	re := regexp.MustCompile(`-?\d+`)
	locs := re.FindAllStringIndex(text, -1)
	if len(locs) == 0 {
		s.message = "no number here"
		return
	}
	loc := locs[0]
	if cursor >= 0 {
		chosen, lastBefore := -1, -1
		for i, candidate := range locs {
			start := from + len([]rune(text[:candidate[0]]))
			end := from + len([]rune(text[:candidate[1]]))
			if cursor >= start && cursor < end {
				chosen = i
				break
			}
			if start >= cursor {
				chosen = i
				break
			}
			lastBefore = i
		}
		if chosen < 0 {
			chosen = lastBefore
		}
		if chosen >= 0 {
			loc = locs[chosen]
		}
	}
	before := text[:loc[0]]
	runeStart := from + len([]rune(before))
	raw := text[loc[0]:loc[1]]
	value, err := strconv.Atoi(raw)
	if err != nil {
		s.message = "number is too large"
		return
	}
	next := value + delta
	replacement := strconv.Itoa(next)
	if len(raw) > 1 && raw[0] == '0' {
		width := len(raw)
		for len(replacement) < width {
			replacement = "0" + replacement
		}
	}
	end := runeStart + len([]rune(raw))
	s.replaceRange(doc, sn.pos(runeStart), sn.pos(end), replacement)
	sn = newSnapshot(doc)
	s.Sel = Selection{Anchor: sn.pos(runeStart), Head: sn.pos(min(runeStart+len([]rune(replacement)), sn.len()))}
}

func (s *State) matchBrackets(doc *widgets.TextDocument) {
	sn := s.snapshot(doc)
	cursor := sn.cursorFlat(s.Sel)
	matched, ok := matchingBracket(sn.runes, cursor)
	if !ok {
		return
	}
	if s.extending() {
		s.Sel = sn.extendSel(s.Sel, matched)
	} else {
		s.Sel = sn.pointSel(matched)
	}
	s.hasGoal = false
}

type bracketPair struct {
	open, close rune
}

var bracketPairs = []bracketPair{
	{'(', ')'}, {'{', '}'}, {'[', ']'}, {'<', '>'},
	{'‘', '’'}, {'“', '”'}, {'«', '»'}, {'「', '」'}, {'（', '）'},
}

func bracketFor(r rune) (open, close rune, ok bool) {
	for _, pair := range bracketPairs {
		if r == pair.open || r == pair.close {
			return pair.open, pair.close, true
		}
	}
	return 0, 0, false
}

// matchingBracket mirrors Helix's plaintext bracket matching: the cursor must
// be on a bracket, nested pairs are counted, and the scan is bounded.
func matchingBracket(runes []rune, start int) (int, bool) {
	if start < 0 || start >= len(runes) {
		return 0, false
	}
	open, close, ok := bracketFor(runes[start])
	if !ok {
		return 0, false
	}
	const maxScan = 10000
	depth := 0
	if runes[start] == open {
		for i := start; i < len(runes) && i < start+maxScan; i++ {
			switch runes[i] {
			case open:
				depth++
			case close:
				depth--
				if depth == 0 {
					return i, true
				}
			}
		}
		return 0, false
	}
	for i := start; i >= 0 && i > start-maxScan; i-- {
		switch runes[i] {
		case close:
			depth++
		case open:
			depth--
			if depth == 0 {
				return i, true
			}
		}
	}
	return 0, false
}

func (s *State) addNewline(doc *widgets.TextDocument, below bool) {
	sn := s.snapshot(doc)
	cursor := sn.cursorFlat(s.Sel)
	line := sn.lineOf(cursor)
	if below {
		at := sn.lineEndFlat(line)
		s.replaceRange(doc, sn.pos(at), sn.pos(at), "\n")
		sn = newSnapshot(doc)
		s.Sel = sn.pointSel(min(at+1, sn.len()))
	} else {
		at := sn.lineStartFlat(line)
		s.replaceRange(doc, sn.pos(at), sn.pos(at), "\n")
		sn = newSnapshot(doc)
		s.Sel = sn.pointSel(at)
	}
}

func (s *State) defaultToggleComments(doc *widgets.TextDocument) {
	sn := s.snapshot(doc)
	from, to := sn.selRange(s.Sel)
	firstLine := sn.lineOf(from)
	lastLine := sn.lineOf(max(from, to-1))
	allCommented := true
	for line := firstLine; line <= lastLine; line++ {
		if !strings.HasPrefix(strings.TrimSpace(sn.lines[line]), "//") {
			allCommented = false
			break
		}
	}
	for line := firstLine; line <= lastLine; line++ {
		start := sn.lineStartFlat(line)
		if allCommented {
			text := sn.lines[line]
			indent := len(text) - len(strings.TrimLeft(text, " \t"))
			if strings.HasPrefix(text[indent:], "//") {
				remove := 2
				if len(text) > indent+2 && text[indent+2] == ' ' {
					remove = 3
				}
				s.replaceRange(doc, sn.pos(start+indent), sn.pos(start+indent+remove), "")
			}
		} else {
			indent := sn.firstNonWhitespaceFlat(line) - start
			s.replaceRange(doc, sn.pos(start+indent), sn.pos(start+indent), "// ")
		}
	}
	sn = s.snapshot(doc)
	s.Sel = Selection{Anchor: sn.pos(sn.lineStartFlat(firstLine)), Head: sn.pos(sn.lineEndInclusive(lastLine))}
}

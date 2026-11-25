package shelix

import (
	"strings"
	"unicode"
	"unicode/utf8"

	. "go.hasen.dev/shirei"
)

// Command is a stable command name. Keymaps bind strokes to commands, and
// State.Register makes new names available.
type Command string

const (
	CmdMoveCharLeft            Command = "move_char_left"
	CmdMoveCharRight           Command = "move_char_right"
	CmdMoveDown                Command = "move_visual_line_down"
	CmdMoveUp                  Command = "move_visual_line_up"
	CmdMoveLineDown            Command = "move_line_down"
	CmdMoveLineUp              Command = "move_line_up"
	CmdNextWordStart           Command = "move_next_word_start"
	CmdPrevWordStart           Command = "move_prev_word_start"
	CmdNextWordEnd             Command = "move_next_word_end"
	CmdNextLongWordStart       Command = "move_next_long_word_start"
	CmdPrevLongWordStart       Command = "move_prev_long_word_start"
	CmdNextLongWordEnd         Command = "move_next_long_word_end"
	CmdFindNextChar            Command = "find_next_char"
	CmdFindTillChar            Command = "find_till_char"
	CmdFindPrevChar            Command = "find_prev_char"
	CmdFindTillPrevChar        Command = "till_prev_char"
	CmdRepeatLastMotion        Command = "repeat_last_motion"
	CmdGotoLineStart           Command = "goto_line_start"
	CmdGotoLineEnd             Command = "goto_line_end"
	CmdGotoFirstNonWhitespace  Command = "goto_first_nonwhitespace"
	CmdGotoFileStart           Command = "goto_file_start"
	CmdGotoLastLine            Command = "goto_last_line"
	CmdGotoLine                Command = "goto_line"
	CmdGotoColumn              Command = "goto_column"
	CmdGotoWindowTop           Command = "goto_window_top"
	CmdGotoWindowCenter        Command = "goto_window_center"
	CmdGotoWindowBottom        Command = "goto_window_bottom"
	CmdPageUp                  Command = "page_up"
	CmdPageDown                Command = "page_down"
	CmdHalfPageUp              Command = "page_cursor_half_up"
	CmdHalfPageDown            Command = "page_cursor_half_down"
	CmdScrollDown              Command = "scroll_down"
	CmdScrollUp                Command = "scroll_up"
	CmdAlignViewCenter         Command = "align_view_center"
	CmdAlignViewTop            Command = "align_view_top"
	CmdAlignViewBottom         Command = "align_view_bottom"
	CmdAlignViewMiddle         Command = "align_view_middle"
	CmdMatchBrackets           Command = "match_brackets"
	CmdInsertMode              Command = "insert_mode"
	CmdAppendMode              Command = "append_mode"
	CmdInsertAtLineStart       Command = "insert_at_line_start"
	CmdInsertAtLineEnd         Command = "insert_at_line_end"
	CmdOpenBelow               Command = "open_below"
	CmdOpenAbove               Command = "open_above"
	CmdNormalMode              Command = "normal_mode"
	CmdUndo                    Command = "undo"
	CmdRedo                    Command = "redo"
	CmdEarlier                 Command = "earlier"
	CmdLater                   Command = "later"
	CmdYank                    Command = "yank"
	CmdPasteAfter              Command = "paste_after"
	CmdPasteBefore             Command = "paste_before"
	CmdSelectRegister          Command = "select_register"
	CmdIndent                  Command = "indent"
	CmdUnindent                Command = "unindent"
	CmdFormatSelections        Command = "format_selections"
	CmdDeleteSelection         Command = "delete_selection"
	CmdDeleteSelectionNoYank   Command = "delete_selection_noyank"
	CmdChangeSelection         Command = "change_selection"
	CmdChangeSelectionNoYank   Command = "change_selection_noyank"
	CmdReplace                 Command = "replace"
	CmdReplaceWithYanked       Command = "replace_with_yanked"
	CmdSwitchCase              Command = "switch_case"
	CmdToLowercase             Command = "switch_to_lowercase"
	CmdToUppercase             Command = "switch_to_uppercase"
	CmdIncrement               Command = "increment"
	CmdDecrement               Command = "decrement"
	CmdRepeatLastInsert        Command = "repeat_last_insert"
	CmdSelectAll               Command = "select_all"
	CmdExtendLineBelow         Command = "extend_line_below"
	CmdExtendToLineBounds      Command = "extend_to_line_bounds"
	CmdShrinkToLineBounds      Command = "shrink_to_line_bounds"
	CmdCollapseSelection       Command = "collapse_selection"
	CmdFlipSelections          Command = "flip_selections"
	CmdEnsureForward           Command = "ensure_selections_forward"
	CmdKeepPrimary             Command = "keep_primary_selection"
	CmdRemovePrimary           Command = "remove_primary_selection"
	CmdJoinSelections          Command = "join_selections"
	CmdJoinSelectionsSpace     Command = "join_selections_space"
	CmdTrimSelections          Command = "trim_selections"
	CmdSplitOnNewline          Command = "split_selection_on_newline"
	CmdSelectRegex             Command = "select_regex"
	CmdSplitSelection          Command = "split_selection"
	CmdKeepSelections          Command = "keep_selections"
	CmdRemoveSelections        Command = "remove_selections"
	CmdRotateBackward          Command = "rotate_selections_backward"
	CmdRotateForward           Command = "rotate_selections_forward"
	CmdRotateContentsBackward  Command = "rotate_selection_contents_backward"
	CmdRotateContentsForward   Command = "rotate_selection_contents_forward"
	CmdCopyOnNextLine          Command = "copy_selection_on_next_line"
	CmdCopyOnPrevLine          Command = "copy_selection_on_prev_line"
	CmdMergeSelections         Command = "merge_selections"
	CmdMergeConsecutive        Command = "merge_consecutive_selections"
	CmdAlignSelections         Command = "align_selections"
	CmdSearch                  Command = "search"
	CmdRSearch                 Command = "rsearch"
	CmdSearchNext              Command = "search_next"
	CmdSearchPrev              Command = "search_prev"
	CmdSearchSelectionWord     Command = "search_selection_detect_word_boundaries"
	CmdSearchSelection         Command = "search_selection"
	CmdSelectMode              Command = "select_mode"
	CmdEnterGoto               Command = "enter_goto"
	CmdEnterMatch              Command = "enter_match"
	CmdEnterView               Command = "enter_view"
	CmdEnterStickyView         Command = "enter_sticky_view"
	CmdEnterWindow             Command = "enter_window"
	CmdEnterSpace              Command = "enter_space"
	CmdEnterUnimpairedForward  Command = "enter_unimpaired_forward"
	CmdEnterUnimpairedBackward Command = "enter_unimpaired_backward"
	CmdCommandMode             Command = "command_mode"
	CmdEscape                  Command = "escape"
	CmdToggleComments          Command = "toggle_comments"
	CmdToggleBlockComments     Command = "toggle_block_comments"
	CmdToggleLineComments      Command = "toggle_line_comments"
	CmdYankToClipboard         Command = "yank_to_clipboard"
	CmdYankMainToClipboard     Command = "yank_main_selection_to_clipboard"
	CmdPasteClipboardAfter     Command = "paste_clipboard_after"
	CmdPasteClipboardBefore    Command = "paste_clipboard_before"
	CmdReplaceClipboard        Command = "replace_selections_with_clipboard"
	CmdSurroundAdd             Command = "surround_add"
	CmdSurroundReplace         Command = "surround_replace"
	CmdSurroundDelete          Command = "surround_delete"
	CmdTextObjectAround        Command = "select_textobject_around"
	CmdTextObjectInner         Command = "select_textobject_inner"
	CmdGotoNextParagraph       Command = "goto_next_paragraph"
	CmdGotoPrevParagraph       Command = "goto_prev_paragraph"
	CmdAddNewlineBelow         Command = "add_newline_below"
	CmdAddNewlineAbove         Command = "add_newline_above"
	CmdRotateView              Command = "rotate_view"
	CmdWindowClose             Command = "wclose"
	CmdWindowOnly              Command = "wonly"
	CmdUnsupported             Command = "unsupported"
)

// DefaultKeymap is the Helix normal-mode keymap. Minor modes live in their own
// tables; State.Bind overrides an entry without mutating this map.
func defaultKeymaps() map[Mode]map[string]Command {
	normal := map[string]Command{
		"h": CmdMoveCharLeft, "left": CmdMoveCharLeft,
		"j": CmdMoveDown, "down": CmdMoveDown,
		"k": CmdMoveUp, "up": CmdMoveUp,
		"l": CmdMoveCharRight, "right": CmdMoveCharRight,
		"w":    CmdNextWordStart,
		"b":    CmdPrevWordStart,
		"e":    CmdNextWordEnd,
		"W":    CmdNextLongWordStart,
		"B":    CmdPrevLongWordStart,
		"E":    CmdNextLongWordEnd,
		"t":    CmdFindTillChar,
		"f":    CmdFindNextChar,
		"T":    CmdFindTillPrevChar,
		"F":    CmdFindPrevChar,
		"A-.":  CmdRepeatLastMotion,
		"home": CmdGotoLineStart, "0": CmdGotoLineStart,
		"end": CmdGotoLineEnd, "gl": CmdGotoLineEnd,
		"gs":  CmdGotoFirstNonWhitespace,
		"gg":  CmdGotoFileStart,
		"ge":  CmdGotoLastLine,
		"G":   CmdGotoLine,
		"g|":  CmdGotoColumn,
		"C-b": CmdPageUp, "pageup": CmdPageUp,
		"C-f": CmdPageDown, "pagedown": CmdPageDown,
		"C-u": CmdHalfPageUp,
		"C-d": CmdHalfPageDown,
		"gt":  CmdGotoWindowTop, "gc": CmdGotoWindowCenter, "gb": CmdGotoWindowBottom,
		"gj": CmdMoveLineDown, "gk": CmdMoveLineUp,
		"mm": CmdMatchBrackets,
		"i":  CmdInsertMode, "a": CmdAppendMode,
		"I": CmdInsertAtLineStart, "A": CmdInsertAtLineEnd,
		"o": CmdOpenBelow, "O": CmdOpenAbove,
		"esc": CmdNormalMode,
		".":   CmdRepeatLastInsert,
		"u":   CmdUndo, "U": CmdRedo,
		"A-u": CmdEarlier, "A-U": CmdLater,
		"y": CmdYank, "p": CmdPasteAfter, "P": CmdPasteBefore,
		"\"": CmdSelectRegister,
		">":  CmdIndent, "<": CmdUnindent, "=": CmdFormatSelections,
		"d": CmdDeleteSelection, "A-d": CmdDeleteSelectionNoYank,
		"c": CmdChangeSelection, "A-c": CmdChangeSelectionNoYank,
		"r": CmdReplace, "R": CmdReplaceWithYanked,
		"~": CmdSwitchCase, "`": CmdToLowercase, "A-`": CmdToUppercase,
		"C-a": CmdIncrement, "C-x": CmdDecrement,
		"%": CmdSelectAll,
		"x": CmdExtendLineBelow, "X": CmdExtendToLineBounds, "A-x": CmdShrinkToLineBounds,
		";": CmdCollapseSelection, "A-;": CmdFlipSelections, "A-:": CmdEnsureForward,
		",": CmdKeepPrimary, "A-,": CmdRemovePrimary,
		"J": CmdJoinSelections, "A-J": CmdJoinSelectionsSpace,
		"_":   CmdTrimSelections,
		"A-s": CmdSplitOnNewline,
		"s":   CmdSelectRegex, "S": CmdSplitSelection,
		"K": CmdKeepSelections, "A-K": CmdRemoveSelections,
		"C": CmdCopyOnNextLine, "A-C": CmdCopyOnPrevLine,
		"(": CmdRotateBackward, ")": CmdRotateForward,
		"A-(": CmdRotateContentsBackward, "A-)": CmdRotateContentsForward,
		"A--": CmdMergeSelections, "A-_": CmdMergeConsecutive,
		"&": CmdAlignSelections,
		"/": CmdSearch, "?": CmdRSearch,
		"n": CmdSearchNext, "N": CmdSearchPrev,
		"*": CmdSearchSelectionWord, "A-*": CmdSearchSelection,
		"v": CmdSelectMode,
		"g": CmdEnterGoto, "m": CmdEnterMatch, ":": CmdCommandMode,
		"z": CmdEnterView, "Z": CmdEnterStickyView,
		"C-w": CmdEnterWindow, "space": CmdEnterSpace,
		"C-c": CmdToggleComments,
		"[":   CmdEnterUnimpairedBackward, "]": CmdEnterUnimpairedForward,
		"Q": CmdUnsupported, "q": CmdUnsupported,
		"C-i": CmdUnsupported, "C-o": CmdUnsupported, "C-s": CmdUnsupported,
		"A-o": CmdUnsupported, "A-i": CmdUnsupported, "A-p": CmdUnsupported,
		"A-n": CmdUnsupported, "A-a": CmdUnsupported, "A-I": CmdUnsupported,
		"A-e": CmdUnsupported, "A-b": CmdUnsupported,
		"A-up": CmdUnsupported, "A-down": CmdUnsupported,
		"A-left": CmdUnsupported, "A-right": CmdUnsupported, "A-S-down": CmdUnsupported,
		"tab": CmdUnsupported,
		"|":   CmdUnsupported, "A-|": CmdUnsupported, "!": CmdUnsupported, "A-!": CmdUnsupported, "$": CmdUnsupported,
	}
	selectMode := cloneKeymap(normal)
	selectMode["v"] = CmdSelectMode

	gotoMode := map[string]Command{
		"g": CmdGotoFileStart, "e": CmdGotoLastLine,
		"h": CmdGotoLineStart, "l": CmdGotoLineEnd, "s": CmdGotoFirstNonWhitespace,
		"|": CmdGotoColumn, "j": CmdMoveLineDown, "k": CmdMoveLineUp,
		"t": CmdGotoWindowTop, "c": CmdGotoWindowCenter, "b": CmdGotoWindowBottom,
		".": CmdUnsupported, "d": CmdUnsupported, "D": CmdUnsupported, "y": CmdUnsupported,
		"r": CmdUnsupported, "i": CmdUnsupported, "a": CmdUnsupported,
		"m": CmdUnsupported, "n": CmdUnsupported, "p": CmdUnsupported,
		"f": CmdUnsupported, "w": CmdUnsupported,
	}

	matchMode := map[string]Command{
		"m": CmdMatchBrackets,
		"s": CmdSurroundAdd, "r": CmdSurroundReplace, "d": CmdSurroundDelete,
		"a": CmdTextObjectAround, "i": CmdTextObjectInner,
	}

	viewMode := map[string]Command{
		"z": CmdAlignViewCenter, "c": CmdAlignViewCenter,
		"t": CmdAlignViewTop, "b": CmdAlignViewBottom, "m": CmdAlignViewMiddle,
		"j": CmdScrollDown, "down": CmdScrollDown,
		"k": CmdScrollUp, "up": CmdScrollUp,
		"C-f": CmdPageDown, "pagedown": CmdPageDown,
		"C-b": CmdPageUp, "pageup": CmdPageUp,
		"C-u": CmdHalfPageUp, "C-d": CmdHalfPageDown,
		"backspace": CmdHalfPageUp, "space": CmdHalfPageDown,
		"/": CmdSearch, "?": CmdRSearch, "n": CmdSearchNext, "N": CmdSearchPrev,
		"esc": CmdEscape,
	}

	windowMode := map[string]Command{
		"w": CmdRotateView, "C-w": CmdRotateView,
		"q": CmdWindowClose, "C-q": CmdWindowClose, "o": CmdWindowOnly,
		"h": CmdUnsupported, "j": CmdUnsupported, "k": CmdUnsupported, "l": CmdUnsupported,
		"C-h": CmdUnsupported, "C-j": CmdUnsupported, "C-k": CmdUnsupported, "C-l": CmdUnsupported,
		"left": CmdUnsupported, "down": CmdUnsupported, "up": CmdUnsupported, "right": CmdUnsupported,
		"v": CmdUnsupported, "C-v": CmdUnsupported, "s": CmdUnsupported, "C-s": CmdUnsupported,
		"H": CmdUnsupported, "J": CmdUnsupported, "K": CmdUnsupported, "L": CmdUnsupported,
		"t": CmdUnsupported, "C-t": CmdUnsupported, "n": CmdUnsupported,
		"f": CmdUnsupported, "F": CmdUnsupported, "esc": CmdEscape,
	}

	spaceMode := map[string]Command{
		"w": CmdEnterWindow,
		"y": CmdYankToClipboard, "Y": CmdYankMainToClipboard,
		"p": CmdPasteClipboardAfter, "P": CmdPasteClipboardBefore,
		"R": CmdReplaceClipboard,
		"c": CmdToggleComments, "C": CmdToggleBlockComments, "A-c": CmdToggleLineComments,
		"esc": CmdEscape,
	}

	unimpaired := map[string]Command{
		"d": CmdUnsupported, "D": CmdUnsupported,
		"f": CmdUnsupported, "t": CmdUnsupported, "a": CmdUnsupported, "c": CmdUnsupported,
		"T": CmdUnsupported, "g": CmdUnsupported, "G": CmdUnsupported,
		"p":     CmdGotoNextParagraph,
		"space": CmdAddNewlineBelow,
		"esc":   CmdEscape,
	}

	return map[Mode]map[string]Command{
		ModeNormal:     normal,
		ModeSelect:     selectMode,
		ModeGoto:       gotoMode,
		ModeMatch:      matchMode,
		ModeView:       viewMode,
		ModeStickyView: viewMode,
		ModeWindow:     windowMode,
		ModeSpace:      spaceMode,
		ModeUnimpaired: unimpaired,
	}
}

func cloneKeymap(m map[string]Command) map[string]Command {
	out := make(map[string]Command, len(m))
	for k, v := range m {
		out[k] = v
	}
	return out
}

func (s *State) initKeys() {
	s.keys = defaultKeymaps()
}

var specialKeyNames = map[KeyCode]string{
	KeyLeft: "left", KeyRight: "right", KeyUp: "up", KeyDown: "down",
	KeyEnter: "enter", KeyEscape: "esc", KeyHome: "home", KeyEnd: "end",
	KeyDeleteBackward: "backspace", KeyDeleteForward: "delete",
	KeyPageUp: "pageup", KeyPageDown: "pagedown", KeyTab: "tab", KeySpace: "space",
	KeyInsert: "insert", KeyBack: "backspace",
	KeyF1: "f1", KeyF2: "f2", KeyF3: "f3", KeyF4: "f4", KeyF5: "f5", KeyF6: "f6",
	KeyF7: "f7", KeyF8: "f8", KeyF9: "f9", KeyF10: "f10", KeyF11: "f11", KeyF12: "f12",
}

var shiftedKeys = map[rune]rune{
	'`': '~', '1': '!', '2': '@', '3': '#', '4': '$', '5': '%',
	'6': '^', '7': '&', '8': '*', '9': '(', '0': ')',
	'-': '_', '=': '+', '[': '{', ']': '}', '\\': '|',
	';': ':', '\'': '"', ',': '<', '.': '>', '/': '?',
}

// strokeFor converts one frame of input into canonical Helix key notation.
// Printable keys prefer the text the OS layout produced; control and alt
// chords fall back to the physical position, like Shirei shortcuts do.
func strokeFor(input *FrameInputData, mods Modifiers) (string, bool) {
	if input.Key == KeyCodeNone && input.Text == "" {
		return "", false
	}
	if name, ok := specialKeyNames[input.Key]; ok {
		if name == "space" && mods&ModShift != 0 {
			return "S-space", true
		}
		return modPrefix(mods) + name, true
	}
	key := input.Key
	if key >= 32 && key < 127 {
		base := rune(key)
		if base >= 'A' && base <= 'Z' {
			base += 'a' - 'A'
		}
		if mods&(ModCtrl|ModAlt|ModCmd|ModSuper) != 0 {
			if mods&ModShift != 0 {
				if shifted, ok := shiftedKeys[base]; ok {
					base = shifted
				} else if base >= 'a' && base <= 'z' {
					base += 'A' - 'a'
				}
			}
			return commandModPrefix(mods) + string(base), true
		}
		if text := input.Text; text != "" {
			r, size := utf8.DecodeRuneInString(text)
			if size == len(text) && !unicode.IsControl(r) {
				return string(r), true
			}
		}
		if mods&ModShift != 0 {
			if r, ok := shiftedKeys[base]; ok {
				return string(r), true
			}
			if base >= 'a' && base <= 'z' {
				return string(base - 'a' + 'A'), true
			}
		}
		return string(base), true
	}
	if input.Text != "" {
		r, size := utf8.DecodeRuneInString(input.Text)
		if size == len(input.Text) && !unicode.IsControl(r) {
			return string(r), true
		}
	}
	return "", false
}

func commandModPrefix(mods Modifiers) string { return modPrefix(mods &^ ModShift) }

func modPrefix(mods Modifiers) string {
	var b strings.Builder
	if mods&ModCtrl != 0 {
		b.WriteString("C-")
	}
	if mods&ModAlt != 0 {
		b.WriteString("A-")
	}
	if mods&ModCmd != 0 {
		b.WriteString("D-")
	}
	if mods&ModSuper != 0 {
		b.WriteString("Super-")
	}
	if mods&ModShift != 0 {
		b.WriteString("S-")
	}
	return b.String()
}

var specialStrokeNames = map[string]bool{
	"esc": true, "enter": true, "tab": true, "space": true, "backspace": true,
	"delete": true, "insert": true, "left": true, "right": true, "up": true,
	"down": true, "home": true, "end": true, "pageup": true, "pagedown": true,
	"f1": true, "f2": true, "f3": true, "f4": true, "f5": true, "f6": true,
	"f7": true, "f8": true, "f9": true, "f10": true, "f11": true, "f12": true,
}

var strokeAliases = map[string]string{
	"escape": "esc", "esc": "esc", "ret": "enter", "return": "enter",
	"backspace": "backspace", "bs": "backspace", "del": "delete",
	"pageup": "pageup", "pagedown": "pagedown",
	"space": "space", "tab": "tab",
	"minus": "-", "hyphen": "-", "equal": "=", "plus": "+",
	"underscore": "_", "colon": ":", "semicolon": ";",
	"backtick": "`", "quote": "'", "comma": ",", "period": ".", "slash": "/",
}

// normalizeStroke canonicalises user-written stroke notation ("Ctrl-w",
// "Alt-;", "Esc") into the form the keymaps use.
func normalizeStroke(stroke string) string {
	s := stroke
	var prefix strings.Builder
	for {
		switch {
		case strings.HasPrefix(s, "Ctrl-"):
			prefix.WriteString("C-")
			s = s[len("Ctrl-"):]
		case strings.HasPrefix(s, "C-"):
			prefix.WriteString("C-")
			s = s[2:]
		case strings.HasPrefix(s, "Alt-"):
			prefix.WriteString("A-")
			s = s[len("Alt-"):]
		case strings.HasPrefix(s, "A-"):
			prefix.WriteString("A-")
			s = s[2:]
		case strings.HasPrefix(s, "Shift-"):
			prefix.WriteString("S-")
			s = s[len("Shift-"):]
		case strings.HasPrefix(s, "S-"):
			prefix.WriteString("S-")
			s = s[2:]
		case strings.HasPrefix(s, "Cmd-"):
			prefix.WriteString("D-")
			s = s[len("Cmd-"):]
		case strings.HasPrefix(s, "D-"):
			prefix.WriteString("D-")
			s = s[2:]
		case strings.HasPrefix(s, "Super-"):
			prefix.WriteString("Super-")
			s = s[len("Super-"):]
		default:
			lower := strings.ToLower(s)
			if alias, ok := strokeAliases[lower]; ok {
				return prefix.String() + alias
			}
			if specialStrokeNames[lower] {
				return prefix.String() + lower
			}
			return prefix.String() + s
		}
	}
}

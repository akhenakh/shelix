// Package shelix brings Helix-style modal editing to Shirei's document editor.
//
// shelix is a keymap and editing engine, not a new text view: it drives a
// widgets.TextDocument and renders through widgets.TextEditor. Applications
// keep the document in their own state and call TextEditor each frame, exactly
// as they would call the stock widget.
//
//	var document widgets.TextDocument
//
//	func view() {
//		shelix.TextEditor(&document)
//	}
//
// The engine implements Helix normal/select/insert modes, motions, counts,
// registers, search, surround and a useful subset of minor modes. Features
// that need language servers, tree-sitter, multiple cursors or a window
// manager are reported through a message or exposed as callbacks; see the
// README for the exact coverage.
package shelix

import (
	"fmt"
	"unicode/utf8"

	"go.hasen.dev/shirei"
	"go.hasen.dev/shirei/widgets"
)

// Mode is the current Helix editing mode. Minor modes such as ModeGoto are
// entered from normal mode and typically return to it after one command.
type Mode uint8

const (
	ModeNormal Mode = iota
	ModeInsert
	ModeSelect
	ModeGoto
	ModeMatch
	ModeView
	ModeStickyView
	ModeWindow
	ModeSpace
	ModeUnimpaired
)

func (m Mode) String() string {
	switch m {
	case ModeInsert:
		return "insert"
	case ModeSelect:
		return "select"
	case ModeGoto:
		return "goto"
	case ModeMatch:
		return "match"
	case ModeView:
		return "view"
	case ModeStickyView:
		return "view"
	case ModeWindow:
		return "window"
	case ModeSpace:
		return "space"
	case ModeUnimpaired:
		return "unimpaired"
	default:
		return "normal"
	}
}

// Label is the short upper-case name shown in the status line.
func (m Mode) Label() string {
	switch m {
	case ModeInsert:
		return "INSERT"
	case ModeSelect:
		return "SELECT"
	case ModeGoto:
		return "GOTO"
	case ModeMatch:
		return "MATCH"
	case ModeView, ModeStickyView:
		return "VIEW"
	case ModeWindow:
		return "WINDOW"
	case ModeSpace:
		return "SPACE"
	case ModeUnimpaired:
		return "UNIMPAIRED"
	default:
		return "NORMAL"
	}
}

// Position is a gap between runes: (Line, Rune) with Rune in [0, len(line)].
// A position at len(line) is the gap before the line terminator, so selecting
// from (line, len) to (line+1, 0) selects the newline itself.
type Position struct {
	Line int
	Rune int
}

// Before reports whether p is before q in document order.
func (p Position) Before(q Position) bool {
	return p.Line < q.Line || (p.Line == q.Line && p.Rune < q.Rune)
}

// Selection is a Helix range in gap coordinates. Anchor is the fixed end and
// Head is the end that motions move. The selection is half-open: it covers
// [From, To). A zero-width selection is a caret.
type Selection struct {
	Anchor Position
	Head   Position
}

// From is the lower endpoint regardless of direction.
func (s Selection) From() Position {
	if s.Head.Before(s.Anchor) {
		return s.Head
	}
	return s.Anchor
}

// To is the higher endpoint regardless of direction.
func (s Selection) To() Position {
	if s.Head.Before(s.Anchor) {
		return s.Anchor
	}
	return s.Head
}

// IsEmpty reports a zero-width selection.
func (s Selection) IsEmpty() bool { return s.Anchor == s.Head }

// Forward reports whether the head is at or after the anchor.
func (s Selection) Forward() bool { return !s.Head.Before(s.Anchor) }

// Normalized returns the selection with Anchor before Head.
func (s Selection) Normalized() Selection {
	if s.Head.Before(s.Anchor) {
		return Selection{Anchor: s.Head, Head: s.Anchor}
	}
	return s
}

// Flattened converts the selection to document-order endpoints.
func (s Selection) Flattened() (from, to Position) { return s.From(), s.To() }

type pendingKind uint8

const (
	pendingNone pendingKind = iota
	pendingFindChar
	pendingReplaceChar
	pendingRegister
	pendingSurroundAdd
	pendingSurroundDelete
	pendingSurroundReplaceFrom
	pendingSurroundReplaceTo
	pendingTextObject
	pendingInsertRegister
)

type promptKind uint8

const (
	promptNone promptKind = iota
	promptSearchForward
	promptSearchBackward
	promptCommand
	promptSelectRegex
	promptKeepRegex
	promptRemoveRegex
	promptShellPipe
)

type prompt struct {
	kind   promptKind
	text   []rune
	cursor int
}

func (p *prompt) string() string { return string(p.text) }

// State is the modal state associated with one document. It persists across
// frames; StateOf returns the instance the widget uses. Treat its fields as
// read-only unless you are deliberately steering the editor; use SetSelection,
// SetMode and Bind for changes.
type State struct {
	// Mode is the active Helix mode.
	Mode Mode
	// Sel is the current selection.
	Sel Selection
	// Registers holds named yank buffers. The unnamed register is the
	// empty rune (zero value).
	Registers map[rune]string

	linewiseRegisters map[rune]bool
	// Register is the register selected with '"'. Zero means unnamed.
	Register rune

	// SearchPattern is the last regular expression.
	SearchPattern string
	// lastSearchForward records the direction of the last / or ? search.
	lastSearchForward bool

	keys     map[Mode]map[string]Command
	commands map[Command]CommandFunc

	cfg        Config
	focused    bool
	edited     bool
	lastView   widgets.TextEditorState
	message    string
	prompt     prompt
	count      int
	countGiven bool
	pending    pendingKind
	pendCount  int
	pendRune   rune
	pendFrom   rune

	lastFind        rune
	lastFindCmd     Command
	lastInsert      string
	insertFrom      Position
	insertAppend    bool
	insertLinewise  bool
	insertKind      Command
	lastInsertKind  Command
	insertPending   string
	insertNavigated bool

	goalCol int
	hasGoal bool

	returnMode       Mode
	clipboardPending clipboardAction
	mouseSelecting   bool

	scrollRequest *scrollRequest
}

type clipboardAction uint8

const (
	clipboardNone clipboardAction = iota
	clipboardAfter
	clipboardBefore
	clipboardReplace
)

type scrollRequest struct {
	line int
	frac float32
}

// StateOf returns the persistent Helix state for doc, creating it on first
// use. It can be called from outside a frame to inspect the mode or bind keys.
func StateOf(doc *widgets.TextDocument) *State {
	if doc == nil {
		return &State{}
	}
	st := widgetsState(doc)
	if st.Registers == nil {
		st.Registers = make(map[rune]string)
	}
	if st.linewiseRegisters == nil {
		st.linewiseRegisters = make(map[rune]bool)
	}
	if st.keys == nil {
		st.lastSearchForward = true
		st.initKeys()
		a, h := doc.Selection()
		st.Sel = Selection{Anchor: fromLinePos(a), Head: fromLinePos(h)}
	}
	return st
}

// SetMode changes the active mode without touching the document. To leave
// insert mode the way Escape does, let the editor handle the key or call
// SetMode from a frame where the document cursor is current.
func (s *State) SetMode(m Mode) { s.Mode = m }

// SetSelection places the selection using gap coordinates.
func (s *State) SetSelection(anchor, head Position) {
	s.Sel = Selection{Anchor: anchor, Head: head}
	s.hasGoal = false
}

// SyncSelection adopts the document's current selection after an edit made
// outside shelix, such as an LSP code action or an inserted snippet. Pending
// prefixes and counts are cleared.
func (s *State) SyncSelection(doc *widgets.TextDocument) {
	if doc == nil {
		return
	}
	s.adoptDocumentSelection(doc)
	s.clearPending()
	s.count = 0
	s.countGiven = false
}

// Cursor returns the block-cursor position for the current selection. In
// insert mode this is the insertion point; in normal and select modes it is
// the character under the block cursor (the previous rune for a forward
// selection).
func (s *State) Cursor(doc *widgets.TextDocument) Position {
	a, h := s.Sel.Anchor, s.Sel.Head
	if !a.Before(h) {
		return h
	}
	if h.Rune > 0 {
		return Position{Line: h.Line, Rune: h.Rune - 1}
	}
	if h.Line > 0 {
		line := h.Line - 1
		if doc != nil && line >= doc.LineCount() {
			line = doc.LineCount() - 1
		}
		rune := 0
		if doc != nil {
			rune = utf8.RuneCountInString(doc.Line(line))
		}
		return Position{Line: line, Rune: rune}
	}
	return h
}

// selectionIsOneChar reports whether the range covers at most one rune,
// including the single-newline selection made by moving past a line end.
func (s *State) selectionIsOneChar(doc *widgets.TextDocument) bool {
	a, h := s.Sel.Anchor, s.Sel.Head
	if a == h {
		return true
	}
	if h.Before(a) {
		a, h = h, a
	}
	if a.Line == h.Line {
		return h.Rune-a.Rune <= 1
	}
	if h.Line == a.Line+1 && h.Rune == 0 && doc != nil {
		return a.Rune >= utf8.RuneCountInString(doc.Line(a.Line))
	}
	return false
}

// displaySelection maps the logical Helix selection onto what the Shirei
// editor should paint. A one-character block cursor becomes a caret at the
// block position, so moving vertically onto a newline does not paint a
// selection and leave the caret on the following line.
func (s *State) displaySelection(doc *widgets.TextDocument) (Position, Position) {
	if s.Mode == ModeInsert || !s.selectionIsOneChar(doc) {
		return s.Sel.Anchor, s.Sel.Head
	}
	c := s.Cursor(doc)
	return c, c
}

// Message returns the last status message.
func (s *State) Message() string { return s.message }

// SetMessage shows a transient status message.
func (s *State) SetMessage(msg string) { s.message = msg }

// Forget releases the state attached to doc. Call it when a document is
// discarded so a new buffer cannot inherit stale modal state from a reused
// pointer.
func Forget(doc *widgets.TextDocument) {
	if doc != nil {
		shirei.DeleteHookedData(doc, stateHook)
	}
}

// Reset clears the selection, mode, pending state, registers and search for
// doc, keeping custom key bindings. Call it after replacing the document
// contents with SetText.
func (s *State) Reset() {
	keys, commands := s.keys, s.commands
	*s = State{
		Registers:         make(map[rune]string),
		linewiseRegisters: make(map[rune]bool),
		lastSearchForward: true,
		keys:              keys,
		commands:          commands,
	}
	if s.keys == nil {
		s.initKeys()
	}
}

// Bind maps a key stroke to a built-in command in mode. Stroke uses Helix
// notation, for example "w", "G", "C-w", "A-;" or "space". An empty command
// unbinds the stroke.
func (s *State) Bind(mode Mode, stroke string, cmd Command) {
	if s.keys == nil {
		s.initKeys()
	}
	m := s.keys[mode]
	if m == nil {
		m = make(map[string]Command)
		s.keys[mode] = m
	}
	key := normalizeStroke(stroke)
	if cmd == "" {
		delete(m, key)
		return
	}
	m[key] = cmd
}

// BindFunc maps a key stroke to a custom command and returns the registered
// command name.
func (s *State) BindFunc(mode Mode, stroke string, fn CommandFunc) Command {
	name := Command(fmt.Sprintf("custom.%d.%s", mode, normalizeStroke(stroke)))
	s.RegisterCommand(name, fn)
	s.Bind(mode, stroke, name)
	return name
}

// RegisterCommand makes a command name callable from keymaps.
func (s *State) RegisterCommand(name Command, fn CommandFunc) {
	if s.commands == nil {
		s.commands = make(map[Command]CommandFunc)
	}
	s.commands[name] = fn
}

// CommandFunc implements a custom command. It runs on the UI thread during
// the frame; mutate the document or state directly.
type CommandFunc func(*State, *widgets.TextDocument)

// SelectedText returns the exact text of the current selection without
// leaving the document selection changed.
func (s *State) SelectedText(doc *widgets.TextDocument) string {
	if doc == nil {
		return ""
	}
	a, h := doc.Selection()
	doc.SetSelection(s.Sel.Anchor.lp(), s.Sel.Head.lp())
	text := doc.SelectedText()
	doc.SetSelection(a, h)
	return text
}

package shelix

import (
	"testing"

	. "go.hasen.dev/shirei"
	"go.hasen.dev/shirei/widgets"
)

func driveFrame(doc *widgets.TextDocument, key KeyCode, text string, mods Modifiers) {
	GetHost().WindowSize = Vec2{800, 600}
	GetHost().WindowScale = 1
	in := GetInputState()
	in.Modifiers = mods
	in.MousePoint = Vec2{-1000, -1000}
	fi := GetFrameInput()
	*fi = FrameInputData{Key: key, Text: text}
	RunFrameFn(func() {
		Container(Attrs(Viewport), func() {
			TextEditor(doc, WithStatusLine(true), WithLineNumbers(true))
		})
	})
}

func TestTextEditorDrivesKeys(t *testing.T) {
	var doc widgets.TextDocument
	doc.SetText("Basic forward motion stops\n")
	state := StateOf(&doc)
	state.Reset()
	state.SetSelection(Position{}, Position{Rune: 1})
	ResetInputSession()

	// The first frame mounts the editor and takes focus; the second is the
	// first frame whose keys are handled.
	driveFrame(&doc, 0, "", 0)
	driveFrame(&doc, 0, "", 0)

	driveFrame(&doc, KeyW, "w", 0)
	if got := state.SelectedText(&doc); got != "Basic " {
		t.Fatalf("w selection = %q, want %q", got, "Basic ")
	}

	driveFrame(&doc, KeyD, "d", 0)
	if got := doc.Text(); got != "forward motion stops\n" {
		t.Fatalf("after d = %q", got)
	}

	driveFrame(&doc, KeyI, "i", 0)
	if state.Mode != ModeInsert {
		t.Fatalf("mode after i = %v", state.Mode)
	}
	driveFrame(&doc, KeyX, "X", 0)
	if got := doc.Text(); got != "Xforward motion stops\n" {
		t.Fatalf("after insert = %q", got)
	}
	driveFrame(&doc, KeyEscape, "", 0)
	if state.Mode != ModeNormal {
		t.Fatalf("mode after escape = %v", state.Mode)
	}
	if got := state.SelectedText(&doc); got != "f" {
		t.Fatalf("selection after escape = %q, want f", got)
	}

	driveFrame(&doc, KeyU, "u", 0)
	if got := doc.Text(); got != "forward motion stops\n" {
		t.Fatalf("after undo = %q", got)
	}
}

func TestTextEditorRendersHeadless(t *testing.T) {
	if !WaitForSystemFontScan() {
		t.Skip("no system fonts available")
	}
	var doc widgets.TextDocument
	doc.SetText("package main\n\nfunc main() {\n\tprintln(\"hello\")\n}\n")
	img := RenderToImage(800, 400, func() {
		Container(Attrs(Viewport), func() {
			TextEditor(&doc)
		})
	})
	if img == nil || img.Bounds().Dx() == 0 || img.Bounds().Dy() == 0 {
		t.Fatal("empty render")
	}
	// The document text should produce dark ink above the status row.
	ink := false
	for y := 0; y < img.Bounds().Dy()/2 && !ink; y++ {
		for x := 0; x < img.Bounds().Dx()/2; x++ {
			r, g, b, _ := img.At(x, y).RGBA()
			if r>>8 < 100 && g>>8 < 100 && b>>8 < 100 {
				ink = true
				break
			}
		}
	}
	if !ink {
		t.Fatal("no text ink in render")
	}
}

func driveFrameExt(doc *widgets.TextDocument, cfg Config, key KeyCode, text string, mods Modifiers) (out widgets.TextEditorState) {
	GetHost().WindowSize = Vec2{800, 600}
	GetHost().WindowScale = 1
	in := GetInputState()
	in.Modifiers = mods
	in.MousePoint = Vec2{-1000, -1000}
	fi := GetFrameInput()
	*fi = FrameInputData{Key: key, Text: text}
	RunFrameFn(func() {
		Container(Attrs(Viewport), func() {
			out = TextEditorExt(doc, cfg)
		})
	})
	return out
}

func TestSearchPrompt(t *testing.T) {
	var doc widgets.TextDocument
	doc.SetText("alpha beta gamma beta\n")
	state := StateOf(&doc)
	state.Reset()
	ResetInputSession()
	driveFrame(&doc, 0, "", 0)
	driveFrame(&doc, 0, "", 0)

	for _, k := range []struct {
		key  KeyCode
		text string
	}{{KeyCode('/'), "/"}, {KeyB, "b"}, {KeyE, "e"}, {KeyT, "t"}, {KeyA, "a"}} {
		driveFrame(&doc, k.key, k.text, 0)
	}
	if state.prompt.kind != promptSearchForward {
		t.Fatalf("prompt not open: %v", state.prompt.kind)
	}
	if state.prompt.string() != "beta" {
		t.Fatalf("prompt text = %q", state.prompt.string())
	}
	driveFrame(&doc, KeyEnter, "", 0)
	if state.prompt.kind != promptNone {
		t.Fatal("prompt did not close")
	}
	if got := state.SelectedText(&doc); got != "beta" {
		t.Fatalf("search selection = %q", got)
	}
}

func TestCommandPromptSave(t *testing.T) {
	var doc widgets.TextDocument
	doc.SetText("hello\n")
	state := StateOf(&doc)
	state.Reset()
	ResetInputSession()
	cfg := DefaultConfig()
	saved := false
	cfg.Save = func(*State, *widgets.TextDocument) error {
		saved = true
		return nil
	}
	driveFrameExt(&doc, cfg, 0, "", 0)
	driveFrameExt(&doc, cfg, 0, "", 0)
	driveFrameExt(&doc, cfg, KeyCode(':'), ":", ModShift)
	driveFrameExt(&doc, cfg, KeyW, "w", 0)
	driveFrameExt(&doc, cfg, KeyEnter, "", 0)
	if !saved {
		t.Fatal("save handler not called")
	}
}

func TestSpaceHandler(t *testing.T) {
	var doc widgets.TextDocument
	doc.SetText("hello\n")
	state := StateOf(&doc)
	state.Reset()
	ResetInputSession()
	cfg := DefaultConfig()
	called := ""
	cfg.Space = func(_ *State, key string) bool {
		called = key
		return true
	}
	driveFrameExt(&doc, cfg, 0, "", 0)
	driveFrameExt(&doc, cfg, 0, "", 0)
	driveFrameExt(&doc, cfg, KeySpace, " ", 0)
	driveFrameExt(&doc, cfg, KeyF, "f", 0)
	if called != "f" {
		t.Fatalf("space handler called with %q", called)
	}
	if state.Mode != ModeNormal {
		t.Fatalf("mode after space command = %v", state.Mode)
	}
}

func enterInsertAt(t *testing.T, doc *widgets.TextDocument, cfg Config, pos int) *State {
	t.Helper()
	st := StateOf(doc)
	st.Reset()
	sn := newSnapshot(doc)
	p := sn.pos(pos)
	st.SetSelection(p, p)
	ResetInputSession()
	driveFrameExt(doc, cfg, 0, "", 0)
	driveFrameExt(doc, cfg, 0, "", 0)
	driveFrameExt(doc, cfg, KeyI, "i", 0)
	if st.Mode != ModeInsert {
		t.Fatalf("not in insert mode: %v", st.Mode)
	}
	return st
}

func TestInsertKillToLineEnd(t *testing.T) {
	var doc widgets.TextDocument
	doc.SetText("hello world\n")
	cfg := DefaultConfig()
	enterInsertAt(t, &doc, cfg, 5)
	driveFrameExt(&doc, cfg, KeyK, "", ModCtrl)
	if got := doc.Text(); got != "hello\n" {
		t.Fatalf("ctrl-k = %q", got)
	}
}

func TestInsertKillToLineEndJoinsNextLine(t *testing.T) {
	var doc widgets.TextDocument
	doc.SetText("one\ntwo\n")
	cfg := DefaultConfig()
	st := enterInsertAt(t, &doc, cfg, 3) // on the newline
	_ = st
	driveFrameExt(&doc, cfg, KeyK, "", ModCtrl)
	if got := doc.Text(); got != "onetwo\n" {
		t.Fatalf("ctrl-k at EOL = %q", got)
	}
}

func TestInsertKillToLineStart(t *testing.T) {
	var doc widgets.TextDocument
	doc.SetText("hello world\n")
	cfg := DefaultConfig()
	enterInsertAt(t, &doc, cfg, 5)
	driveFrameExt(&doc, cfg, KeyU, "", ModCtrl)
	if got := doc.Text(); got != " world\n" {
		t.Fatalf("ctrl-u = %q", got)
	}
}

func TestInsertDeletePreviousWord(t *testing.T) {
	var doc widgets.TextDocument
	doc.SetText("hello world\n")
	cfg := DefaultConfig()
	enterInsertAt(t, &doc, cfg, 11)
	driveFrameExt(&doc, cfg, KeyW, "", ModCtrl)
	if got := doc.Text(); got != "hello \n" {
		t.Fatalf("ctrl-w = %q", got)
	}
}

func TestInsertDeleteNextWord(t *testing.T) {
	var doc widgets.TextDocument
	doc.SetText("hello world\n")
	cfg := DefaultConfig()
	enterInsertAt(t, &doc, cfg, 6)
	driveFrameExt(&doc, cfg, KeyD, "", ModAlt)
	if got := doc.Text(); got != "hello \n" {
		t.Fatalf("alt-d = %q", got)
	}
}

func TestInsertDeletePreviousChar(t *testing.T) {
	var doc widgets.TextDocument
	doc.SetText("hello\n")
	cfg := DefaultConfig()
	enterInsertAt(t, &doc, cfg, 5)
	driveFrameExt(&doc, cfg, KeyH, "", ModCtrl)
	if got := doc.Text(); got != "hell\n" {
		t.Fatalf("ctrl-h = %q", got)
	}
}

func TestInsertDeleteNextChar(t *testing.T) {
	var doc widgets.TextDocument
	doc.SetText("hello\n")
	cfg := DefaultConfig()
	enterInsertAt(t, &doc, cfg, 0)
	driveFrameExt(&doc, cfg, KeyD, "", ModCtrl)
	if got := doc.Text(); got != "ello\n" {
		t.Fatalf("ctrl-d = %q", got)
	}
}

func TestInsertCtrlJNewline(t *testing.T) {
	var doc widgets.TextDocument
	doc.SetText("ab\n")
	cfg := DefaultConfig()
	enterInsertAt(t, &doc, cfg, 1)
	driveFrameExt(&doc, cfg, KeyJ, "", ModCtrl)
	if got := doc.Text(); got != "a\nb\n" {
		t.Fatalf("ctrl-j = %q", got)
	}
}

func TestInsertCompletionReportsUnavailable(t *testing.T) {
	var doc widgets.TextDocument
	doc.SetText("hello\n")
	cfg := DefaultConfig()
	st := enterInsertAt(t, &doc, cfg, 5)
	driveFrameExt(&doc, cfg, KeyX, "", ModCtrl)
	if got := doc.Text(); got != "hello\n" {
		t.Fatalf("ctrl-x changed text: %q", got)
	}
	if st.Message() == "" {
		t.Fatal("ctrl-x did not report a message")
	}
}

func TestInsertStockEditingChords(t *testing.T) {
	cases := []struct {
		name string
		text string
		pos  int
		key  KeyCode
		mods Modifiers
		want string
	}{
		{"backspace", "hello\n", 5, KeyDeleteBackward, 0, "hell\n"},
		{"shift-backspace", "hello\n", 5, KeyDeleteBackward, ModShift, "hell\n"},
		{"alt-backspace", "hello world\n", 11, KeyDeleteBackward, ModAlt, "hello \n"},
		{"delete", "hello\n", 0, KeyDeleteForward, 0, "ello\n"},
		{"alt-delete", "hello world\n", 6, KeyDeleteForward, ModAlt, "hello \n"},
		{"enter", "ab\n", 1, KeyEnter, 0, "a\nb\n"},
		{"ctrl-h-as-backspace", "hello\n", 5, KeyDeleteBackward, ModCtrl, "hell\n"},
		{"ctrl-d-as-delete", "hello\n", 0, KeyDeleteForward, ModCtrl, "ello\n"},
		{"ctrl-j-as-enter", "ab\n", 1, KeyEnter, ModCtrl, "a\nb\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var doc widgets.TextDocument
			doc.SetText(tc.text)
			cfg := DefaultConfig()
			enterInsertAt(t, &doc, cfg, tc.pos)
			driveFrameExt(&doc, cfg, tc.key, "", tc.mods)
			if got := doc.Text(); got != tc.want {
				t.Fatalf("%s = %q, want %q", tc.name, got, tc.want)
			}
		})
	}
}

func TestInsertKillToLineStartJoinsPreviousLine(t *testing.T) {
	var doc widgets.TextDocument
	doc.SetText("one\ntwo\n")
	cfg := DefaultConfig()
	enterInsertAt(t, &doc, cfg, 4) // start of the second line
	driveFrameExt(&doc, cfg, KeyU, "", ModCtrl)
	if got := doc.Text(); got != "onetwo\n" {
		t.Fatalf("ctrl-u at line start = %q", got)
	}
}

func TestVerticalMoveRendersCaretOnNewline(t *testing.T) {
	var doc widgets.TextDocument
	doc.SetText("abcdef\nxy\nuvwxyz\n")
	cfg := DefaultConfig()
	st := StateOf(&doc)
	st.Reset()
	st.SetSelection(Position{Line: 0, Rune: 5}, Position{Line: 0, Rune: 6})
	ResetInputSession()
	driveFrameExt(&doc, cfg, 0, "", 0)
	driveFrameExt(&doc, cfg, 0, "", 0)
	driveFrameExt(&doc, cfg, KeyJ, "j", 0)

	// The logical selection is still the newline (as in Helix), but the
	// rendered caret must sit at the end of the target line, not on the next.
	cursor := st.Cursor(&doc)
	if cursor != (Position{Line: 1, Rune: 2}) {
		t.Fatalf("block cursor = %+v, want 1:2", cursor)
	}
	a, h := doc.Selection()
	if fromLinePos(a) != cursor || fromLinePos(h) != cursor {
		t.Fatalf("rendered selection = %+v..%+v, want caret at %+v", a, h, cursor)
	}
	if got := st.SelectedText(&doc); got != "\n" {
		t.Fatalf("j selection = %q, want newline", got)
	}
}

func TestEngineEditsReportChanged(t *testing.T) {
	var doc widgets.TextDocument
	doc.SetText("one two\n")
	cfg := DefaultConfig()
	st := StateOf(&doc)
	st.Reset()
	st.SetSelection(Position{}, Position{Rune: 1})
	ResetInputSession()
	driveFrameExt(&doc, cfg, 0, "", 0)
	driveFrameExt(&doc, cfg, 0, "", 0)

	motion := driveFrameExt(&doc, cfg, KeyW, "w", 0)
	if motion.Changed {
		t.Fatal("selection-only motion reported a document change")
	}
	edit := driveFrameExt(&doc, cfg, KeyD, "d", 0)
	if !edit.Changed {
		t.Fatal("engine delete did not report Changed")
	}
	if got := doc.Text(); got != "two\n" {
		t.Fatalf("after d = %q", got)
	}
	idle := driveFrameExt(&doc, cfg, 0, "", 0)
	if idle.Changed {
		t.Fatal("Changed leaked into the next frame")
	}
	undo := driveFrameExt(&doc, cfg, KeyU, "u", 0)
	if !undo.Changed {
		t.Fatal("engine undo did not report Changed")
	}
	if got := doc.Text(); got != "one two\n" {
		t.Fatalf("after undo = %q", got)
	}
}

func TestInsertTypingStillReportsChanged(t *testing.T) {
	var doc widgets.TextDocument
	doc.SetText("ab\n")
	cfg := DefaultConfig()
	st := StateOf(&doc)
	st.Reset()
	st.SetSelection(Position{}, Position{Rune: 1})
	ResetInputSession()
	driveFrameExt(&doc, cfg, 0, "", 0)
	driveFrameExt(&doc, cfg, 0, "", 0)
	driveFrameExt(&doc, cfg, KeyI, "i", 0)
	if out := driveFrameExt(&doc, cfg, KeyX, "X", 0); !out.Changed {
		t.Fatal("insert typing did not report Changed")
	}
	if got := doc.Text(); got != "Xab\n" {
		t.Fatalf("after insert = %q", got)
	}
}

func TestSyncSelectionAdoptsExternalEdit(t *testing.T) {
	var doc widgets.TextDocument
	doc.SetText("one two\n")
	st := StateOf(&doc)
	st.Reset()
	st.SetSelection(Position{}, Position{Rune: 1})
	st.pending = pendingFindChar
	st.count = 7

	doc.SetSelection(widgets.LinePos{Line: 0, Rune: 4}, widgets.LinePos{Line: 0, Rune: 7})
	doc.ReplaceSelection("X")
	if got := doc.Text(); got != "one X\n" {
		t.Fatalf("external edit = %q", got)
	}

	st.SyncSelection(&doc)
	a, h := doc.Selection()
	want := Selection{Anchor: fromLinePos(a), Head: fromLinePos(h)}
	if st.Sel != want {
		t.Fatalf("selection = %+v, want %+v", st.Sel, want)
	}
	if st.pending != pendingNone || st.count != 0 {
		t.Fatalf("pending state not cleared: %v %d", st.pending, st.count)
	}
}

func TestStateOfAdoptsDocumentSelection(t *testing.T) {
	var doc widgets.TextDocument
	Forget(&doc)
	doc.SetText("one\ntwo\n")
	doc.SetSelection(widgets.LinePos{Line: 1, Rune: 1}, widgets.LinePos{Line: 1, Rune: 2})
	st := StateOf(&doc)
	if got, want := st.Sel, (Selection{Anchor: Position{Line: 1, Rune: 1}, Head: Position{Line: 1, Rune: 2}}); got != want {
		t.Fatalf("initial selection = %+v, want %+v", got, want)
	}
}

func TestInsertNavigationOverridesExitPosition(t *testing.T) {
	var doc widgets.TextDocument
	doc.SetText("abcdef\nghijkl\n")
	cfg := DefaultConfig()
	st := StateOf(&doc)
	st.Reset()
	st.SetSelection(Position{}, Position{Rune: 1})
	ResetInputSession()
	driveFrameExt(&doc, cfg, 0, "", 0)
	driveFrameExt(&doc, cfg, 0, "", 0)
	driveFrameExt(&doc, cfg, KeyI, "i", 0)
	driveFrameExt(&doc, cfg, KeyDown, "", 0)
	driveFrameExt(&doc, cfg, KeyEscape, "", 0)

	if cursor := st.Cursor(&doc); cursor != (Position{Line: 1, Rune: 0}) {
		t.Fatalf("exit cursor = %+v, want 1:0", cursor)
	}
	if got := st.SelectedText(&doc); got != "g" {
		t.Fatalf("exit selection = %q, want g", got)
	}
}

func TestAppendNavigationOverridesExitPosition(t *testing.T) {
	var doc widgets.TextDocument
	doc.SetText("abcdef\nghijkl\n")
	cfg := DefaultConfig()
	st := StateOf(&doc)
	st.Reset()
	st.SetSelection(Position{}, Position{Rune: 1})
	ResetInputSession()
	driveFrameExt(&doc, cfg, 0, "", 0)
	driveFrameExt(&doc, cfg, 0, "", 0)
	driveFrameExt(&doc, cfg, KeyA, "a", 0)
	driveFrameExt(&doc, cfg, KeyDown, "", 0)
	driveFrameExt(&doc, cfg, KeyEscape, "", 0)

	if cursor := st.Cursor(&doc); cursor != (Position{Line: 1, Rune: 1}) {
		t.Fatalf("append exit cursor = %+v, want 1:1", cursor)
	}
	if got := st.SelectedText(&doc); got != "h" {
		t.Fatalf("append exit selection = %q, want h", got)
	}
}

func TestInsertTypingThenArrowExitsAtMovedCaret(t *testing.T) {
	var doc widgets.TextDocument
	doc.SetText("abcdef\n")
	cfg := DefaultConfig()
	st := StateOf(&doc)
	st.Reset()
	st.SetSelection(Position{}, Position{Rune: 1})
	ResetInputSession()
	driveFrameExt(&doc, cfg, 0, "", 0)
	driveFrameExt(&doc, cfg, 0, "", 0)
	driveFrameExt(&doc, cfg, KeyI, "i", 0)
	driveFrameExt(&doc, cfg, KeyX, "X", 0)
	driveFrameExt(&doc, cfg, KeyRight, "", 0)
	driveFrameExt(&doc, cfg, KeyEscape, "", 0)

	if got := doc.Text(); got != "Xabcdef\n" {
		t.Fatalf("text = %q", got)
	}
	if cursor := st.Cursor(&doc); cursor != (Position{Line: 0, Rune: 2}) {
		t.Fatalf("exit cursor = %+v, want 0:2", cursor)
	}
	if got := st.SelectedText(&doc); got != "b" {
		t.Fatalf("exit selection = %q, want b", got)
	}
}

func TestAppendTypingWithoutNavigationKeepsSelection(t *testing.T) {
	var doc widgets.TextDocument
	doc.SetText("abcdef\n")
	cfg := DefaultConfig()
	st := StateOf(&doc)
	st.Reset()
	st.SetSelection(Position{}, Position{Rune: 1})
	ResetInputSession()
	driveFrameExt(&doc, cfg, 0, "", 0)
	driveFrameExt(&doc, cfg, 0, "", 0)
	driveFrameExt(&doc, cfg, KeyA, "a", 0)
	driveFrameExt(&doc, cfg, KeyX, "X", 0)
	driveFrameExt(&doc, cfg, KeyEscape, "", 0)

	if got := doc.Text(); got != "aXbcdef\n" {
		t.Fatalf("text = %q", got)
	}
	if got := st.SelectedText(&doc); got != "aX" {
		t.Fatalf("append exit selection = %q, want aX", got)
	}
	if cursor := st.Cursor(&doc); cursor != (Position{Line: 0, Rune: 1}) {
		t.Fatalf("append exit cursor = %+v, want 0:1", cursor)
	}
}

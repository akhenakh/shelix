package shelix

import (
	"strings"
	"testing"

	. "go.hasen.dev/shirei"
	"go.hasen.dev/shirei/widgets"
)

func testState(text string) (*widgets.TextDocument, *State) {
	var doc widgets.TextDocument
	doc.SetText(text)
	st := &State{}
	st.initKeys()
	st.Registers = make(map[rune]string)
	doc.SetSelection(widgets.LinePos{}, widgets.LinePos{})
	st.Sel = Selection{Anchor: Position{}, Head: Position{Rune: 1}}
	return &doc, st
}

func selected(doc *widgets.TextDocument, st *State) string {
	return st.SelectedText(doc)
}

func press(st *State, doc *widgets.TextDocument, strokes ...string) {
	for _, stroke := range strokes {
		st.dispatch(doc, stroke)
	}
}

func cursor(st *State, doc *widgets.TextDocument) Position {
	sn := newSnapshot(doc)
	return sn.pos(sn.cursorFlat(st.Sel))
}

func TestWordMotionsSelectTraversedText(t *testing.T) {
	doc, st := testState("Basic forward motion stops")
	press(st, doc, "w")
	if got := selected(doc, st); got != "Basic " {
		t.Fatalf("w selection = %q, want %q", got, "Basic ")
	}
	press(st, doc, "w")
	if got := selected(doc, st); got != "forward " {
		t.Fatalf("second w selection = %q, want %q", got, "forward ")
	}
	press(st, doc, "b")
	if got := selected(doc, st); got != "forward " {
		t.Fatalf("b selection = %q, want %q", got, "forward ")
	}
}

func TestWordEnd(t *testing.T) {
	doc, st := testState("Basic forward motion")
	press(st, doc, "e")
	if got := selected(doc, st); got != "Basic" {
		t.Fatalf("e selection = %q, want %q", got, "Basic")
	}
	press(st, doc, "w")
	if got := selected(doc, st); got != "c " {
		t.Fatalf("w after e selection = %q, want %q", got, "c ")
	}
}

func TestHorizontalMovesCrossLines(t *testing.T) {
	doc, st := testState("ab\ncd")
	st.Sel = Selection{Anchor: Position{Line: 0, Rune: 1}, Head: Position{Line: 0, Rune: 2}}
	press(st, doc, "l")
	if got := selected(doc, st); got != "\n" {
		t.Fatalf("l at EOL selection = %q, want newline", got)
	}
	press(st, doc, "l")
	if got := selected(doc, st); got != "c" {
		t.Fatalf("l across line selection = %q, want %q", got, "c")
	}
	press(st, doc, "h", "h")
	if got := selected(doc, st); got != "b" {
		t.Fatalf("h back selection = %q, want %q", got, "b")
	}
}

func TestMultiLineSelectionAndDelete(t *testing.T) {
	doc, st := testState("first\nsecond\nthird")
	press(st, doc, "x")
	if got := selected(doc, st); got != "first\n" {
		t.Fatalf("x = %q", got)
	}
	press(st, doc, "x")
	if got := selected(doc, st); got != "first\nsecond\n" {
		t.Fatalf("second x = %q", got)
	}
	press(st, doc, "d")
	if got := doc.Text(); got != "third" {
		t.Fatalf("after delete = %q", got)
	}
}

func TestInsertEscapeLeavesCursorAtInsertionPoint(t *testing.T) {
	doc, st := testState("abc")
	st.Sel = Selection{Anchor: Position{}, Head: Position{Rune: 1}}
	press(st, doc, "i")
	if st.Mode != ModeInsert {
		t.Fatal("not in insert mode")
	}
	doc.ReplaceSelection("XY")
	cursor, _ := doc.Selection()
	st.Sel = Selection{Anchor: fromLinePos(cursor), Head: fromLinePos(cursor)}
	st.insertPending = "XY"
	st.leaveInsert(doc)
	if st.Mode != ModeNormal {
		t.Fatal("not back in normal mode")
	}
	if got := selected(doc, st); got != "a" {
		t.Fatalf("selection after escape = %q, want a", got)
	}
	press(st, doc, "u")
	if got := doc.Text(); got != "abc" {
		t.Fatalf("undo = %q", got)
	}
}

func TestDeleteAndPaste(t *testing.T) {
	doc, st := testState("one two")
	press(st, doc, "w", "d")
	if got := doc.Text(); got != "two" {
		t.Fatalf("after w d = %q", got)
	}
	press(st, doc, "p")
	if got := doc.Text(); got != "tone wo" {
		t.Fatalf("after p = %q", got)
	}
}

func TestSearch(t *testing.T) {
	doc, st := testState("alpha beta gamma beta")
	st.SearchPattern = "beta"
	st.search(doc, "beta", true)
	if got := selected(doc, st); got != "beta" {
		t.Fatalf("first search = %q", got)
	}
	st.searchNext(doc, false)
	if got := selected(doc, st); got != "beta" {
		t.Fatalf("second search = %q", got)
	}
	sn := newSnapshot(doc)
	if from, _ := sn.selRange(st.Sel); from < 15 {
		t.Fatalf("second search did not advance: %d", from)
	}
	st.searchNext(doc, false) // wraps
	sn = newSnapshot(doc)
	if from, _ := sn.selRange(st.Sel); from != 6 {
		t.Fatalf("search did not wrap: %d", from)
	}
}

func TestSurroundAndTextObject(t *testing.T) {
	doc, st := testState("hello world")
	press(st, doc, "e") // "hello"
	press(st, doc, "m", "s", "(")
	if got := doc.Text(); got != "(hello) world" {
		t.Fatalf("surround = %q", got)
	}
}

func TestCaseAndIndent(t *testing.T) {
	doc, st := testState("hello\nworld")
	press(st, doc, "x", "~")
	if got := doc.Text(); got != "HELLO\nworld" {
		t.Fatalf("case = %q", got)
	}
	press(st, doc, "x", ">")
	if got := doc.Text(); got != "\tHELLO\n\tworld" {
		t.Fatalf("indent = %q", got)
	}
	press(st, doc, "<")
	if got := doc.Text(); got != "HELLO\nworld" {
		t.Fatalf("unindent = %q", got)
	}
}

func TestGotoAndCounts(t *testing.T) {
	doc, st := testState("one\ntwo\nthree\nfour")
	press(st, doc, "3", "G")
	if p := cursor(st, doc); p.Line != 2 {
		t.Fatalf("3G line = %d, want 2", p.Line)
	}
	press(st, doc, "g", "g")
	if p := cursor(st, doc); p.Line != 0 || p.Rune != 0 {
		t.Fatalf("gg = %+v", p)
	}
	press(st, doc, "2", "j")
	if p := cursor(st, doc); p.Line != 2 {
		t.Fatalf("2j line = %d", p.Line)
	}
}

func TestStrokeForUsesLayoutText(t *testing.T) {
	input := &FrameInputData{Key: KeyQ, Text: "a"}
	if got, ok := strokeFor(input, 0); !ok || got != "a" {
		t.Fatalf("stroke = %q %v", got, ok)
	}
	input = &FrameInputData{Key: KeyA, Text: ""}
	if got, _ := strokeFor(input, ModCtrl); got != "C-a" {
		t.Fatalf("ctrl-a = %q", got)
	}
	input = &FrameInputData{Key: ';', Text: ":"}
	if got, _ := strokeFor(input, ModShift); got != ":" {
		t.Fatalf("shift-; = %q", got)
	}
	input = &FrameInputData{Key: KeySpace, Text: " "}
	if got, _ := strokeFor(input, 0); got != "space" {
		t.Fatalf("space = %q", got)
	}
	input = &FrameInputData{Key: KeyC, Text: ""}
	if got, _ := strokeFor(input, ModAlt|ModShift); got != "A-C" {
		t.Fatalf("alt-shift-c = %q", got)
	}
	input = &FrameInputData{Key: ';', Text: ""}
	if got, _ := strokeFor(input, ModAlt|ModShift); got != "A-:" {
		t.Fatalf("alt-shift-; = %q", got)
	}
}

func TestBindOverridesCommand(t *testing.T) {
	doc, st := testState("abc")
	called := false
	st.BindFunc(ModeNormal, "z", func(*State, *widgets.TextDocument) {
		called = true
	})
	press(st, doc, "z")
	if !called {
		t.Fatal("custom binding not called")
	}
}

func TestNormalizeStroke(t *testing.T) {
	cases := map[string]string{
		"Ctrl-w":  "C-w",
		"Alt-;":   "A-;",
		"Shift-G": "S-G",
		"Esc":     "esc",
		"Space":   "space",
		"A--":     "A--",
	}
	for in, want := range cases {
		if got := normalizeStroke(in); got != want {
			t.Errorf("normalizeStroke(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestJoinAndTrim(t *testing.T) {
	doc, st := testState("  a  \n  b  ")
	press(st, doc, "%", "_")
	if got := strings.TrimSpace(doc.Text()); got != "a  \n  b" {
		t.Fatalf("trim = %q", got)
	}
}

func TestFindCharMotions(t *testing.T) {
	doc, st := testState("Basic forward motion")
	press(st, doc, "f", "o")
	if got := selected(doc, st); got != "Basic fo" {
		t.Fatalf("f o = %q", got)
	}
	doc, st = testState("Basic forward motion")
	press(st, doc, "t", "o")
	if got := selected(doc, st); got != "Basic f" {
		t.Fatalf("t o = %q", got)
	}
	doc, st = testState("Basic forward motion")
	st.Sel = Selection{Anchor: Position{Rune: 8}, Head: Position{Rune: 9}}
	press(st, doc, "F", "o")
	if got := selected(doc, st); got != "or" {
		t.Fatalf("F o = %q", got)
	}
	doc, st = testState("Basic forward motion")
	st.Sel = Selection{Anchor: Position{Rune: 8}, Head: Position{Rune: 9}}
	press(st, doc, "T", "o")
	if got := selected(doc, st); got != "r" {
		t.Fatalf("T o = %q", got)
	}
}

func TestChangeSelection(t *testing.T) {
	doc, st := testState("one two")
	press(st, doc, "w", "c")
	if st.Mode != ModeInsert {
		t.Fatalf("mode = %v", st.Mode)
	}
	doc.ReplaceSelection("X")
	press(st, doc, "esc")
	if got := doc.Text(); got != "Xtwo" {
		t.Fatalf("change = %q", got)
	}
}

func TestYankPasteRegister(t *testing.T) {
	doc, st := testState("one two")
	press(st, doc, "w", "\"", "a", "y")
	if st.Registers['a'] != "one " {
		t.Fatalf("register a = %q", st.Registers['a'])
	}
	press(st, doc, "P")
	if got := doc.Text(); got != "one one two" {
		t.Fatalf("P = %q", got)
	}
}

func TestTextObjectBrackets(t *testing.T) {
	doc, st := testState("call(inner, more) done")
	st.Sel = Selection{Anchor: Position{Rune: 8}, Head: Position{Rune: 9}}
	press(st, doc, "m", "i", "(")
	if got := selected(doc, st); got != "inner, more" {
		t.Fatalf("mi( = %q", got)
	}
	press(st, doc, "m", "a", "(")
	if got := selected(doc, st); got != "(inner, more)" {
		t.Fatalf("ma( = %q", got)
	}
}

func TestReadOnlyBlocksEdits(t *testing.T) {
	doc, st := testState("abc")
	st.cfg = DefaultConfig()
	st.cfg.ReadOnly = true
	press(st, doc, "i")
	if st.Mode != ModeNormal {
		t.Fatalf("read-only entered insert mode")
	}
	press(st, doc, "x", "d")
	if got := doc.Text(); got != "abc" {
		t.Fatalf("read-only modified document: %q", got)
	}
}

func TestSelectModeGotoExtends(t *testing.T) {
	doc, st := testState("Basic forward")
	press(st, doc, "v", "g", "l")
	if got := selected(doc, st); got != "Basic forward" {
		t.Fatalf("vgl = %q, want the whole line", got)
	}
	if st.Mode != ModeSelect {
		t.Fatalf("mode = %v, want select", st.Mode)
	}
}

func TestOpenBelowAndRepeatInsert(t *testing.T) {
	doc, st := testState("abc")
	press(st, doc, "o")
	if st.Mode != ModeInsert {
		t.Fatalf("o mode = %v", st.Mode)
	}
	doc.ReplaceSelection("xy")
	st.insertPending = "xy"
	press(st, doc, "esc")
	if got := doc.Text(); got != "abc\nxy" {
		t.Fatalf("o text = %q", got)
	}
	if st.Mode != ModeNormal {
		t.Fatalf("mode = %v", st.Mode)
	}
	press(st, doc, "gg", ".")
	if got := doc.Text(); got != "abc\nxy\nxy" {
		t.Fatalf("repeat insert = %q", got)
	}
}

func TestUnimpairedParagraph(t *testing.T) {
	doc, st := testState("one\ntwo\n\nthree\nfour\n")
	press(st, doc, "]", "p")
	sn := newSnapshot(doc)
	if got := sn.cursorFlat(st.Sel); got != 9 {
		t.Fatalf("]p = %d, want 9 (start of three)", got)
	}
	press(st, doc, "[", "p")
	sn = newSnapshot(doc)
	if got := sn.cursorFlat(st.Sel); got != 0 {
		t.Fatalf("[p = %d, want 0", got)
	}
}

func TestViewModeReturnsToNormal(t *testing.T) {
	doc, st := testState("one\ntwo")
	press(st, doc, "z", "z")
	if st.Mode != ModeNormal {
		t.Fatalf("mode = %v", st.Mode)
	}
	if st.scrollRequest == nil {
		t.Fatal("align view request missing")
	}
}

func TestCountsAndInitialSelection(t *testing.T) {
	doc, st := testState("one two three four")
	press(st, doc, "2", "w")
	if got := selected(doc, st); got != "one two " {
		t.Fatalf("2w = %q", got)
	}
	press(st, doc, "3", "l")
	sn := newSnapshot(doc)
	if got := sn.cursorFlat(st.Sel); got != 10 {
		t.Fatalf("3l cursor = %d", got)
	}
}

func TestInitialNormalSelectionIsOneChar(t *testing.T) {
	var doc widgets.TextDocument
	doc.SetText("abc\n")
	st := StateOf(&doc)
	st.Reset()
	ResetInputSession()
	driveFrame(&doc, 0, "", 0)
	driveFrame(&doc, 0, "", 0)
	if got := st.SelectedText(&doc); got != "a" {
		t.Fatalf("initial selection = %q, want a", got)
	}
}

func TestInsertRegister(t *testing.T) {
	doc, st := testState("word")
	st.Registers['a'] = "XY"
	press(st, doc, "i")
	if st.Mode != ModeInsert {
		t.Fatal("not insert")
	}
	st.consumeInsertRegister(doc, "a")
	press(st, doc, "esc")
	if got := doc.Text(); got != "XYword" {
		t.Fatalf("insert register = %q", got)
	}
}

func TestAllDefaultBindingsSmoke(t *testing.T) {
	hostCommands := map[Command]bool{
		CmdYankToClipboard:      true,
		CmdYankMainToClipboard:  true,
		CmdPasteClipboardAfter:  true,
		CmdPasteClipboardBefore: true,
		CmdReplaceClipboard:     true,
	}
	texts := []string{"", "a\nb c\n", "héllo 世界\n[x]\n"}
	for mode, table := range defaultKeymaps() {
		for stroke, cmd := range table {
			if hostCommands[cmd] {
				continue
			}
			for _, text := range texts {
				doc, st := testState(text)
				st.Mode = mode
				st.dispatch(doc, stroke)
				st.dispatch(doc, "esc")
			}
		}
	}
}

func TestUndoRedo(t *testing.T) {
	doc, st := testState("one two")
	press(st, doc, "w", "d")
	if got := doc.Text(); got != "two" {
		t.Fatalf("after d = %q", got)
	}
	press(st, doc, "u")
	if got := doc.Text(); got != "one two" {
		t.Fatalf("after u = %q", got)
	}
	press(st, doc, "U")
	if got := doc.Text(); got != "two" {
		t.Fatalf("after U = %q", got)
	}
	press(st, doc, "u", "u")
	if got := doc.Text(); got != "one two" {
		t.Fatalf("after uu = %q", got)
	}
}

func TestSelectModeExtendsBothDirections(t *testing.T) {
	doc, st := testState("Basic forward")
	st.Sel = Selection{Anchor: Position{Rune: 5}, Head: Position{Rune: 6}}
	press(st, doc, "v", "h")
	if got := selected(doc, st); got != "c " {
		t.Fatalf("v h from space = %q, want %q", got, "c ")
	}
	doc, st = testState("Basic forward")
	press(st, doc, "v", "l")
	if got := selected(doc, st); got != "Ba" {
		t.Fatalf("v l = %q, want Ba", got)
	}
	press(st, doc, "h")
	if got := selected(doc, st); got != "B" {
		t.Fatalf("v l h = %q, want B", got)
	}
}

func TestSelectModeWordBackwards(t *testing.T) {
	doc, st := testState("Basic forward")
	press(st, doc, "l", "l", "l", "l", "l", "v")
	if got := selected(doc, st); got != " " {
		t.Fatalf("point = %q", got)
	}
	press(st, doc, "b")
	if got := selected(doc, st); got != "Basic " {
		t.Fatalf("v b = %q, want %q", got, "Basic ")
	}
}

func TestJoinLines(t *testing.T) {
	doc, st := testState("one\ntwo\nthree\n")
	press(st, doc, "J")
	if got := doc.Text(); got != "one two\nthree\n" {
		t.Fatalf("J = %q", got)
	}
	doc, st = testState("one\ntwo\nthree\n")
	press(st, doc, "A-J")
	if got := doc.Text(); got != "one two\nthree\n" {
		t.Fatalf("A-J = %q", got)
	}
	if got := selected(doc, st); got != " " {
		t.Fatalf("A-J selection = %q, want space", got)
	}
}

func TestIncrementUnderCursor(t *testing.T) {
	doc, st := testState("value 12 next 34")
	st.Sel = Selection{Anchor: Position{Rune: 14}, Head: Position{Rune: 15}}
	press(st, doc, "C-a")
	if got := doc.Text(); got != "value 12 next 35" {
		t.Fatalf("increment = %q", got)
	}
}

func TestSurroundDeleteAndReplace(t *testing.T) {
	doc, st := testState("call(inner) done")
	st.Sel = Selection{Anchor: Position{Rune: 8}, Head: Position{Rune: 9}}
	press(st, doc, "m", "i", "(") // inside
	press(st, doc, "m", "r", "(", "[")
	if got := doc.Text(); got != "call[inner] done" {
		t.Fatalf("surround replace = %q", got)
	}
	press(st, doc, "m", "d", "[")
	if got := doc.Text(); got != "callinner done" {
		t.Fatalf("surround delete = %q", got)
	}
}

func TestLinewiseYankPaste(t *testing.T) {
	doc, st := testState("one\ntwo\nthree\n")
	press(st, doc, "x", "y") // yank line one
	if !st.linewiseRegisters[0] {
		t.Fatal("register is not linewise")
	}
	press(st, doc, "j") // line two
	press(st, doc, "p")
	if got := doc.Text(); got != "one\ntwo\none\nthree\n" {
		t.Fatalf("linewise p = %q", got)
	}
	doc, st = testState("one\ntwo\nthree\n")
	press(st, doc, "x", "y", "j", "P")
	if got := doc.Text(); got != "one\none\ntwo\nthree\n" {
		t.Fatalf("linewise P = %q", got)
	}
}

func TestCountedLineSelectAndPaste(t *testing.T) {
	doc, st := testState("one\ntwo\nthree\nfour\n")
	press(st, doc, "3", "x")
	if got := selected(doc, st); got != "one\ntwo\nthree\n" {
		t.Fatalf("3x = %q", got)
	}
	doc, st = testState("ab")
	press(st, doc, "x", "y", "j", "2", "p")
	if got := doc.Text(); got != "ab\nab\nab\n" {
		t.Fatalf("2p = %q", got)
	}
}

func TestToggleComments(t *testing.T) {
	doc, st := testState("hello\nworld\n")
	press(st, doc, "x", "x", "C-c")
	if got := doc.Text(); got != "// hello\n// world\n" {
		t.Fatalf("comment = %q", got)
	}
	press(st, doc, "C-c")
	if got := doc.Text(); got != "hello\nworld\n" {
		t.Fatalf("uncomment = %q", got)
	}
}

func TestCommandLineGotoLine(t *testing.T) {
	doc, st := testState("1\n2\n3\n4\n5\n6\n7\n8\n9\n10\n11\n12\n")
	st.runCommand(doc, "11")
	sn := newSnapshot(doc)
	if got := sn.pos(sn.cursorFlat(st.Sel)).Line; got != 10 {
		t.Fatalf(":11 landed on line index %d, want 10", got)
	}
	if st.Mode != ModeNormal {
		t.Fatalf(":11 changed mode to %v", st.Mode)
	}
}

func TestMatchBracketsMovesToPair(t *testing.T) {
	doc, st := testState("( hi )")
	press(st, doc, "m", "m")
	if got := selected(doc, st); got != ")" {
		t.Fatalf("mm on ( = %q, want )", got)
	}
	press(st, doc, "m", "m")
	if got := selected(doc, st); got != "(" {
		t.Fatalf("mm on ) = %q, want (", got)
	}
}

func TestMatchBracketsRequiresBracketUnderCursor(t *testing.T) {
	doc, st := testState("( hi )")
	st.Sel = Selection{Anchor: Position{Rune: 2}, Head: Position{Rune: 3}}
	press(st, doc, "m", "m")
	if got := selected(doc, st); got != "h" {
		t.Fatalf("mm away from bracket = %q, want unchanged h", got)
	}
}

func TestMatchBracketsNested(t *testing.T) {
	doc, st := testState("f(a[b]c)")
	st.Sel = Selection{Anchor: Position{Rune: 1}, Head: Position{Rune: 2}}
	press(st, doc, "m", "m")
	if got := selected(doc, st); got != ")" {
		t.Fatalf("nested mm = %q, want )", got)
	}
	press(st, doc, "m", "m")
	if got := selected(doc, st); got != "(" {
		t.Fatalf("nested mm back = %q, want (", got)
	}
}

func TestMatchBracketsExtendsInSelectMode(t *testing.T) {
	doc, st := testState("( hi )")
	press(st, doc, "v", "m", "m")
	if got := selected(doc, st); got != "( hi )" {
		t.Fatalf("select mm = %q, want ( hi )", got)
	}
	if st.Mode != ModeSelect {
		t.Fatalf("mode = %v, want select", st.Mode)
	}
}

func TestCursorPositions(t *testing.T) {
	var doc widgets.TextDocument
	doc.SetText("abcdef\nxy\nuvwxyz\n")
	cases := []struct {
		name string
		sel  Selection
		want Position
	}{
		{"forward one", Selection{Anchor: Position{Line: 0, Rune: 2}, Head: Position{Line: 0, Rune: 3}}, Position{Line: 0, Rune: 2}},
		{"backward one", Selection{Anchor: Position{Line: 0, Rune: 3}, Head: Position{Line: 0, Rune: 2}}, Position{Line: 0, Rune: 2}},
		{"multi", Selection{Anchor: Position{Line: 0, Rune: 1}, Head: Position{Line: 0, Rune: 4}}, Position{Line: 0, Rune: 3}},
		{"newline forward", Selection{Anchor: Position{Line: 0, Rune: 6}, Head: Position{Line: 1, Rune: 0}}, Position{Line: 0, Rune: 6}},
		{"newline backward", Selection{Anchor: Position{Line: 1, Rune: 0}, Head: Position{Line: 0, Rune: 6}}, Position{Line: 0, Rune: 6}},
		{"point", Selection{Anchor: Position{Line: 1, Rune: 1}, Head: Position{Line: 1, Rune: 1}}, Position{Line: 1, Rune: 1}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			st := &State{Sel: tc.sel}
			if got := st.Cursor(&doc); got != tc.want {
				t.Fatalf("Cursor = %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestDisplaySelectionCollapsesOneChar(t *testing.T) {
	var doc widgets.TextDocument
	doc.SetText("abcdef\nxy\n")
	one := &State{Sel: Selection{
		Anchor: Position{Line: 0, Rune: 5},
		Head:   Position{Line: 0, Rune: 6},
	}}
	a, h := one.displaySelection(&doc)
	if a != (Position{Line: 0, Rune: 5}) || h != a {
		t.Fatalf("one-char display = %+v..%+v", a, h)
	}

	newline := &State{Sel: Selection{
		Anchor: Position{Line: 0, Rune: 6},
		Head:   Position{Line: 1, Rune: 0},
	}}
	a, h = newline.displaySelection(&doc)
	if a != (Position{Line: 0, Rune: 6}) || h != a {
		t.Fatalf("newline display = %+v..%+v", a, h)
	}

	multi := &State{Sel: Selection{
		Anchor: Position{Line: 0, Rune: 1},
		Head:   Position{Line: 0, Rune: 4},
	}}
	a, h = multi.displaySelection(&doc)
	if a != multi.Sel.Anchor || h != multi.Sel.Head {
		t.Fatalf("multi display = %+v..%+v", a, h)
	}
}

func TestSelectedTextLeavesDocumentSelection(t *testing.T) {
	var doc widgets.TextDocument
	doc.SetText("one two\n")
	doc.SetSelection(widgets.LinePos{Line: 0, Rune: 0}, widgets.LinePos{Line: 0, Rune: 0})
	st := &State{Sel: Selection{
		Anchor: Position{Line: 0, Rune: 0},
		Head:   Position{Line: 0, Rune: 4},
	}}
	if got := st.SelectedText(&doc); got != "one " {
		t.Fatalf("SelectedText = %q", got)
	}
	a, h := doc.Selection()
	if a != (widgets.LinePos{Line: 0, Rune: 0}) || h != a {
		t.Fatalf("document selection changed to %+v..%+v", a, h)
	}
}

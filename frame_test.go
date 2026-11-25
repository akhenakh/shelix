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
	if got := state.SelectedText(&doc); got != "X" {
		t.Fatalf("selection after escape = %q, want X", got)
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

func driveFrameExt(doc *widgets.TextDocument, cfg Config, key KeyCode, text string, mods Modifiers) {
	GetHost().WindowSize = Vec2{800, 600}
	GetHost().WindowScale = 1
	in := GetInputState()
	in.Modifiers = mods
	in.MousePoint = Vec2{-1000, -1000}
	fi := GetFrameInput()
	*fi = FrameInputData{Key: key, Text: text}
	RunFrameFn(func() {
		Container(Attrs(Viewport), func() {
			TextEditorExt(doc, cfg)
		})
	})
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

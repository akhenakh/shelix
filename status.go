package shelix

import (
	"fmt"

	. "go.hasen.dev/shirei"
	"go.hasen.dev/shirei/widgets"
)

func (s *State) statusView(doc *widgets.TextDocument, cfg Config) {
	Container(Attrs(Row, CrossMid, Pad2(3, 8), Gap(10), widgets.UseSurface(widgets.SurfaceToolbar), NoAnimate), func() {
		Label(s.modeLabel(), FontSize(11), Fonts(Monospace...))
		p := s.Cursor(doc)
		line, col := p.Line+1, p.Rune+1
		Label(fmt.Sprintf("%d:%d", line, col), FontSize(11), Fonts(Monospace...))
		if s.count > 0 {
			Label(fmt.Sprintf("%d", s.count), FontSize(11), Fonts(Monospace...))
		}
		if s.pending != pendingNone {
			Label("…", FontSize(11), Fonts(Monospace...))
		}
		Element(Attrs(Grow(1)))
		if s.prompt.kind != promptNone {
			Label(s.promptDisplay(), FontSize(11), Fonts(Monospace...))
		} else if s.message != "" {
			Label(s.message, FontSize(11))
		}
	})
}

func (s *State) modeLabel() string {
	label := s.Mode.Label()
	switch s.Mode {
	case ModeInsert:
		return label
	case ModeSelect:
		return label
	}
	if s.prompt.kind != promptNone {
		return "PROMPT"
	}
	return label
}

func (s *State) promptDisplay() string {
	p := s.prompt
	text := p.string()
	runes := []rune(text)
	at := min(max(0, p.cursor), len(runes))
	visible := string(runes[:at]) + "|" + string(runes[at:])
	switch p.kind {
	case promptSearchForward:
		return "/" + visible
	case promptSearchBackward:
		return "?" + visible
	case promptCommand:
		return ":" + visible
	case promptSelectRegex:
		return "s/" + visible
	case promptKeepRegex:
		return "K/" + visible
	case promptRemoveRegex:
		return "A-K/" + visible
	}
	return visible
}

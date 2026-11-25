# shelix

Helix-style modal editing for [Shirei](https://judi.systems/shirei/) text views.

Shirei ships a capable `widgets.TextEditor` with modeless keys. `shelix` wraps
that editor and keeps a Helix `Mode` and selection next to your
`widgets.TextDocument`, so selecting, yanking, searching and minor modes behave
like [Helix](https://docs.helix-editor.com/keymap.html) without giving up
Shirei's rendering, mouse selection, IME and undo machinery.

![shelix test app](docs/screenshot.png)

```go
package main

import (
	"github.com/akhenakh/shelix"
	app "go.hasen.dev/shirei/app"
	. "go.hasen.dev/shirei"
	"go.hasen.dev/shirei/widgets"
)

var document widgets.TextDocument

func root() {
	shelix.TextEditor(&document)
}

func main() {
	document.SetText("hello\n") // load once, outside the frame function
	shelix.StateOf(&document).Reset()
	app.SetupWindow("shelix", 900, 700)
	app.Run(root)
}
```

## What is implemented

- Normal, select, insert, goto, match, view, window, space and unimpaired modes.
- Counts (`3w`, `2j`, `5G`), registers (`"ay`, `"ap`), yank/delete/change/paste.
- `h j k l`, arrows, `w b e`, `W B E`, `0`, `gh gl gs gg ge`, `G` and `g|`
  (with a count), `f F t T` and `Alt-.`, page and half-page movement.
- `i a I A o O`, `r R`, case switching (`~`, the backtick key, `Alt-backtick`),
  `.` repeat insert.
- Insert-mode editing: `Ctrl-k`/`Ctrl-u` line kills, `Ctrl-w`/`Alt-Backspace`
  and `Alt-d`/`Alt-Delete` word kills, `Ctrl-h`/`Ctrl-d` character deletes,
  `Ctrl-j` newline, `Ctrl-r` register insertion, `Ctrl-s` undo checkpoint.
- `x X Alt-x`, `%`, `;`, `Alt-;`, `v`, line joining, trimming and indentation.
- `d c y p P`, `>` `<`, `J Alt-J`, `Ctrl-a`/`Ctrl-x` increment.
- `/ ? n N *`, `s`, `S`, `K Alt-K`.
- `m` surrounds and text objects (`ms`, `mr`, `md`, `miw`, `maw`, `mip`,
  `mi(`, `mi"`, bracket matching).
- Comment toggling (`Ctrl-c`), with an app callback for language-specific rules.
- Linewise yank/paste, clipboard yank/paste through Shirei (`Space y`,
  `Space p`), `:<line>` jumps, and `:` commands including `:w`, `:q`, `:q!`,
  `:wq` and `:x` with app-provided handlers.

Insert mode typing, IME, paste, arrows, Backspace/Delete and Enter are
delegated to Shirei's `widgets.TextEditor` for correct undo grouping and IME
handling. shelix maps the remaining Helix insert chords: `Ctrl-k` and `Ctrl-u`
line kills, `Ctrl-w`/`Alt-Backspace` and `Alt-d`/`Alt-Delete` word kills,
`Ctrl-h` and `Ctrl-d` character deletes, `Ctrl-j` newline, `Ctrl-r` register
insertion and `Ctrl-s` undo checkpoint. `Ctrl-x` reports that completion is
unavailable. Custom bindings for insert mode do not apply.

Not implemented, because the single-selection `widgets.TextDocument` and a
plain-text editor cannot express them:

- Multiple cursors and selection splitting/merging/rotation (see
  [Multiple cursors](#multiple-cursors)).
- LSP and tree-sitter features: goto definition/reference, syntax expansion,
  diagnostics, symbol pickers, formatting.
- Pickers, file browser, command palette, macros and shell pipes. Space-mode
  keys are forwarded to an app callback so those features can be wired in.

Commands that need a missing capability usually report a status message;
single-selection no-ops stay quiet. The insert-mode line kills (`Ctrl-k`,
`Ctrl-u`) go through the document API and therefore form their own undo group
inside an insert session.

## Selection model

Shirei selections are `anchor..cursor` insertion-point ranges. `shelix` keeps
Helix's gap-indexed selection (`Anchor`, `Head`) and maps it onto the document
each frame. Multi-character selections become painted ranges; a one-character
Helix block cursor becomes a zero-width Shirei caret at the block position, so
moving onto a newline does not paint a selection block or leave the caret on
the following line. Insert mode also uses a real Shirei caret so the stock
editor can handle typing and IME. Leaving insert mode uses the current caret,
so arrow, Home/End, paging and mouse movement are preserved. An append (`a`,
`A`) that was not navigated leaves the original selection plus the typed text
selected, matching Helix.

### Multiple cursors

Helix can turn every regex match into a cursor with `%` followed by `s`.
Shirei's editor model cannot express that: `widgets.TextDocument` stores one
anchor/cursor pair, `widgets.TextEditor` paints one selection and one caret,
and there is no per-cursor decoration hook. `LineSpans` can paint secondary
ranges, but only the primary selection would have a real caret, reveal, IME
and LSP position; undo would also split into one step per edited selection.

shelix therefore stays single-selection. `s`/`S` keep the first regex match,
`Alt-s` keeps the first line, `K`/`Alt-K` filter the one selection, and
merge/rotate/align commands are no-ops. Faithful multi-cursor support needs
multiple selections and carets in Shirei's document/editor API, not just a
shelix keymap change.

## Configuration

`TextEditor` uses `DefaultConfig()`. Start from it when you need to change
anything:

```go
cfg := shelix.DefaultConfig()
cfg.Save = func(st *shelix.State, doc *widgets.TextDocument) error {
	return os.WriteFile(path, []byte(doc.Text()), 0o644)
}
cfg.Quit = func(st *shelix.State, doc *widgets.TextDocument) {
	quitYourApp()
}
cfg.Space = func(st *shelix.State, key string) bool {
	switch key {
	case "f":
		openFilePicker()
		return true
	}
	return false
}
shelix.TextEditorExt(&document, cfg)
```

Options:

| field | meaning |
|---|---|
| `LineNumbers` | show the gutter |
| `StatusLine` | show mode, position and prompt row (prompts are only drawn here) |
| `ReadOnly` | block edits but keep modal navigation and yanking |
| `TextStyle` | document font and text style |
| `Styled`, `TextInputStyle`, `ScrollBarStyle` | explicit selection, caret and scrollbar colors |
| `TabWidth`, `IndentUnit` | unindent width and `>` insertion |
| `NoAutoFocus`, `GutterWidth`, `GutterView`, `LineBackground`, `LineSpans`, `Pointer` | forwarded to `widgets.TextEditorAttrs`; `Pointer` runs after shelix's mouse tracking |
| `Save`, `Quit` | `:w`, `:q`, `:wq` handlers |
| `Format` | `=` |
| `ToggleComments` | `Ctrl-c` and space-mode comment commands |
| `Space` | unbound space-mode keys (pick a file, palette, …) |
| `Command` | command-line entries shelix does not know |

The functional options `WithLineNumbers`, `WithStatusLine`, `WithReadOnly`,
`WithTextStyle`, `WithTabWidth`, `WithIndentUnit`, `WithSave`, `WithQuit`,
`WithFormat`, `WithToggleComments`, `WithSpaceHandler`, `WithColors` and
`WithCommandHandler` are available for `TextEditor`.

## State and custom keys

```go
st := shelix.StateOf(&document)
fmt.Println(st.Mode, st.Sel.Head.Line)

st.Bind(shelix.ModeNormal, "C-s", "") // unbind
st.BindFunc(shelix.ModeNormal, "C-g", func(st *shelix.State, doc *widgets.TextDocument) {
	st.SetMessage("custom command")
})
```

`State.RegisterCommand` also registers a command name, which can then be used
with `Bind`. `shelix.Forget(&document)` releases the state when a document is
discarded.

Engine edits are included in the returned `TextEditorState.Changed`, so
derived data and file watchers see normal/select-mode changes. If the
application edits the document outside shelix (code actions, inserted
snippets), call `StateOf(&document).SyncSelection(&document)` afterwards.
`State.Cursor(&document)` returns the block-cursor position for status bars and
editor APIs.

Default mode tables are copied per editor; changing one editor's bindings does
not affect another. A binding is one stroke: multi-key commands are expressed
in their prefix mode, for example `st.Bind(shelix.ModeGoto, "x", cmd)`. Keys are
matched by the character the OS layout produced for printable strokes, and by
physical position for Ctrl/Alt chords, matching Shirei's shortcut convention.

## Demo

```sh
go run ./cmd/testapp             # sample buffer
go run ./cmd/testapp main.go     # edit a file
go run ./cmd/testapp --png /tmp/shelix.png
```

The test app wires `:w`, `:q` and space-mode placeholders. It is deliberately
small; copy it as a starting point rather than treating it as a full editor.

## Compatibility

- Go 1.25+
- `go.hasen.dev/shirei` v0.10.0
- Shirei's editor is plain text: no soft wrap, syntax highlighting, multiple
  cursors or language tooling.

## Verification

```sh
go test ./...
go vet ./...
```

The test suite covers motions, selections, editing, registers, search, prompt
input, custom bindings and a headless frame-driven editor test.

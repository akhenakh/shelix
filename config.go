package shelix

import (
	"go.hasen.dev/shirei"
	"go.hasen.dev/shirei/widgets"
)

// Config controls the editor view and app integration. Start from
// DefaultConfig: the zero value disables the gutter and status row, uses a
// one-space unindent fallback, and has no file or quit handlers.
type Config struct {
	// TextStyle is passed to widgets.TextEditorExt. The zero value inherits
	// the current style with a monospace font.
	TextStyle shirei.TextStyleAttrs
	// Styled selects explicit TextInput/ScrollBar colors instead of the
	// current color scheme.
	Styled         bool
	TextInputStyle widgets.TextInputStyle
	ScrollBarStyle widgets.ScrollBarStyle

	LineNumbers bool
	StatusLine  bool
	ReadOnly    bool
	NoAutoFocus bool

	// Gutter and line decoration callbacks are forwarded to
	// widgets.TextEditorAttrs unchanged.
	GutterWidth    float32
	GutterView     func(line int)
	LineBackground func(line int) shirei.Vec4
	LineSpans      func(line int, base shirei.TextStyleAttrs) []shirei.StyleSpan
	// Pointer reports the document position under the mouse. Returning true
	// suppresses the editor's mouse selection for that frame.
	Pointer func(pos widgets.LinePos) bool

	// TabWidth is how many leading spaces '<' removes when unindenting.
	// Defaults to 4.
	TabWidth int
	// IndentUnit is inserted by '>'. Defaults to a tab.
	IndentUnit string

	// Save writes the document. It is called by :w and :wq.
	Save func(*State, *widgets.TextDocument) error
	// Quit is called by :q, :q! and :wq. The application decides what closing
	// means (it may close a window or remove a buffer).
	Quit func(*State, *widgets.TextDocument)
	// Format implements '='.
	Format func(*State, *widgets.TextDocument)
	// ToggleComments implements Ctrl-c and the space-mode comment commands.
	// The default toggles // line comments.
	ToggleComments func(*State, *widgets.TextDocument)
	// Space handles unbound space-mode keys such as "f", "b", "?" and "/".
	// Returning true means the action was handled.
	Space func(*State, string) bool
	// Command runs a command-line entry that shelix does not handle itself.
	// Returning true means the action was handled.
	Command func(*State, string) bool
}

func (c *Config) indentUnit() string {
	if c.IndentUnit != "" {
		return c.IndentUnit
	}
	return "\t"
}

// Option customises an editor.
type Option func(*Config)

// DefaultConfig is the configuration TextEditor uses when no options are
// given. Use it with TextEditorExt to start from the same defaults.
func DefaultConfig() Config {
	return Config{
		LineNumbers: true,
		StatusLine:  true,
		TabWidth:    4,
		IndentUnit:  "\t",
	}
}

func defaultConfig() Config { return DefaultConfig() }

// WithLineNumbers shows or hides the line-number gutter (default true).
func WithLineNumbers(on bool) Option { return func(c *Config) { c.LineNumbers = on } }

// WithStatusLine shows or hides the status/prompt row (default true).
func WithStatusLine(on bool) Option { return func(c *Config) { c.StatusLine = on } }

// WithColors supplies explicit selection, caret and scrollbar colors.
func WithColors(input widgets.TextInputStyle, scroll widgets.ScrollBarStyle) Option {
	return func(c *Config) {
		c.Styled = true
		c.TextInputStyle = input
		c.ScrollBarStyle = scroll
	}
}

// WithReadOnly renders a read-only view. Modal navigation and yanking still
// work; commands that change text report that the buffer is read-only.
func WithReadOnly(on bool) Option { return func(c *Config) { c.ReadOnly = on } }

// WithTextStyle overrides the document text style.
func WithTextStyle(style shirei.TextStyleAttrs) Option {
	return func(c *Config) { c.TextStyle = style }
}

// WithTabWidth sets the tab width used for unindenting.
func WithTabWidth(n int) Option {
	return func(c *Config) {
		if n > 0 {
			c.TabWidth = n
		}
	}
}

// WithIndentUnit sets the string inserted by '>'.
func WithIndentUnit(s string) Option {
	return func(c *Config) {
		if s != "" {
			c.IndentUnit = s
		}
	}
}

// WithSave supplies the :w handler.
func WithSave(fn func(*State, *widgets.TextDocument) error) Option {
	return func(c *Config) { c.Save = fn }
}

// WithQuit supplies the :q handler.
func WithQuit(fn func(*State, *widgets.TextDocument)) Option {
	return func(c *Config) { c.Quit = fn }
}

// WithFormat supplies the '=' handler.
func WithFormat(fn func(*State, *widgets.TextDocument)) Option {
	return func(c *Config) { c.Format = fn }
}

// WithToggleComments supplies the comment toggle handler.
func WithToggleComments(fn func(*State, *widgets.TextDocument)) Option {
	return func(c *Config) { c.ToggleComments = fn }
}

// WithSpaceHandler handles unbound space-mode keys.
func WithSpaceHandler(fn func(*State, string) bool) Option {
	return func(c *Config) { c.Space = fn }
}

// WithCommandHandler handles command-line entries shelix does not know.
func WithCommandHandler(fn func(*State, string) bool) Option {
	return func(c *Config) { c.Command = fn }
}

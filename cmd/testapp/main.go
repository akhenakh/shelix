// Command testapp is a small interactive playground for shelix. Run it with
// an optional file path; with no path it opens a sample buffer that :w saves
// as shelix-demo.txt.
//
//	go run ./cmd/testapp
//	go run ./cmd/testapp main.go
//	go run ./cmd/testapp --png /tmp/shelix.png
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/akhenakh/shelix"
	generic "go.hasen.dev/generic"
	. "go.hasen.dev/shirei"
	app "go.hasen.dev/shirei/app"
	"go.hasen.dev/shirei/widgets"
)

const sample = `package main

import "fmt"

// A few things to try:
//   h j k l          move
//   w b e            words
//   x X ;            line selections
//   i a I A o O      insert modes
//   Esc              back to normal
//   d c y p          delete, change, yank, paste
//   / pattern        search; n and N repeat
//   v                select mode
//   g g / g e / 3 G  line navigation
//   m s (            surround the selection
//   : w              save this buffer
func main() {
	for i := 0; i < 3; i++ {
		fmt.Println("hello from shelix", i)
	}
}
`

var (
	document widgets.TextDocument
	path     string
	title    = "untitled"
)

func load(file string) {
	if file == "" {
		document.SetText(sample)
		title = "welcome"
		return
	}
	path = file
	title = filepath.Base(file)
	data, err := os.ReadFile(file)
	if err != nil {
		fmt.Fprintln(os.Stderr, "testapp:", err)
		document.SetText(sample)
		title += " (new)"
		return
	}
	document.SetText(string(data))
}

func save() error {
	name := path
	if name == "" {
		name = "shelix-demo.txt"
	}
	if err := os.WriteFile(name, []byte(document.Text()), 0o644); err != nil {
		return err
	}
	if path == "" {
		path = name
	}
	document.MarkSaved()
	title = filepath.Base(path)
	return nil
}

func quit() {
	generic.ExitWithCleanup(0)
}

func config() shelix.Config {
	cfg := shelix.DefaultConfig()
	cfg.Save = func(st *shelix.State, doc *widgets.TextDocument) error {
		if err := save(); err != nil {
			st.SetMessage("save failed: " + err.Error())
			return nil
		}
		st.SetMessage("wrote " + path)
		return nil
	}
	cfg.Quit = func(st *shelix.State, doc *widgets.TextDocument) {
		quit()
	}
	cfg.Space = func(st *shelix.State, key string) bool {
		switch key {
		case "f", "b", "s", "d", "?":
			st.SetMessage("space " + key + ": wire a picker in your app")
			return true
		}
		return false
	}
	return cfg
}

func header() {
	Container(Attrs(Row, CrossMid, Pad2(8, 12), Gap(12), widgets.UseSurface(widgets.SurfaceToolbar)), func() {
		Label(title, FontSize(14))
		if document.Modified() {
			Label("●", FontSize(10), TextColor(0, 70, 50, 1))
		}
		Element(Attrs(Grow(1)))
		Label("Helix keymap · :w saves · :q quits", FontSize(11))
		if widgets.Button(widgets.NoIcon, "Save") {
			if err := save(); err != nil {
				shelix.StateOf(&document).SetMessage("save failed: " + err.Error())
			}
		}
	})
}

func root() {
	cfg := config()
	Container(Attrs(Viewport, widgets.UseSurface(widgets.SurfaceCanvas)), func() {
		header()
		shelix.TextEditorExt(&document, cfg)
	})
}

func main() {
	png := flag.String("png", "", "render one frame to PATH and exit")
	flag.Parse()
	if args := flag.Args(); len(args) > 0 {
		load(args[0])
	} else {
		load("")
	}
	if *png != "" {
		WaitForSystemFontScan()
		if err := RenderToPNG(*png, 1000, 700, root); err != nil {
			fmt.Fprintln(os.Stderr, "render failed:", err)
			os.Exit(1)
		}
		fmt.Println("wrote", *png)
		return
	}
	app.SetupWindow("shelix — Helix keymap demo", 1000, 700)
	app.Run(root)
}

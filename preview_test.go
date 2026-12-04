package main

import (
	"image/png"
	"os"
	"testing"

	"github.com/egoist/mygo/ui"
)

const sampleMarkdown = "# NotepadGo\n\nSome **bold**, *italic* and `code` text, with a [link](https://example.com).\n\n- one\n- two\n  - nested\n\n> A quote.\n\n| Column | Value |\n|---|---|\n| a | 1 |\n\n```go\nfunc main() {}\n```\n"

// The editor and the Markdown preview build side by side, and the preview
// shows the text. NOTEPAD_SNAPSHOT=<file.png> saves the frame.
func TestMarkdownPreviewView(t *testing.T) {
	n := &note{code: newEditor(sampleMarkdown), text: sampleMarkdown, split: 50, preview: true, path: "README.md"}
	n.seen = n.code.Buffer.Version()
	n.code.Buffer.SetLanguage(languageFor("README.md"))
	n.code.SoftWrap = true
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Children(func() { n.body(c) })
	}, 1000, 500)
	tt.Frame()
	tt.Frame()
	for _, want := range []string{"NotepadGo", "nested", "A quote."} {
		if _, ok := tt.Find(want); !ok {
			t.Errorf("the preview lacks %q", want)
		}
	}
	if out := os.Getenv("NOTEPAD_SNAPSHOT"); out != "" {
		f, err := os.Create(out)
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		if err := png.Encode(f, tt.Image()); err != nil {
			t.Fatal(err)
		}
	}
}

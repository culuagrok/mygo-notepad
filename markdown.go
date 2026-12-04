package main

import (
	"path/filepath"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/egoist/mygo/ui/markdown"
)

// isMarkdown reports whether a file's name says it holds Markdown.
func isMarkdown(path string) bool {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".md", ".markdown", ".mdown", ".mkd":
		return true
	}
	return false
}

// languageFor returns the language that highlights a file, by its name,
// or nil for plain text: an unsaved document, a .txt or a .log.
func languageFor(path string) *editor.Language {
	if path == "" {
		return nil
	}
	if isMarkdown(path) {
		return editor.LanguageFor("x.md")
	}
	return editor.LanguageFor(path)
}

// newEditor returns the state of the code editor that edits text.
func newEditor(text string) *editor.State {
	return &editor.State{Buffer: editor.NewBuffer(text)}
}

// setText replaces the editor's text, without undo history, as when the
// file is read again.
func (n *note) setText(text string) {
	n.text = text
	n.code.Buffer.Reset(text)
	n.seen = n.code.Buffer.Version()
}

// syncPath follows the document's path: its highlighting, soft wrap for
// Markdown, and the folder the preview loads images from.
func (n *note) syncPath() {
	path := n.doc.State().Path
	if path == n.path && n.code.Buffer.Language() == languageFor(path) {
		return
	}
	n.path = path
	n.code.Buffer.SetLanguage(languageFor(path))
	n.code.SoftWrap = isMarkdown(path)
	n.md.LoadImage = nil
	if path != "" {
		n.md.LoadImage = markdown.FileImages(filepath.Dir(path))
	}
}

// syncText takes the editor's text into the document once it changes.
func (n *note) syncText() {
	if v := n.code.Buffer.Version(); v != n.seen {
		n.seen = v
		n.text = n.code.Buffer.String()
		n.doc.Set(file{Text: n.text, Encoding: n.encoding(), EOL: n.eol()})
	}
}

// editorPane builds the editor, which fills the room it is given.
func (n *note) editorPane(c *ui.Context) {
	editor.View(c.Key("editor"), n.code).Grow(1).FillWidth().AutoFocus()
	n.syncText()
}

// previewPane builds the Markdown preview of the text.
func (n *note) previewPane(c *ui.Context) {
	ui.Scroll(c.Key("preview")).Grow(1).FillWidth().Padding(16, 24).Children(func() {
		markdown.View(c, n.text, &n.md)
	})
}

// body builds the editor, beside the preview when it shows.
func (n *note) body(c *ui.Context) {
	if !n.preview {
		n.editorPane(c)
		return
	}
	ui.SplitPercent(c.Key("split"), &n.split,
		func() { ui.Column(c).Fill().Children(func() { n.editorPane(c) }) },
		func() { ui.Column(c).Fill().Children(func() { n.previewPane(c) }) },
	).SplitReset(50).Grow(1).FillWidth()
}

// togglePreview shows or hides the Markdown preview of n's window.
func (n *note) togglePreview() {
	n.preview = !n.preview
	syncMenus(n)
	n.win.Update(func() {})
}

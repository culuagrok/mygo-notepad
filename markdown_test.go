package main

import "testing"

func TestIsMarkdown(t *testing.T) {
	for path, want := range map[string]bool{
		"README.md": true, "notes.MARKDOWN": true, "a/b.mkd": true,
		"notes.txt": false, "": false, "md": false, "x.mdx": false,
	} {
		if got := isMarkdown(path); got != want {
			t.Errorf("isMarkdown(%q) = %v", path, got)
		}
	}
}

func TestLanguageFor(t *testing.T) {
	for _, p := range []string{"README.md", "notes.markdown"} {
		if l := languageFor(p); l == nil || l.Name != "Markdown" {
			t.Errorf("languageFor(%q) = %v, want Markdown", p, l)
		}
	}
	for _, p := range []string{"", "notes.txt", "server.log"} {
		if l := languageFor(p); l != nil {
			t.Errorf("languageFor(%q) = %s, want plain text", p, l.Name)
		}
	}
}

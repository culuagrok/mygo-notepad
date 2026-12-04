package main

import "testing"

func TestDetectLineEnding(t *testing.T) {
	cases := []struct {
		in    string
		id    string
		mixed bool
	}{
		{"a\r\nb\r\nc", "crlf", false},
		{"a\nb\nc\n", "lf", false},
		{"a\rb\rc\r", "cr", false},
		{"a\r\nb\nc\n", "lf", true},
		{"a\r\nb\r\nc\n", "crlf", true},
		{"a\rb\rc\n", "cr", true},
		{"a\r\n\r\n", "crlf", false}, // CR+LF is one break, not a CR and an LF
		{"\r", "cr", false},
		{"no breaks", defaultLineEnding(), false},
		{"", defaultLineEnding(), false},
	}
	for _, c := range cases {
		id, mixed := detectLineEnding(c.in)
		if id != c.id || mixed != c.mixed {
			t.Errorf("detectLineEnding(%q) = %s, %v; want %s, %v", c.in, id, mixed, c.id, c.mixed)
		}
	}
}

func TestLineEndingConversion(t *testing.T) {
	if got := normalizeLineEndings("a\r\nb\rc\nd"); got != "a\nb\nc\nd" {
		t.Errorf("normalize: %q", got)
	}
	for _, e := range lineEndings {
		got := applyLineEnding("a\nb\r\nc\rd\n", e.ID)
		want := "a" + e.Seq + "b" + e.Seq + "c" + e.Seq + "d" + e.Seq
		if got != want {
			t.Errorf("apply %s: %q, want %q", e.ID, got, want)
		}
		if id, mixed := detectLineEnding(got); id != e.ID || mixed {
			t.Errorf("apply %s then detect: %s, %v", e.ID, id, mixed)
		}
		// Converting back and forth is lossless.
		for _, other := range lineEndings {
			if back := applyLineEnding(applyLineEnding(got, other.ID), e.ID); back != got {
				t.Errorf("%s -> %s -> %s: %q", e.ID, other.ID, e.ID, back)
			}
		}
	}
	if lineEndingByID("bogus").ID != defaultLineEnding() {
		t.Error("unknown id should give the default")
	}
}

// A file's bytes survive open and save in every encoding and line ending.
func TestFileRoundTrip(t *testing.T) {
	text := "héllo\nไทย\n"
	for _, enc := range []string{"utf-8", "utf-8-bom", "utf-16le", "utf-16be"} {
		for _, e := range lineEndings {
			raw, err := encodeText(applyLineEnding(text, e.ID), enc)
			if err != nil {
				t.Fatal(enc, err)
			}
			f, err := readFile(raw)
			if err != nil {
				t.Fatal(enc, e.ID, err)
			}
			if f.Text != text || f.Encoding != enc || f.EOL != e.ID {
				t.Errorf("%s/%s: read %+v", enc, e.ID, f)
			}
			out, err := writeFile(f)
			if err != nil {
				t.Fatal(enc, e.ID, err)
			}
			if string(out) != string(raw) {
				t.Errorf("%s/%s: saved bytes differ", enc, e.ID)
			}
		}
	}
}

// Changing only the line ending changes only the line breaks in the bytes.
func TestConvertOnSave(t *testing.T) {
	f := file{Text: "a\nb\n", Encoding: "windows-1252", EOL: "crlf"}
	out, err := writeFile(f)
	if err != nil || string(out) != "a\r\nb\r\n" {
		t.Fatalf("%q, %v", out, err)
	}
	f.EOL = "cr"
	if out, _ = writeFile(f); string(out) != "a\rb\r" {
		t.Errorf("%q", out)
	}
	f.Encoding, f.EOL = "utf-16le", "lf"
	out, _ = writeFile(f)
	if len(out) < 2 || out[0] != 0xFF || out[1] != 0xFE {
		t.Errorf("missing UTF-16 LE BOM: % x", out)
	}
}

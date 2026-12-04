package main

import (
	"runtime"
	"strings"
)

// lineEnding is one line ending offered in File > Line Endings.
type lineEnding struct {
	ID    string // stable id, used for menu item IDs
	Label string // menu label
	Short string // status bar label
	Seq   string // the characters that end a line
}

var lineEndings = []lineEnding{
	{"crlf", "Windows (CR+LF)", "CR+LF", "\r\n"},
	{"lf", "Unix (LF)", "LF", "\n"},
	{"cr", "Classic Mac (CR)", "CR", "\r"},
}

// defaultLineEnding is the ending of a new document: the platform's.
func defaultLineEnding() string {
	if runtime.GOOS == "windows" {
		return "crlf"
	}
	return "lf"
}

func lineEndingByID(id string) lineEnding {
	for _, e := range lineEndings {
		if e.ID == id {
			return e
		}
	}
	return lineEndingByID(defaultLineEnding())
}

// detectLineEnding returns the most common line ending in text (CR+LF, LF
// or CR), like Notepad4's EditDetectEOLMode, and whether the text mixes
// several. Text without a line break gets the default ending.
func detectLineEnding(text string) (id string, mixed bool) {
	var crlf, lf, cr int
	for i := 0; i < len(text); i++ {
		switch text[i] {
		case '\r':
			if i+1 < len(text) && text[i+1] == '\n' {
				crlf++
				i++
			} else {
				cr++
			}
		case '\n':
			lf++
		}
	}
	kinds := 0
	for _, n := range []int{crlf, lf, cr} {
		if n > 0 {
			kinds++
		}
	}
	switch {
	case kinds == 0:
		return defaultLineEnding(), false
	case crlf >= lf && crlf >= cr:
		id = "crlf"
	case lf >= cr:
		id = "lf"
	default:
		id = "cr"
	}
	return id, kinds > 1
}

// normalizeLineEndings turns every CR+LF, CR and LF in text into "\n", the
// form the editor keeps text in.
func normalizeLineEndings(text string) string {
	if !strings.ContainsRune(text, '\r') {
		return text
	}
	text = strings.ReplaceAll(text, "\r\n", "\n")
	return strings.ReplaceAll(text, "\r", "\n")
}

// applyLineEnding turns the "\n" line breaks of text into the ending id. Any
// other breaks are normalized first, so the result is never mixed.
func applyLineEnding(text, id string) string {
	text = normalizeLineEndings(text)
	if seq := lineEndingByID(id).Seq; seq != "\n" {
		text = strings.ReplaceAll(text, "\n", seq)
	}
	return text
}

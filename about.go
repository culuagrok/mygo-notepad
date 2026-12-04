package main

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/updater"
)

const (
	appName     = "NotepadGo"
	appSummary  = "A simple plain-text editor with encoding and line ending control."
	appHomepage = "https://github.com/culuagrok/mygo-notepad"
)

// aboutMessage returns the title, message and detail of the About dialog.
func aboutMessage(version string) (title, message, detail string) {
	return "About " + appName, appName + " " + version, appSummary + "\n" + appHomepage
}

// showAbout shows the About dialog without blocking the main thread.
func showAbout(win *mygo.Window) {
	title, message, detail := aboutMessage(mygo.App.Version())
	go mygo.Dialog.Message(mygo.MessageOptions{
		Parent: win, Type: mygo.MessageInfo, Title: title, Message: message, Detail: detail,
	})
}

// helpMenu is Help > About and Check for Updates. The update window is the
// one of the updater plugin: it asks before it downloads, and offers a
// restart once the update is installed.
func helpMenu() *mygo.MenuItem {
	return &mygo.MenuItem{Label: "Help", Submenu: []*mygo.MenuItem{
		{Label: "About " + appName, Click: func(_ *mygo.MenuItem, win *mygo.Window) { showAbout(win) }},
		updater.MenuItem(),
	}}
}

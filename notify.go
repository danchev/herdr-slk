package main

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"runtime"
	"strings"
)

// cmdNotify is slk's notify_command: a herdr toast, or a desktop
// notification when herdr cannot show one or slk runs outside herdr. While
// slk's tab is the active one there is no toast at all, as herdr does for
// its own popups; `show` in the toast-focused config file turns that off.
func cmdNotify(title, body string, stderr io.Writer) int {
	if title == "" {
		title = "slk"
	}
	if inHerdr() {
		if configSetting("toast-focused", "hide") != "show" && slkTabActive() {
			return 0
		}
		if showToast(title, body, toastSound(configSetting("toast-sound", "auto"), title)) {
			return 0
		}
	}
	osNotify(title, body, stderr)
	return 0
}

// toastSound is the herdr toast sound for a notification. With the auto
// setting a DM asks for you ("request") and a channel mention or keyword
// plays the quieter "done"; none, done and request apply to every toast.
// slk titles a DM "<workspace>: <sender>" and a channel message
// "<workspace>: #<channel>".
func toastSound(setting, title string) string {
	switch setting {
	case "none", "done", "request":
		return setting
	}
	if _, after, ok := strings.Cut(title, ": "); ok && strings.HasPrefix(after, "#") {
		return "done"
	}
	return "request"
}

// slkTabActive reports whether the tab holding slk's pane is herdr's
// focused tab. It needs HERDR_PANE_ID: without it `pane current` answers
// with the focused pane, which is always in the focused tab.
func slkTabActive() bool {
	if os.Getenv("HERDR_PANE_ID") == "" {
		return false
	}
	pane, err := currentPane()
	if err != nil || pane.TabID == "" {
		return false
	}
	tab, err := focusedTab()
	return err == nil && tab == pane.TabID
}

// osNotify shows a desktop notification: osascript on macOS, notify-send on
// Linux, stderr when neither exists. Title and body are passed as
// arguments, never spliced into a script.
func osNotify(title, body string, stderr io.Writer) {
	if runtime.GOOS == "darwin" {
		if path, err := exec.LookPath("osascript"); err == nil {
			cmd := exec.Command(path,
				"-e", "on run argv",
				"-e", "display notification (item 2 of argv) with title (item 1 of argv)",
				"-e", "end run",
				title, body)
			if cmd.Run() == nil {
				return
			}
		}
	} else if path, err := exec.LookPath("notify-send"); err == nil {
		if exec.Command(path, "--", title, body).Run() == nil {
			return
		}
	}
	if body != "" {
		fmt.Fprintf(stderr, "slk: %s: %s\n", title, body)
	} else {
		fmt.Fprintf(stderr, "slk: %s\n", title)
	}
}

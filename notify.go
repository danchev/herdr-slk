package main

import (
	"fmt"
	"io"
	"os/exec"
	"runtime"
)

// cmdNotify is slk's notify_command: a herdr toast, or a desktop
// notification when herdr cannot show one or slk runs outside herdr.
func cmdNotify(title, body string, stderr io.Writer) int {
	if title == "" {
		title = "slk"
	}
	if inHerdr() && showToast(title, body) {
		return 0
	}
	osNotify(title, body, stderr)
	return 0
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

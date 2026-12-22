// slk-herdr is the herdr-slk plugin: slk, the Slack TUI, inside herdr.
//
// One binary, one subcommand per entry point:
//
//	toggle   plugin action: jump to slk, back again, or start slk
//	setup    plugin action: wire status/notify into slk's config.toml
//	unwire   plugin action: take those keys out again, before uninstalling
//	startup  startup hook: refresh the copy slk's config points at
//	status   slk's status_command: mirror unread counts into a workspace token
//	clear    run after slk exits: take the unread badge down
//	notify   slk's notify_command: a herdr toast, or an OS notification
//	event    event hooks: move the badge with slk's pane, clear it when slk goes
//	doctor   plugin action: check the setup and show what to fix
//
// See README.md for installation, and docs/ for configuration and how it works.
package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	cmd := ""
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "status":
		return cmdStatus(os.Getenv("SLK_UNREAD"), os.Getenv("SLK_OTHER_UNREAD"), stderr)
	case "clear":
		return cmdStatus("0", "0", stderr)
	case "notify":
		return cmdNotify(os.Getenv("SLK_TITLE"), os.Getenv("SLK_BODY"), stderr)
	case "setup":
		return cmdSetup(stdout, stderr)
	case "unwire":
		return cmdUnwire(stdout, stderr)
	case "startup":
		return cmdStartup(stderr)
	case "toggle":
		return cmdToggle(stderr)
	case "event":
		return cmdEvent(stderr)
	case "doctor":
		return cmdDoctor(args[1:], stdout, stderr)
	default:
		fmt.Fprintln(stderr, "usage: slk-herdr toggle|setup|unwire|startup|status|clear|notify|event|doctor")
		return 2
	}
}

// logFile collects warnings in the state dir. slk discards its hooks'
// stderr, so for status and notify this log is the only trace of a failure.
const (
	logFile    = "slk-herdr.log"
	logMaxSize = 256 << 10
)

// warn prints a warning to w and appends it, timestamped, to the log.
func warn(w io.Writer, format string, args ...any) {
	msg := fmt.Sprintf(format, args...)
	fmt.Fprintf(w, "slk-herdr: %s\n", msg)
	appendLog(msg)
}

// logDir is where warnings go: the state dir, or for the stable copy run by
// slk (no HERDR_PLUGIN_STATE_DIR) the copy's own directory, recognised by the
// herdr-bin file setup writes there. Anywhere else, such as the plugin
// checkout, nothing is logged.
func logDir() (string, bool) {
	if dir := os.Getenv("HERDR_PLUGIN_STATE_DIR"); dir != "" {
		return dir, true
	}
	dir, err := stateDir()
	if err != nil {
		return "", false
	}
	if _, err := os.Stat(filepath.Join(dir, herdrBinFile)); err != nil {
		return "", false
	}
	return dir, true
}

// appendLog is best effort: logging must never fail a hook. The log is
// rotated to slk-herdr.log.1 once it passes logMaxSize.
func appendLog(msg string) {
	dir, ok := logDir()
	if !ok {
		return
	}
	path := filepath.Join(dir, logFile)
	if info, err := os.Stat(path); err == nil && info.Size() > logMaxSize {
		_ = os.Rename(path, path+".1")
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return
	}
	defer f.Close()
	fmt.Fprintf(f, "%s %s\n", time.Now().Format(time.RFC3339), msg)
}

// inHerdr is true inside a herdr pane or plugin command.
func inHerdr() bool {
	return os.Getenv("HERDR_ENV") == "1" && os.Getenv("HERDR_SOCKET_PATH") != ""
}

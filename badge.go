package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const (
	metadataSource = "plugin.slk"
	unreadToken    = "slk_unread"
)

// selfPath is this executable, resolved the way it was started.
func selfPath() (string, error) {
	return os.Executable()
}

// stateDir is where the plugin keeps its files. slk runs the stable copy
// without HERDR_PLUGIN_STATE_DIR, and that copy lives in the state dir
// itself.
func stateDir() (string, error) {
	if dir := os.Getenv("HERDR_PLUGIN_STATE_DIR"); dir != "" {
		return dir, nil
	}
	self, err := selfPath()
	if err != nil {
		return "", err
	}
	return filepath.Dir(self), nil
}

// The badge file remembers the badge last set, so it can be cleared when
// slk's pane moves or goes away, and restored after a herdr restart (herdr
// drops workspace tokens then). Line one is "<workspace_id> <value>", line
// two the id of slk's pane when known. 0.0.1 wrote only line one.
func badgePath() (string, error) {
	dir, err := stateDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "badge"), nil
}

// badgeState is the badge last set: the workspace holding slk, the token
// value, and slk's pane (empty when slk reported without a known pane).
type badgeState struct {
	WS, Value, Pane string
}

// loadBadge returns the remembered badge, if any.
func loadBadge() (badgeState, bool) {
	path, err := badgePath()
	if err != nil {
		return badgeState{}, false
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return badgeState{}, false
	}
	lines := strings.Split(strings.TrimRight(string(data), "\n"), "\n")
	var b badgeState
	b.WS, b.Value, _ = strings.Cut(lines[0], " ")
	if len(lines) > 1 {
		b.Pane = strings.TrimSpace(lines[1])
	}
	if b.WS == "" || b.Value == "" {
		return badgeState{}, false
	}
	return b, true
}

// saveBadge records the badge, or forgets it when its value is empty. The
// rename keeps a hook running at the same time from reading half a file.
func saveBadge(b badgeState) error {
	path, err := badgePath()
	if err != nil {
		return err
	}
	if b.WS == "" || b.Value == "" {
		err := os.Remove(path)
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), "badge.*")
	if err != nil {
		return err
	}
	_, err = tmp.WriteString(b.WS + " " + b.Value + "\n" + b.Pane + "\n")
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = os.Rename(tmp.Name(), path)
	}
	if err != nil {
		os.Remove(tmp.Name())
	}
	return err
}

// forgetBadge takes the remembered badge down and forgets it. The
// workspace may already be gone, so a herdr error is ignored.
func forgetBadge() {
	if b, ok := loadBadge(); ok {
		_ = setBadge(b.WS, "")
	}
	_ = saveBadge(badgeState{})
}

// setBadge sets, or with an empty value clears, the badge token on a
// workspace.
func setBadge(ws, value string) error {
	_, err := herdr("workspace", "report-metadata", ws,
		"--source", metadataSource, "--token", unreadToken+"="+value)
	return err
}

// count parses a non-negative integer; anything else counts as 0.
func count(s string) int {
	n, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil || n < 0 {
		return 0
	}
	return n
}

// formatUnread renders "3 +1", "3", "+1", or "" when everything is read.
func formatUnread(unread, other string) string {
	u, o := count(unread), count(other)
	switch {
	case u > 0 && o > 0:
		return fmt.Sprintf("%d +%d", u, o)
	case u > 0:
		return strconv.Itoa(u)
	case o > 0:
		return fmt.Sprintf("+%d", o)
	}
	return ""
}

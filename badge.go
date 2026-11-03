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

// The badge file remembers "<workspace_id> <value>" of the badge last set,
// so it can be cleared when the pane moves or slk quits, and restored after
// a herdr restart (herdr drops workspace tokens then).
func badgePath() (string, error) {
	dir, err := stateDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "badge"), nil
}

// rememberedBadge returns the remembered workspace and value, if any.
func rememberedBadge() (ws, value string, ok bool) {
	path, err := badgePath()
	if err != nil {
		return "", "", false
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return "", "", false
	}
	line, _, _ := strings.Cut(strings.TrimRight(string(data), "\n"), "\n")
	ws, value, _ = strings.Cut(line, " ")
	if ws == "" {
		return "", "", false
	}
	return ws, value, true
}

// rememberBadge records the badge, or forgets it when value is empty.
func rememberBadge(ws, value string) error {
	path, err := badgePath()
	if err != nil {
		return err
	}
	if value == "" {
		err := os.Remove(path)
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	return os.WriteFile(path, []byte(ws+" "+value+"\n"), 0o644)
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

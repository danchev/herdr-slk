package main

import (
	"bufio"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// slkCommand is the command that starts slk: the first line of slk-command
// in the plugin config dir (eg. a full path or extra flags), or `slk`.
func slkCommand() string {
	dir := os.Getenv("HERDR_PLUGIN_CONFIG_DIR")
	if dir == "" {
		return "slk"
	}
	f, err := os.Open(filepath.Join(dir, "slk-command"))
	if err != nil {
		return "slk"
	}
	defer f.Close()
	scanner := bufio.NewScanner(f)
	if scanner.Scan() {
		if line := strings.TrimSpace(scanner.Text()); line != "" {
			return line
		}
	}
	return "slk"
}

// shellQuote single-quotes s for sh, zsh, bash and fish.
func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// slkLaunchLine is the shell line that starts slk and clears the badge
// once slk exits. The stable copy outlives plugin updates; the running
// binary is the fallback.
func slkLaunchLine() string {
	script := ""
	if stable, err := stableCopy(); err == nil {
		if info, err := os.Stat(stable); err == nil && info.Mode()&0o111 != 0 {
			script = stable
		}
	}
	if script == "" {
		self, err := selfPath()
		if err != nil {
			return slkCommand()
		}
		script = self
	}
	return slkCommand() + "; " + shellQuote(script) + " clear"
}

// cmdToggle jumps to the tab running slk, back to the tab it came from, or
// starts slk in a new `slack` workspace.
func cmdToggle(stderr io.Writer) int {
	dir := os.Getenv("HERDR_PLUGIN_STATE_DIR")
	if dir == "" {
		warn(stderr, "HERDR_PLUGIN_STATE_DIR is not set; run this as a herdr plugin command")
		return 1
	}
	returnTab := filepath.Join(dir, "return-tab")
	currentTab := ""
	if pane, err := currentPane(); err == nil {
		currentTab = pane.TabID
	}
	saveReturnTab := func() {
		if currentTab != "" {
			_ = os.WriteFile(returnTab, []byte(currentTab+"\n"), 0o644)
		}
	}

	if slk, found := findSlkPane(); found {
		if currentTab == slk.TabID {
			data, _ := os.ReadFile(returnTab)
			back := strings.TrimSpace(string(data))
			if back != "" && tabExists(back) {
				_ = focusTab(back)
			}
			return 0
		}
		saveReturnTab()
		if err := focusTab(slk.TabID); err != nil {
			warn(stderr, "toggle: could not focus slk pane %s: %v", slk.PaneID, err)
			return 1
		}
		return 0
	}

	// slk is not running, so any remembered badge is stale.
	if oldWS, _, ok := rememberedBadge(); ok {
		_ = setBadge(oldWS, "")
		_ = rememberBadge("", "")
	}
	saveReturnTab()
	home, _ := os.UserHomeDir()
	out, err := herdr("workspace", "create", "--label", "slack", "--cwd", home, "--focus")
	if err != nil {
		warn(stderr, "toggle: could not create the slack workspace: %v", err)
		return 1
	}
	var created struct {
		Result struct {
			RootPane paneInfo `json:"root_pane"`
		} `json:"result"`
	}
	if err := json.Unmarshal(out, &created); err != nil || created.Result.RootPane.PaneID == "" {
		warn(stderr, "toggle: unexpected reply from workspace create: %s", strings.TrimSpace(string(out)))
		return 1
	}
	if _, err := herdr("pane", "run", created.Result.RootPane.PaneID, slkLaunchLine()); err != nil {
		warn(stderr, "toggle: could not start slk in %s: %v", created.Result.RootPane.PaneID, err)
		return 1
	}
	return 0
}

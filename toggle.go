package main

import (
	"bufio"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// slackWorkspace labels the workspace the toggle starts slk in.
const slackWorkspace = "slack"

// configDirFile records the plugin config dir next to the stable copy, for
// slk's hooks, which run without HERDR_PLUGIN_CONFIG_DIR.
const configDirFile = "config-dir"

// pluginConfigDir is the plugin config dir: HERDR_PLUGIN_CONFIG_DIR inside
// plugin commands, else the dir setup and startup recorded. Empty when
// neither is known.
func pluginConfigDir() string {
	if dir := os.Getenv("HERDR_PLUGIN_CONFIG_DIR"); dir != "" {
		return dir
	}
	if dir, err := stateDir(); err == nil {
		if data, err := os.ReadFile(filepath.Join(dir, configDirFile)); err == nil {
			return strings.TrimSpace(string(data))
		}
	}
	return ""
}

// configSetting is the first non-empty line of a file in the plugin config
// dir, trimmed, or def when the file is missing or empty.
func configSetting(name, def string) string {
	dir := pluginConfigDir()
	if dir == "" {
		return def
	}
	f, err := os.Open(filepath.Join(dir, name))
	if err != nil {
		return def
	}
	defer f.Close()
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		if line := strings.TrimSpace(scanner.Text()); line != "" {
			return line
		}
	}
	return def
}

// slkCommand is the command that starts slk: the first line of slk-command
// in the plugin config dir (eg. a full path or extra flags), or `slk`.
func slkCommand() string {
	return configSetting("slk-command", "slk")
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
// starts slk in the `slack` workspace, made if there is none.
func cmdToggle(stderr io.Writer) int {
	dir := os.Getenv("HERDR_PLUGIN_STATE_DIR")
	if dir == "" {
		warn(stderr, "HERDR_PLUGIN_STATE_DIR is not set; run this as a herdr plugin command")
		return 1
	}
	returnTab := filepath.Join(dir, "return-tab")
	currentTab, currentWS := "", ""
	if pane, err := currentPane(); err == nil {
		currentTab, currentWS = pane.TabID, pane.WorkspaceID
	}
	saveReturnTab := func() {
		if currentTab != "" {
			_ = os.WriteFile(returnTab, []byte(currentTab+"\n"), 0o644)
		}
	}

	slk, found, err := findSlkPane()
	if err != nil {
		// Not the same as no slk: starting another would leave two.
		warn(stderr, "toggle: could not look for slk: %v", err)
		return 1
	}
	if found {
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
	forgetBadge()
	home, _ := os.UserHomeDir()
	create := []string{"workspace", "create", "--label", slackWorkspace, "--cwd", home, "--focus"}
	// Quitting slk leaves its workspace and shell behind: start there again
	// instead of adding a second slack workspace. From that shell there is
	// nothing to go back to, so keep the older return tab.
	// The label alone will not do: herdr names a workspace after its folder,
	// so a repo called slack has it too.
	madeFile := filepath.Join(dir, "slack-workspace")
	made, _ := os.ReadFile(madeFile)
	ws := strings.TrimSpace(string(made))
	if ws != "" && workspaceLabel(ws) != slackWorkspace {
		ws = ""
	}
	if ws != "" {
		create = []string{"tab", "create", "--workspace", ws, "--cwd", home, "--focus"}
	}
	if ws == "" || ws != currentWS {
		saveReturnTab()
	}
	out, err := herdr(create...)
	if err != nil {
		warn(stderr, "toggle: could not open a tab for slk: %v", err)
		return 1
	}
	var created struct {
		Result struct {
			RootPane paneInfo `json:"root_pane"`
		} `json:"result"`
	}
	if err := json.Unmarshal(out, &created); err != nil || created.Result.RootPane.PaneID == "" {
		warn(stderr, "toggle: unexpected reply from %s create: %s", create[0], strings.TrimSpace(string(out)))
		return 1
	}
	if ws == "" {
		_ = os.WriteFile(madeFile, []byte(created.Result.RootPane.WorkspaceID+"\n"), 0o644)
	}
	if _, err := herdr("pane", "run", created.Result.RootPane.PaneID, slkLaunchLine()); err != nil {
		warn(stderr, "toggle: could not start slk in %s: %v", created.Result.RootPane.PaneID, err)
		return 1
	}
	return 0
}

package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// herdrTimeout bounds every herdr call. slk runs status_command on a single
// worker, so a hung herdr socket would otherwise stall every later update.
const herdrTimeout = 10 * time.Second

// herdrBinFile records herdr's absolute path at setup, for hooks run by an
// slk whose PATH does not include herdr.
const herdrBinFile = "herdr-bin"

// liveHerdrBin is herdr as this process sees it: HERDR_BIN_PATH inside
// plugin commands, else `herdr` on PATH. It is what setup and startup
// record for the hooks.
func liveHerdrBin() (string, bool) {
	if bin := os.Getenv("HERDR_BIN_PATH"); bin != "" {
		return bin, true
	}
	if bin, err := exec.LookPath("herdr"); err == nil {
		return bin, true
	}
	return "", false
}

var resolvedHerdrBin = sync.OnceValue(func() string {
	if bin, ok := liveHerdrBin(); ok {
		return bin
	}
	if dir, err := stateDir(); err == nil {
		if data, err := os.ReadFile(filepath.Join(dir, herdrBinFile)); err == nil {
			if bin := strings.TrimSpace(string(data)); bin != "" {
				return bin
			}
		}
	}
	return "herdr"
})

// herdrBin is the herdr CLI: liveHerdrBin, else the path recorded by setup
// for hooks run by an slk whose PATH lacks herdr. Resolved once per run.
func herdrBin() string {
	return resolvedHerdrBin()
}

// herdr runs a herdr CLI command and returns its stdout. herdr prints an
// error JSON and exits 1 on failure; that output becomes the error text.
func herdr(args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), herdrTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, herdrBin(), args...)
	// Killing herdr is not enough if a child still holds the output pipes;
	// WaitDelay stops waiting for them so the timeout really bounds the call.
	cmd.WaitDelay = time.Second
	cmd.Stdin = nil
	var stderr strings.Builder
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if ctx.Err() == context.DeadlineExceeded {
		return out, fmt.Errorf("herdr %s: no answer within %s", strings.Join(args[:min(2, len(args))], " "), herdrTimeout)
	}
	if err != nil {
		msg := strings.TrimSpace(string(out))
		if msg == "" {
			msg = strings.TrimSpace(stderr.String())
		}
		if msg == "" {
			msg = err.Error()
		}
		return out, errors.New(msg)
	}
	return out, nil
}

// herdrJSON runs a herdr command and decodes its JSON response into v.
func herdrJSON(v any, args ...string) error {
	out, err := herdr(args...)
	if err != nil {
		return err
	}
	return json.Unmarshal(out, v)
}

type paneInfo struct {
	PaneID      string `json:"pane_id"`
	TabID       string `json:"tab_id"`
	WorkspaceID string `json:"workspace_id"`
}

// currentPane is `herdr pane current`: the calling pane when HERDR_PANE_ID
// is set (herdr resolves a moved pane's old id as an alias), else the
// focused pane.
func currentPane() (paneInfo, error) {
	var resp struct {
		Result struct {
			Pane paneInfo `json:"pane"`
		} `json:"result"`
	}
	if err := herdrJSON(&resp, "pane", "current"); err != nil {
		return paneInfo{}, err
	}
	return resp.Result.Pane, nil
}

func listPanes() ([]paneInfo, error) {
	var resp struct {
		Result struct {
			Panes []paneInfo `json:"panes"`
		} `json:"result"`
	}
	if err := herdrJSON(&resp, "pane", "list"); err != nil {
		return nil, err
	}
	return resp.Result.Panes, nil
}

// process is one of a pane's foreground processes.
type process struct {
	Name string `json:"name"`
	PID  int    `json:"pid"`
}

// paneForeground returns a pane's foreground processes and the pid of the
// shell the pane started with.
func paneForeground(paneID string) (procs []process, shellPID int, err error) {
	var resp struct {
		Result struct {
			ProcessInfo struct {
				Foreground []process `json:"foreground_processes"`
				ShellPID   int       `json:"shell_pid"`
			} `json:"process_info"`
		} `json:"result"`
	}
	if err := herdrJSON(&resp, "pane", "process-info", "--pane", paneID); err != nil {
		return nil, 0, err
	}
	return resp.Result.ProcessInfo.Foreground, resp.Result.ProcessInfo.ShellPID, nil
}

// paneRunsSlk reports whether a pane's foreground process is slk.
func paneRunsSlk(paneID string) bool {
	running, _ := slkInPane(paneID)
	return running
}

// findSlkPane returns the first pane whose foreground process is slk. An
// error means herdr could not say, which is not the same as no slk.
func findSlkPane() (pane paneInfo, found bool, err error) {
	panes, err := listPanes()
	if err != nil {
		return paneInfo{}, false, err
	}
	for _, p := range panes {
		if paneRunsSlk(p.PaneID) {
			return p, true, nil
		}
	}
	return paneInfo{}, false, nil
}

// workspaceLabel is a workspace's label, or "" when it does not exist or
// herdr cannot say.
func workspaceLabel(id string) string {
	var resp struct {
		Result struct {
			Workspace struct {
				Label string `json:"label"`
			} `json:"workspace"`
		} `json:"result"`
	}
	if err := herdrJSON(&resp, "workspace", "get", id); err != nil {
		return ""
	}
	return resp.Result.Workspace.Label
}

func tabExists(tabID string) bool {
	_, err := herdr("tab", "get", tabID)
	return err == nil
}

func focusTab(tabID string) error {
	_, err := herdr("tab", "focus", tabID)
	return err
}

// focusedTab is the tab herdr has focused, from the session snapshot.
func focusedTab() (string, error) {
	var resp struct {
		Result struct {
			Snapshot struct {
				FocusedTabID string `json:"focused_tab_id"`
			} `json:"snapshot"`
		} `json:"result"`
	}
	if err := herdrJSON(&resp, "api", "snapshot"); err != nil {
		return "", err
	}
	return resp.Result.Snapshot.FocusedTabID, nil
}

// showToast shows a herdr notification and reports whether herdr showed it
// (it does not while no client is attached).
func showToast(title, body, sound string) bool {
	var resp struct {
		Result struct {
			Shown bool `json:"shown"`
		} `json:"result"`
	}
	args := []string{"notification", "show", title, "--body", body}
	if sound != "" {
		args = append(args, "--sound", sound)
	}
	if err := herdrJSON(&resp, args...); err != nil {
		return false
	}
	return resp.Result.Shown
}

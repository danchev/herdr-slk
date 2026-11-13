package main

import (
	"encoding/json"
	"io"
	"os"
	"strings"
)

// herdrEvent is the part of HERDR_PLUGIN_EVENT_JSON the event hooks read.
// herdr wraps each event as {"event": "pane_moved", "data": {...}}.
type herdrEvent struct {
	Data struct {
		PaneID              string   `json:"pane_id"`
		WorkspaceID         string   `json:"workspace_id"`
		PreviousPaneID      string   `json:"previous_pane_id"`
		PreviousWorkspaceID string   `json:"previous_workspace_id"`
		Pane                paneInfo `json:"pane"`
	} `json:"data"`
}

// cmdEvent is the manifest's event hook. It keeps the badge on the
// workspace that holds slk, and takes it down once slk is gone:
//
//	pane.exited, pane.closed  slk's pane went away
//	workspace.closed          the workspace holding slk went away
//	pane.moved                slk's pane moved, maybe to another workspace
//	pane.focused              slk quit but left its shell running, which
//	                          herdr reports as no event at all
//
// Each runs only while a badge is up, and exits 0 so herdr logs no failure
// for an event that does not concern slk.
func cmdEvent(stderr io.Writer) int {
	b, ok := loadBadge()
	if !ok {
		return 0
	}
	name := os.Getenv("HERDR_PLUGIN_EVENT")
	var ev herdrEvent
	if err := json.Unmarshal([]byte(os.Getenv("HERDR_PLUGIN_EVENT_JSON")), &ev); err != nil {
		warn(stderr, "event: cannot read %s: %v", name, err)
		return 0
	}
	switch name {
	case "pane.exited", "pane.closed":
		if b.Pane != "" && ev.Data.PaneID == b.Pane {
			forgetBadge()
		}
	case "workspace.closed":
		if ev.Data.WorkspaceID == b.WS {
			// The token went with the workspace.
			_ = saveBadge(badgeState{})
		}
	case "pane.moved":
		moved := ev.Data.Pane
		if moved.PaneID == "" || moved.WorkspaceID == "" {
			return 0
		}
		if b.Pane != "" {
			if ev.Data.PreviousPaneID != b.Pane {
				return 0
			}
		} else if ev.Data.PreviousWorkspaceID != b.WS || !paneRunsSlk(moved.PaneID) {
			// Without a known pane, a pane leaving slk's workspace is slk's
			// only if it runs slk.
			return 0
		}
		if moved.WorkspaceID != b.WS {
			_ = setBadge(b.WS, "")
			if err := setBadge(moved.WorkspaceID, b.Value); err != nil {
				warn(stderr, "event: could not move the badge to %s: %v", moved.WorkspaceID, err)
				_ = saveBadge(badgeState{})
				return 0
			}
		}
		if err := saveBadge(badgeState{WS: moved.WorkspaceID, Value: b.Value, Pane: moved.PaneID}); err != nil {
			warn(stderr, "event: could not remember the badge: %v", err)
		}
	case "pane.focused":
		if b.Pane == "" {
			return 0
		}
		if running, known := slkInPane(b.Pane); known && !running {
			forgetBadge()
		}
	}
	return 0
}

// slkInPane reports whether slk is the pane's foreground process. known is
// false when that cannot be told: herdr failed (a passing error must never
// take the badge down), or something other than slk and the pane's shell
// is in front, such as an editor slk opened. slk is known gone once the
// shell is back in front, or when the pane no longer exists.
func slkInPane(paneID string) (running, known bool) {
	procs, shellPID, err := paneForeground(paneID)
	if err != nil {
		return false, strings.Contains(err.Error(), "pane_not_found")
	}
	atPrompt := true
	for _, p := range procs {
		if p.Name == "slk" {
			return true, true
		}
		if p.PID != shellPID {
			atPrompt = false
		}
	}
	return false, atPrompt && shellPID > 0
}

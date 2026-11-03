package main

import (
	"io"
	"os"
)

// callingWorkspace is the workspace holding the calling pane. The pane
// lookup follows a pane that was moved; HERDR_WORKSPACE_ID is the fallback.
func callingWorkspace() string {
	if os.Getenv("HERDR_PANE_ID") != "" {
		if pane, err := currentPane(); err == nil && pane.WorkspaceID != "" {
			return pane.WorkspaceID
		}
	}
	return os.Getenv("HERDR_WORKSPACE_ID")
}

// cmdStatus is slk's status_command (and, with zero counts, `clear`). It
// always exits 0: a herdr error must not look like a failure to slk.
func cmdStatus(unread, other string, stderr io.Writer) int {
	if !inHerdr() {
		return 0
	}
	ws := callingWorkspace()
	if ws == "" {
		warn(stderr, "status: cannot tell which herdr workspace holds slk")
		return 0
	}
	value := formatUnread(unread, other)
	if oldWS, _, ok := rememberedBadge(); ok && oldWS != ws {
		// The pane moved: the old workspace may already be gone.
		_ = setBadge(oldWS, "")
	}
	if err := setBadge(ws, value); err != nil {
		warn(stderr, "status: herdr rejected the unread report for %s: %v", ws, err)
		return 0
	}
	if err := rememberBadge(ws, value); err != nil {
		warn(stderr, "status: could not remember the badge: %v", err)
	}
	return 0
}

// restoreBadge puts a remembered badge back on the workspace that runs slk
// now, or forgets it when slk is not running. herdr drops workspace tokens
// on restart, and slk only reports again on the next unread change.
func restoreBadge() {
	_, value, ok := rememberedBadge()
	if !ok {
		return
	}
	if pane, found := findSlkPane(); found {
		if setBadge(pane.WorkspaceID, value) == nil {
			_ = rememberBadge(pane.WorkspaceID, value)
			return
		}
	}
	_ = rememberBadge("", "")
}

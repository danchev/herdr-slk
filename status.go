package main

import (
	"io"
	"os"
)

// callingPane is the pane slk runs in and the workspace holding it. The
// pane lookup follows a pane that was moved (herdr resolves the old id in
// HERDR_PANE_ID as an alias, and answers with the current one);
// HERDR_WORKSPACE_ID, with no pane, is the fallback.
func callingPane() (pane, ws string) {
	if os.Getenv("HERDR_PANE_ID") != "" {
		if p, err := currentPane(); err == nil && p.WorkspaceID != "" {
			return p.PaneID, p.WorkspaceID
		}
	}
	return "", os.Getenv("HERDR_WORKSPACE_ID")
}

// cmdStatus is slk's status_command (and, with zero counts, `clear`). It
// always exits 0: a herdr error must not look like a failure to slk.
func cmdStatus(unread, other string, stderr io.Writer) int {
	if !inHerdr() {
		return 0
	}
	pane, ws := callingPane()
	if ws == "" {
		warn(stderr, "status: cannot tell which herdr workspace holds slk")
		return 0
	}
	value := formatUnread(unread, other)
	if old, ok := loadBadge(); ok && old.WS != ws {
		// The pane moved: the old workspace may already be gone.
		_ = setBadge(old.WS, "")
	}
	if err := setBadge(ws, value); err != nil {
		warn(stderr, "status: herdr rejected the unread report for %s: %v", ws, err)
		return 0
	}
	if err := saveBadge(badgeState{WS: ws, Value: value, Pane: pane}); err != nil {
		warn(stderr, "status: could not remember the badge: %v", err)
	}
	return 0
}

// restoreBadge puts a remembered badge back on the workspace that runs slk
// now, or forgets it when slk is not running. herdr drops workspace tokens
// on restart, and slk only reports again on the next unread change.
func restoreBadge() {
	b, ok := loadBadge()
	if !ok {
		return
	}
	pane, found, err := findSlkPane()
	if err != nil {
		// Keep the badge for the next start: slk may well be running.
		return
	}
	if found {
		if setBadge(pane.WorkspaceID, b.Value) == nil {
			_ = saveBadge(badgeState{WS: pane.WorkspaceID, Value: b.Value, Pane: pane.PaneID})
			return
		}
	}
	_ = saveBadge(badgeState{})
}

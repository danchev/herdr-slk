# shellcheck shell=bash
# `slk-herdr status` is slk's status_command: it mirrors slk's unread state
# into the slk_unread token of the herdr workspace that holds slk.

slk_status() { # pane_id unread other_unread
	report_unread "$@"
}

test_status_shows_active_and_other_unreads() {
	local ws
	ws="$(new_workspace slack)"
	slk_status "$(jq -r .root_pane.pane_id <<<"$ws")" 3 1
	assert_eq "$(workspace_token "$(jq -r .workspace.workspace_id <<<"$ws")")" "3 +1" token
}

test_status_shows_only_active_unreads() {
	local ws
	ws="$(new_workspace slack)"
	slk_status "$(jq -r .root_pane.pane_id <<<"$ws")" 3 0
	assert_eq "$(workspace_token "$(jq -r .workspace.workspace_id <<<"$ws")")" "3" token
}

test_status_shows_only_other_unreads() {
	local ws
	ws="$(new_workspace slack)"
	slk_status "$(jq -r .root_pane.pane_id <<<"$ws")" 0 2
	assert_eq "$(workspace_token "$(jq -r .workspace.workspace_id <<<"$ws")")" "+2" token
}

test_status_clears_token_when_all_read() {
	local ws pane
	ws="$(new_workspace slack)"
	pane="$(jq -r .root_pane.pane_id <<<"$ws")"
	slk_status "$pane" 3 1
	slk_status "$pane" 0 0
	assert_eq "$(workspace_token "$(jq -r .workspace.workspace_id <<<"$ws")")" "" token
}

test_status_counts_non_numeric_values_as_zero() {
	local ws
	ws="$(new_workspace slack)"
	slk_status "$(jq -r .root_pane.pane_id <<<"$ws")" "abc" 2
	assert_eq "$(workspace_token "$(jq -r .workspace.workspace_id <<<"$ws")")" "+2" token
}

test_status_targets_the_slk_workspace_not_the_focused_one() {
	local focused slack
	slack="$(new_workspace slack --no-focus)"
	focused="$(new_workspace work --focus)"
	slk_status "$(jq -r .root_pane.pane_id <<<"$slack")" 4 0
	assert_eq "$(workspace_token "$(jq -r .workspace.workspace_id <<<"$slack")")" "4" "slk workspace token"
	assert_eq "$(workspace_token "$(jq -r .workspace.workspace_id <<<"$focused")")" "" "focused workspace token"
}

test_status_falls_back_to_workspace_id_when_pane_is_unknown() {
	local slack
	slack="$(new_workspace slack --no-focus)"
	new_workspace work --focus >/dev/null
	HERDR_ENV=1 HERDR_PANE_ID="w999:p9" HERDR_WORKSPACE_ID="$(jq -r .workspace.workspace_id <<<"$slack")" \
		SLK_UNREAD=5 SLK_OTHER_UNREAD=0 "$SCRIPT" status
	assert_eq "$(workspace_token "$(jq -r .workspace.workspace_id <<<"$slack")")" "5" token
}

test_status_does_nothing_outside_herdr() {
	local ws out
	ws="$(new_workspace slack)"
	out="$(env -u HERDR_ENV HERDR_PANE_ID="$(jq -r .root_pane.pane_id <<<"$ws")" \
		SLK_UNREAD=3 SLK_OTHER_UNREAD=0 "$SCRIPT" status 2>&1)"
	assert_eq "$out" "" output
	assert_eq "$(workspace_token "$(jq -r .workspace.workspace_id <<<"$ws")")" "" token
}

test_status_exits_zero_when_herdr_rejects_the_report() {
	local err rc=0
	err="$(HERDR_ENV=1 HERDR_WORKSPACE_ID="w999" SLK_UNREAD=1 SLK_OTHER_UNREAD=0 \
		"$SCRIPT" status 2>&1 >/dev/null)" || rc=$?
	assert_eq "$rc" "0" "exit code"
	assert_contains "$err" "slk-herdr" stderr
}

test_status_remembers_the_badge_in_the_state_dir() {
	local ws
	ws="$(new_workspace slack)"
	slk_status "$(jq -r .root_pane.pane_id <<<"$ws")" 3 1
	assert_eq "$(sed -n 1p "$BADGE_FILE")" "$(jq -r .workspace.workspace_id <<<"$ws") 3 +1" badge
	assert_eq "$(sed -n 2p "$BADGE_FILE")" "$(jq -r .root_pane.pane_id <<<"$ws")" "badge pane"
}

test_status_forgets_the_badge_when_all_read() {
	local ws pane
	ws="$(new_workspace slack)"
	pane="$(jq -r .root_pane.pane_id <<<"$ws")"
	slk_status "$pane" 3 1
	slk_status "$pane" 0 0
	[[ ! -e "$BADGE_FILE" ]] || fail "badge file still exists: $(cat "$BADGE_FILE")"
}

test_status_moves_the_badge_with_the_pane() {
	local slack other pane
	slack="$(new_workspace slack)"
	other="$(new_workspace other --no-focus)"
	pane="$(jq -r .root_pane.pane_id <<<"$slack")"
	slk_status "$pane" 3 0
	herdr pane move "$pane" --new-tab --workspace "$(jq -r .workspace.workspace_id <<<"$other")" >/dev/null
	# slk keeps its launch-time HERDR_PANE_ID; herdr resolves it as an alias.
	slk_status "$pane" 3 0
	assert_eq "$(workspace_token "$(jq -r .workspace.workspace_id <<<"$other")")" "3" "new workspace token"
	assert_eq "$(workspace_token "$(jq -r .workspace.workspace_id <<<"$slack")")" "" "old workspace token"
	assert_eq "$(sed -n 2p "$BADGE_FILE")" "$(herdr pane list | jq -r --arg w "$(jq -r .workspace.workspace_id <<<"$other")" \
		'[.result.panes[] | select(.workspace_id == $w)] | last | .pane_id')" "badge pane after the move"
}

test_status_from_the_stable_copy_keeps_state_next_to_itself() {
	local ws
	ws="$(new_workspace slack)"
	XDG_CONFIG_HOME="$TEST_TMP/xdg" run_plugin setup >/dev/null
	# slk runs the stable copy without HERDR_PLUGIN_STATE_DIR.
	env -u HERDR_PLUGIN_STATE_DIR HERDR_ENV=1 HERDR_PANE_ID="$(jq -r .root_pane.pane_id <<<"$ws")" \
		SLK_UNREAD=1 SLK_OTHER_UNREAD=0 "$STATE_DIR/slk-herdr" status
	assert_eq "$(sed -n 1p "$BADGE_FILE")" "$(jq -r .workspace.workspace_id <<<"$ws") 1" badge
}

test_clear_removes_the_badge() {
	local ws pane
	ws="$(new_workspace slack)"
	pane="$(jq -r .root_pane.pane_id <<<"$ws")"
	slk_status "$pane" 3 1
	HERDR_ENV=1 HERDR_PLUGIN_STATE_DIR="$STATE_DIR" HERDR_PANE_ID="$pane" "$SCRIPT" clear
	assert_eq "$(workspace_token "$(jq -r .workspace.workspace_id <<<"$ws")")" "" token
	[[ ! -e "$BADGE_FILE" ]] || fail "badge file still exists"
}

test_status_logs_herdr_errors_to_the_state_dir() {
	HERDR_ENV=1 HERDR_PLUGIN_STATE_DIR="$STATE_DIR" HERDR_WORKSPACE_ID="w999" \
		SLK_UNREAD=1 SLK_OTHER_UNREAD=0 "$SCRIPT" status 2>/dev/null
	assert_contains "$(cat "$STATE_DIR/slk-herdr.log")" "workspace_not_found" log
}

test_status_finds_herdr_through_the_recorded_path_when_not_on_PATH() {
	local ws pane
	ws="$(new_workspace slack)"
	pane="$(jq -r .root_pane.pane_id <<<"$ws")"
	command -v herdr >"$STATE_DIR/herdr-bin"
	PATH="$TEST_TMP/empty-bin" HERDR_ENV=1 HERDR_PLUGIN_STATE_DIR="$STATE_DIR" \
		HERDR_PANE_ID="$pane" SLK_UNREAD=4 SLK_OTHER_UNREAD=0 "$SCRIPT" status
	assert_eq "$(workspace_token "$(jq -r .workspace.workspace_id <<<"$ws")")" "4" token
}

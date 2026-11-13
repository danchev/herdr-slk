# shellcheck shell=bash
# `slk-herdr event` is the manifest's event hook. It moves the badge with
# slk's pane and takes it down once slk is gone. The events are built in
# the shape herdr 0.9.5 passes in HERDR_PLUGIN_EVENT_JSON.

# Runs the hook the way herdr runs it for an event.
send_event() { # event_name data_json
	HERDR_ENV=1 HERDR_PLUGIN_STATE_DIR="$STATE_DIR" \
		HERDR_PLUGIN_EVENT="$1" \
		HERDR_PLUGIN_EVENT_JSON="$(jq -cn --arg e "${1//./_}" --argjson d "$2" '{event: $e, data: $d}')" \
		"$SCRIPT" event
}

# A slack workspace whose root pane reported 3 unread; prints its JSON.
slack_with_badge() {
	local ws
	ws="$(new_workspace slack --no-focus)"
	report_unread "$(jq -r .root_pane.pane_id <<<"$ws")" 3 0 >/dev/null
	echo "$ws"
}

test_status_remembers_the_slk_pane() {
	local ws pane
	ws="$(slack_with_badge)"
	pane="$(jq -r .root_pane.pane_id <<<"$ws")"
	assert_eq "$(sed -n 2p "$BADGE_FILE")" "$pane" "remembered pane"
}

test_pane_exited_clears_the_badge_of_the_slk_pane() {
	local ws wsid pane
	ws="$(slack_with_badge)"
	wsid="$(jq -r .workspace.workspace_id <<<"$ws")"
	pane="$(jq -r .root_pane.pane_id <<<"$ws")"
	send_event pane.exited "$(jq -cn --arg p "$pane" --arg w "$wsid" '{type: "pane_exited", pane_id: $p, workspace_id: $w}')"
	badge_cleared "$wsid" || fail "badge still set"
	[[ ! -e "$BADGE_FILE" ]] || fail "badge file left behind"
}

test_pane_closed_clears_the_badge_of_the_slk_pane() {
	local ws wsid pane
	ws="$(slack_with_badge)"
	wsid="$(jq -r .workspace.workspace_id <<<"$ws")"
	pane="$(jq -r .root_pane.pane_id <<<"$ws")"
	send_event pane.closed "$(jq -cn --arg p "$pane" --arg w "$wsid" '{type: "pane_closed", pane_id: $p, workspace_id: $w}')"
	badge_cleared "$wsid" || fail "badge still set"
}

test_another_pane_exiting_keeps_the_badge() {
	local ws wsid
	ws="$(slack_with_badge)"
	wsid="$(jq -r .workspace.workspace_id <<<"$ws")"
	send_event pane.exited "$(jq -cn --arg w "$wsid" '{type: "pane_exited", pane_id: "w99:p9", workspace_id: $w}')"
	assert_eq "$(workspace_token "$wsid")" "3" token
}

test_workspace_closed_forgets_the_badge() {
	local ws wsid
	ws="$(slack_with_badge)"
	wsid="$(jq -r .workspace.workspace_id <<<"$ws")"
	herdr workspace close "$wsid" >/dev/null
	send_event workspace.closed "$(jq -cn --arg w "$wsid" '{type: "workspace_closed", workspace_id: $w}')"
	[[ ! -e "$BADGE_FILE" ]] || fail "badge file left behind"
}

test_another_workspace_closing_keeps_the_badge() {
	local ws wsid
	ws="$(slack_with_badge)"
	wsid="$(jq -r .workspace.workspace_id <<<"$ws")"
	send_event workspace.closed '{"type": "workspace_closed", "workspace_id": "w99"}'
	assert_eq "$(workspace_token "$wsid")" "3" token
	[[ -e "$BADGE_FILE" ]] || fail "badge forgotten"
}

test_pane_moved_moves_the_badge_to_the_new_workspace() {
	local ws wsid pane work workid moved
	ws="$(slack_with_badge)"
	wsid="$(jq -r .workspace.workspace_id <<<"$ws")"
	pane="$(jq -r .root_pane.pane_id <<<"$ws")"
	# A second pane, so moving the first leaves the slack workspace open.
	herdr pane split "$pane" --direction right >/dev/null
	work="$(new_workspace work --no-focus)"
	workid="$(jq -r .workspace.workspace_id <<<"$work")"
	moved="$(herdr pane move "$pane" --workspace "$workid" --new-tab | jq -c '.result.move_result.pane')"
	send_event pane.moved "$(jq -cn --arg p "$pane" --arg w "$wsid" --argjson m "$moved" \
		'{type: "pane_moved", previous_pane_id: $p, previous_workspace_id: $w, pane: $m}')"
	assert_eq "$(workspace_token "$workid")" "3" "new workspace token"
	assert_eq "$(workspace_token "$wsid")" "" "old workspace token"
	assert_eq "$(sed -n 2p "$BADGE_FILE")" "$(jq -r .pane_id <<<"$moved")" "remembered pane"
}

test_another_pane_moving_keeps_the_badge() {
	local ws wsid work
	ws="$(slack_with_badge)"
	wsid="$(jq -r .workspace.workspace_id <<<"$ws")"
	work="$(new_workspace work --no-focus)"
	send_event pane.moved "$(jq -cn --arg w "$wsid" --argjson m "$(jq -c '.root_pane' <<<"$work")" \
		'{type: "pane_moved", previous_pane_id: "w99:p9", previous_workspace_id: $w, pane: $m}')"
	assert_eq "$(workspace_token "$wsid")" "3" token
}

test_focus_change_clears_the_badge_once_slk_quit() {
	local ws wsid pane
	ws="$(slack_with_badge)"
	wsid="$(jq -r .workspace.workspace_id <<<"$ws")"
	pane="$(jq -r .root_pane.pane_id <<<"$ws")"
	# The pane runs a shell, not slk: slk quit and left its shell behind.
	send_event pane.focused "$(jq -cn --arg p "$pane" --arg w "$wsid" '{type: "pane_focused", pane_id: $p, workspace_id: $w}')"
	badge_cleared "$wsid" || fail "badge still set"
}

test_focus_change_keeps_the_badge_while_slk_runs() {
	local ws wsid pane
	ws="$(new_workspace slack --no-focus)"
	wsid="$(jq -r .workspace.workspace_id <<<"$ws")"
	pane="$(jq -r .root_pane.pane_id <<<"$ws")"
	start_demo_slk "$pane"
	report_unread "$pane" 3 0
	send_event pane.focused "$(jq -cn --arg w "$wsid" '{type: "pane_focused", pane_id: "w99:p9", workspace_id: $w}')"
	assert_eq "$(workspace_token "$wsid")" "3" token
}

test_focus_change_clears_the_badge_when_the_slk_pane_is_gone() {
	local ws wsid
	ws="$(slack_with_badge)"
	wsid="$(jq -r .workspace.workspace_id <<<"$ws")"
	# A badge remembered on a pane that no longer exists.
	printf '%s 3\nw99:p9\n' "$wsid" >"$BADGE_FILE"
	send_event pane.focused '{"type": "pane_focused", "pane_id": "w99:p1", "workspace_id": "w99"}'
	badge_cleared "$wsid" || fail "badge still set"
}

test_events_without_a_badge_do_nothing() {
	local out
	out="$(send_event pane.focused '{"type": "pane_focused", "pane_id": "w1:p1", "workspace_id": "w1"}' 2>&1)"
	assert_eq "$out" "" output
}

test_a_0_0_1_badge_file_without_a_pane_is_still_read() {
	local ws wsid
	ws="$(new_workspace slack --no-focus)"
	wsid="$(jq -r .workspace.workspace_id <<<"$ws")"
	herdr workspace report-metadata "$wsid" --source plugin.slk --token slk_unread=5 >/dev/null
	printf '%s 5\n' "$wsid" >"$BADGE_FILE"
	send_event workspace.closed "$(jq -cn --arg w "$wsid" '{type: "workspace_closed", workspace_id: $w}')"
	[[ ! -e "$BADGE_FILE" ]] || fail "badge file left behind"
}

test_focus_change_keeps_the_badge_while_another_program_is_in_front() {
	local ws wsid pane
	ws="$(slack_with_badge)"
	wsid="$(jq -r .workspace.workspace_id <<<"$ws")"
	pane="$(jq -r .root_pane.pane_id <<<"$ws")"
	# Not slk and not the shell: eg. an editor slk opened for a message.
	herdr pane run "$pane" "sleep 30" >/dev/null
	wait_for pane_busy "$pane"
	send_event pane.focused "$(jq -cn --arg w "$wsid" '{type: "pane_focused", pane_id: "w99:p9", workspace_id: $w}')"
	assert_eq "$(workspace_token "$wsid")" "3" token
}

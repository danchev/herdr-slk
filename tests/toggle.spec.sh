# shellcheck shell=bash
# `slk-herdr toggle` jumps to the tab running slk, back to where you were, or
# starts slk in a new `slack` workspace.
#
# slk is the real binary in its offline demo mode, set through the plugin's
# slk-command config file.

use_demo_slk() {
	rm -rf "$TEST_TMP/state" "$TEST_TMP/config"
	mkdir -p "$TEST_TMP/state" "$TEST_TMP/config"
	echo "slk --demo" >"$TEST_TMP/config/slk-command"
}

# The plugin action, invoked from whichever pane is focused.
toggle() {
	run_plugin toggle
}

return_tab() {
	cat "$TEST_TMP/state/return-tab" 2>/dev/null
}

test_toggle_focuses_the_tab_running_slk() {
	local slack work
	use_demo_slk
	slack="$(new_workspace slack --no-focus)"
	start_demo_slk "$(jq -r .root_pane.pane_id <<<"$slack")"
	work="$(new_workspace work --focus)"
	toggle
	assert_eq "$(current_pane)" "$(jq -r .root_pane.pane_id <<<"$slack")" "focused pane"
	assert_eq "$(workspace_count)" "2" "workspace count"
	assert_eq "$(return_tab)" "$(jq -r .tab.tab_id <<<"$work")" "saved return tab"
}

test_toggle_skips_panes_that_do_not_run_slk() {
	local slack work
	use_demo_slk
	slack="$(new_workspace slack --no-focus)"
	start_demo_slk "$(jq -r .root_pane.pane_id <<<"$slack")"
	work="$(new_workspace work --focus)"
	herdr pane split "$(jq -r .root_pane.pane_id <<<"$work")" --direction right --no-focus >/dev/null
	toggle
	assert_eq "$(current_pane)" "$(jq -r .root_pane.pane_id <<<"$slack")" "focused pane"
}

test_toggle_from_slk_returns_to_the_saved_tab() {
	local slack work
	use_demo_slk
	slack="$(new_workspace slack --no-focus)"
	start_demo_slk "$(jq -r .root_pane.pane_id <<<"$slack")"
	work="$(new_workspace work --focus)"
	toggle
	toggle
	assert_eq "$(current_tab)" "$(jq -r .tab.tab_id <<<"$work")" "focused tab"
}

test_toggle_from_slk_without_a_saved_tab_stays_put() {
	local slack
	use_demo_slk
	new_workspace work --no-focus >/dev/null
	slack="$(new_workspace slack --focus)"
	start_demo_slk "$(jq -r .root_pane.pane_id <<<"$slack")"
	toggle
	assert_eq "$(current_pane)" "$(jq -r .root_pane.pane_id <<<"$slack")" "focused pane"
}

test_toggle_from_slk_stays_put_when_the_saved_tab_is_gone() {
	local slack
	use_demo_slk
	slack="$(new_workspace slack --focus)"
	start_demo_slk "$(jq -r .root_pane.pane_id <<<"$slack")"
	echo "w999:t9" >"$TEST_TMP/state/return-tab"
	toggle
	assert_eq "$(current_pane)" "$(jq -r .root_pane.pane_id <<<"$slack")" "focused pane"
}

test_toggle_starts_slk_in_a_slack_workspace_when_not_running() {
	local work slack_ws pane
	use_demo_slk
	work="$(new_workspace work --focus)"
	toggle
	slack_ws="$(herdr workspace list | jq -c '[.result.workspaces[] | select(.label == "slack")]')"
	assert_eq "$(jq length <<<"$slack_ws")" "1" "slack workspaces"
	assert_eq "$(jq -r '.[0].focused' <<<"$slack_ws")" "true" "slack workspace focused"
	pane="$(current_pane)"
	wait_for pane_runs_slk "$pane"
	assert_eq "$(return_tab)" "$(jq -r .tab.tab_id <<<"$work")" "saved return tab"
}

test_toggle_clears_a_stale_badge_when_slk_is_not_running() {
	local work ws
	use_demo_slk
	work="$(new_workspace work --focus)"
	ws="$(jq -r .workspace.workspace_id <<<"$work")"
	report_unread "$(jq -r .root_pane.pane_id <<<"$work")" 2 0
	assert_eq "$(workspace_token "$ws")" "2" "token before"
	toggle
	assert_eq "$(workspace_token "$ws")" "" "token after"
	[[ ! -e "$BADGE_FILE" ]] || fail "badge file still exists"
}

test_quitting_slk_started_by_toggle_clears_the_badge() {
	local pane ws
	use_demo_slk
	new_workspace work --focus >/dev/null
	toggle
	pane="$(current_pane)"
	ws="$(herdr pane current | jq -r '.result.pane.workspace_id')"
	wait_for slk_ready "$pane"
	report_unread "$pane" 2 0
	assert_eq "$(workspace_token "$ws")" "2" "token while running"
	herdr pane send-keys "$pane" ctrl+c >/dev/null
	sleep 1
	herdr pane send-keys "$pane" enter >/dev/null
	wait_for badge_cleared "$ws"
}

test_toggle_after_quitting_slk_reuses_the_slack_workspace() {
	local work pane first
	use_demo_slk
	work="$(new_workspace work --focus)"
	toggle
	pane="$(current_pane)"
	first="$(herdr pane current | jq -r '.result.pane.workspace_id')"
	wait_for slk_ready "$pane"
	herdr pane send-keys "$pane" ctrl+c >/dev/null
	sleep 1
	herdr pane send-keys "$pane" enter >/dev/null
	wait_for pane_at_prompt "$pane"
	toggle
	wait_for pane_runs_slk "$(current_pane)"
	assert_eq "$(workspace_count)" "2" "workspaces"
	assert_eq "$(herdr pane current | jq -r '.result.pane.workspace_id')" "$first" "slk's workspace"
	assert_eq "$(return_tab)" "$(jq -r .tab.tab_id <<<"$work")" "saved return tab"
}

test_toggle_does_not_start_slk_when_herdr_cannot_list_panes() {
	local out rc=0
	use_demo_slk
	new_workspace work --focus >/dev/null
	echo "w1 3" >"$BADGE_FILE"
	flaky_herdr
	out="$(HERDR_BIN_PATH="$TEST_TMP/flaky-herdr" run_plugin toggle 2>&1)" || rc=$?
	assert_eq "$rc" "1" "exit code"
	assert_contains "$out" "no answer" "warning"
	assert_eq "$(workspace_count)" "1" "workspaces"
	[[ -e "$BADGE_FILE" ]] || fail "the badge was forgotten"
}

test_toggle_leaves_a_workspace_herdr_named_slack_after_its_folder() {
	local repo ws
	use_demo_slk
	mkdir -p "$TEST_TMP/slack"
	repo="$(herdr workspace create --cwd "$TEST_TMP/slack" --focus | jq -c .result)"
	ws="$(jq -r .workspace.workspace_id <<<"$repo")"
	assert_eq "$(herdr workspace get "$ws" | jq -r .result.workspace.label)" "slack" "automatic label"
	toggle
	assert_eq "$(workspace_count)" "2" "workspaces"
	wait_for pane_runs_slk "$(current_pane)"
}

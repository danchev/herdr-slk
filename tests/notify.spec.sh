# shellcheck shell=bash
# `slk-herdr notify` is slk's notify_command: a herdr toast, falling back to
# an OS notification when herdr cannot show one.
#
# The test session has no attached client, so herdr answers every toast with
# `no_foreground_client` and the fallback path runs. bare_path leaves no OS
# notifier on PATH, so the fallback's last resort (stderr) is what we observe.
# The herdr toast and osascript/notify-send are checked by hand.

test_notify_falls_back_when_herdr_has_no_client() {
	local ws pane err
	# slk's tab is not the active one, so the toast is not skipped.
	ws="$(new_workspace slack --no-focus)"
	new_workspace work --focus >/dev/null
	# Resolved before PATH changes: bash applies PATH=... to the command
	# substitutions of later assignments on the same line.
	pane="$(jq -r .root_pane.pane_id <<<"$ws")"
	err="$(PATH="$(bare_path)" HERDR_ENV=1 HERDR_PANE_ID="$pane" \
		SLK_TITLE="Alice in #general" SLK_BODY="lunch?" \
		"$SCRIPT" notify 2>&1 >/dev/null)"
	assert_eq "$err" "slk: Alice in #general: lunch?" stderr
}

test_notify_falls_back_outside_herdr() {
	local err
	err="$(env -u HERDR_ENV PATH="$(bare_path)" SLK_TITLE="Bob" SLK_BODY="ping" \
		"$SCRIPT" notify 2>&1 >/dev/null)"
	assert_eq "$err" "slk: Bob: ping" stderr
}

test_notify_accepts_a_title_that_looks_like_a_flag() {
	local err
	new_workspace slack >/dev/null
	err="$(PATH="$(bare_path)" HERDR_ENV=1 SLK_TITLE="-x" SLK_BODY="" \
		"$SCRIPT" notify 2>&1 >/dev/null)"
	assert_eq "$err" "slk: -x" stderr
}

test_notify_exits_zero() {
	local rc=0
	PATH="$(bare_path)" HERDR_ENV=1 SLK_TITLE="t" SLK_BODY="b" \
		"$SCRIPT" notify 2>/dev/null || rc=$?
	assert_eq "$rc" "0" "exit code"
}

# Runs `notify` the way slk runs its notify_command from a pane, with no OS
# notifier on PATH, and prints what reached the stderr fallback.
notify_from() { # pane_id title body
	# shellcheck disable=SC2069 # stderr to the caller, stdout dropped
	PATH="$(bare_path)" HERDR_ENV=1 HERDR_PANE_ID="$1" \
		SLK_TITLE="$2" SLK_BODY="$3" "$SCRIPT" notify 2>&1 >/dev/null
}

test_notify_stays_quiet_while_the_slk_tab_is_active() {
	local ws
	ws="$(new_workspace slack --focus)"
	assert_eq "$(notify_from "$(jq -r .root_pane.pane_id <<<"$ws")" "Acme: Alice" "hi")" "" stderr
}

test_notify_falls_back_while_another_tab_is_active() {
	local ws
	ws="$(new_workspace slack --no-focus)"
	new_workspace work --focus >/dev/null
	assert_eq "$(notify_from "$(jq -r .root_pane.pane_id <<<"$ws")" "Acme: Alice" "hi")" "slk: Acme: Alice: hi" stderr
}

test_notify_in_the_active_slk_tab_when_toast_focused_is_show() {
	local ws
	ws="$(new_workspace slack --focus)"
	echo show >"$TEST_TMP/config/toast-focused"
	# slk's hooks find the config dir through the file setup records.
	echo "$TEST_TMP/config" >"$STATE_DIR/config-dir"
	assert_eq "$(notify_from "$(jq -r .root_pane.pane_id <<<"$ws")" "Acme: Alice" "hi")" "slk: Acme: Alice: hi" stderr
}

test_setup_records_the_plugin_config_dir() {
	XDG_CONFIG_HOME="$TEST_TMP/xdg" run_plugin setup >/dev/null
	assert_eq "$(cat "$STATE_DIR/config-dir")" "$TEST_TMP/config" "config-dir"
}

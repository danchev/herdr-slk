# shellcheck shell=bash
# `slk-herdr notify` is slk's notify_command: a herdr toast, falling back to
# an OS notification when herdr cannot show one.
#
# The test session has no attached client, so herdr answers every toast with
# `no_foreground_client` and the fallback path runs. bare_path leaves no OS
# notifier on PATH, so the fallback's last resort (stderr) is what we observe.
# The herdr toast and osascript/notify-send are checked by hand.

test_notify_falls_back_when_herdr_has_no_client() {
	local ws err
	ws="$(new_workspace slack)"
	err="$(PATH="$(bare_path)" HERDR_ENV=1 HERDR_PANE_ID="$(jq -r .root_pane.pane_id <<<"$ws")" \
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

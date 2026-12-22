# shellcheck shell=bash
# `slk-herdr setup` copies the script to the plugin state dir and wires it
# into slk's config.toml. `slk-herdr startup` refreshes that copy.

SLK_CONFIG="$TEST_TMP/xdg/slk/config.toml"
STABLE="$TEST_TMP/state/slk-herdr"
WANT_STATUS="status_command = '\"$STABLE\" status'"
WANT_NOTIFY="notify_command = '\"$STABLE\" notify'"

setup_plugin() {
	rm -rf "$TEST_TMP/state" "$TEST_TMP/xdg"
	mkdir -p "$TEST_TMP/state" "$(dirname "$SLK_CONFIG")"
}

run_setup() {
	XDG_CONFIG_HOME="$TEST_TMP/xdg" run_plugin setup
}

backups() {
	find "$(dirname "$SLK_CONFIG")" -name 'config.toml.bak.*' | wc -l | tr -d ' '
}

test_setup_installs_an_executable_copy_in_the_state_dir() {
	setup_plugin
	run_setup >/dev/null
	[[ -x "$STABLE" ]] || fail "$STABLE is not executable"
	cmp -s "$STABLE" "$SCRIPT" || fail "$STABLE differs from $SCRIPT"
}

test_setup_creates_the_slk_config_when_missing() {
	setup_plugin
	run_setup >/dev/null
	assert_eq "$(cat "$SLK_CONFIG")" "[notifications]
$WANT_STATUS
$WANT_NOTIFY" config
	assert_eq "$(backups)" "0" backups
}

test_setup_adds_keys_inside_the_existing_notifications_section() {
	setup_plugin
	printf '%s\n' 'theme = "dracula"' '' '[notifications]' 'enabled = true' '' '[sidebar]' 'width = 30' >"$SLK_CONFIG"
	run_setup >/dev/null
	assert_eq "$(cat "$SLK_CONFIG")" "theme = \"dracula\"

[notifications]
$WANT_STATUS
$WANT_NOTIFY
enabled = true

[sidebar]
width = 30" config
}

test_setup_appends_the_notifications_section_when_absent() {
	setup_plugin
	printf '%s\n' '[sidebar]' 'width = 30' >"$SLK_CONFIG"
	run_setup >/dev/null
	assert_eq "$(cat "$SLK_CONFIG")" "[sidebar]
width = 30

[notifications]
$WANT_STATUS
$WANT_NOTIFY" config
}

test_setup_backs_up_the_config_before_changing_it() {
	local original='[sidebar]
width = 30'
	setup_plugin
	echo "$original" >"$SLK_CONFIG"
	run_setup >/dev/null
	assert_eq "$(backups)" "1" backups
	assert_eq "$(cat "$(dirname "$SLK_CONFIG")"/config.toml.bak.*)" "$original" backup
}

test_setup_is_idempotent() {
	local first out
	setup_plugin
	printf '%s\n' '[notifications]' 'enabled = true' >"$SLK_CONFIG"
	run_setup >/dev/null
	first="$(cat "$SLK_CONFIG")"
	out="$(run_setup)"
	assert_eq "$(cat "$SLK_CONFIG")" "$first" config
	assert_eq "$(backups)" "1" backups
	assert_contains "$out" "already wired" output
}

test_setup_keeps_a_different_existing_value_and_reports_it() {
	local out
	setup_plugin
	printf '%s\n' '[notifications]' "status_command = 'my-bar'" >"$SLK_CONFIG"
	out="$(run_setup)"
	assert_eq "$(cat "$SLK_CONFIG")" "[notifications]
$WANT_NOTIFY
status_command = 'my-bar'" config
	assert_contains "$out" "status_command" output
	assert_contains "$out" "conflict" output
}

test_setup_sees_a_dotted_key_in_the_root_table() {
	local out
	setup_plugin
	printf '%s\n' "notifications.notify_command = 'terminal-notifier'" >"$SLK_CONFIG"
	out="$(run_setup)"
	assert_contains "$out" "notify_command" output
	assert_contains "$out" "conflict" output
	# A [notifications] header after a dotted notifications.* key is invalid
	# TOML, so the missing key is added as a dotted key too.
	assert_eq "$(cat "$SLK_CONFIG")" "notifications.$WANT_STATUS
notifications.notify_command = 'terminal-notifier'" config
}

test_setup_ignores_keys_of_other_sections() {
	setup_plugin
	printf '%s\n' '[other]' "status_command = 'x'" >"$SLK_CONFIG"
	run_setup >/dev/null
	assert_contains "$(cat "$SLK_CONFIG")" "[notifications]
$WANT_STATUS" config
}

test_setup_fails_without_a_state_dir() {
	local rc=0
	setup_plugin
	# A copy, because without a state dir the plugin logs next to itself.
	mkdir -p "$TEST_TMP/copy" && cp "$SCRIPT" "$TEST_TMP/copy/slk-herdr"
	env -u HERDR_PLUGIN_STATE_DIR XDG_CONFIG_HOME="$TEST_TMP/xdg" HERDR_ENV=1 \
		"$TEST_TMP/copy/slk-herdr" setup >/dev/null 2>&1 || rc=$?
	assert_eq "$rc" "1" "exit code"
	[[ ! -e "$SLK_CONFIG" ]] || fail "config was written"
}

test_startup_refreshes_an_existing_copy() {
	setup_plugin
	echo "stale" >"$STABLE"
	run_plugin startup
	cmp -s "$STABLE" "$SCRIPT" || fail "$STABLE was not refreshed"
}

test_startup_does_nothing_before_setup() {
	setup_plugin
	run_plugin startup
	[[ ! -e "$STABLE" ]] || fail "startup created $STABLE"
}

test_startup_restores_the_badge_to_the_workspace_running_slk() {
	local slack ws
	setup_plugin
	slack="$(new_workspace slack)"
	ws="$(jq -r .workspace.workspace_id <<<"$slack")"
	start_demo_slk "$(jq -r .root_pane.pane_id <<<"$slack")"
	# A restart drops herdr's tokens; the cached workspace id may be stale too.
	echo "w999 3 +1" >"$BADGE_FILE"
	run_plugin startup
	assert_eq "$(workspace_token "$ws")" "3 +1" token
	assert_eq "$(sed -n 1p "$BADGE_FILE")" "$ws 3 +1" badge
	assert_eq "$(sed -n 2p "$BADGE_FILE")" "$(jq -r .root_pane.pane_id <<<"$slack")" "badge pane"
}

test_startup_forgets_the_badge_when_slk_is_not_running() {
	local ws
	setup_plugin
	ws="$(new_workspace slack)"
	echo "$(jq -r .workspace.workspace_id <<<"$ws") 3 +1" >"$BADGE_FILE"
	run_plugin startup
	[[ ! -e "$BADGE_FILE" ]] || fail "badge file still exists"
	assert_eq "$(workspace_token "$(jq -r .workspace.workspace_id <<<"$ws")")" "" token
}

run_unwire() {
	XDG_CONFIG_HOME="$TEST_TMP/xdg" run_plugin unwire
}

test_unwire_removes_the_keys_setup_added() {
	setup_plugin
	printf '%s\n' '[notifications]' 'enabled = true' '' '[sidebar]' 'width = 30' >"$SLK_CONFIG"
	run_setup >/dev/null
	run_unwire >/dev/null
	assert_eq "$(cat "$SLK_CONFIG")" "[notifications]
enabled = true

[sidebar]
width = 30" config
	assert_eq "$(backups)" "2" backups
}

test_unwire_keeps_a_key_set_to_something_else() {
	local out
	setup_plugin
	printf '%s\n' '[notifications]' "status_command = 'my-bar'" "$WANT_NOTIFY" >"$SLK_CONFIG"
	out="$(run_unwire)"
	assert_eq "$(cat "$SLK_CONFIG")" "[notifications]
status_command = 'my-bar'" config
	assert_contains "$out" "status_command" output
}

test_unwire_removes_dotted_keys_too() {
	setup_plugin
	printf '%s\n' "notifications.$WANT_STATUS" "notifications.enabled = true" >"$SLK_CONFIG"
	run_unwire >/dev/null
	assert_eq "$(cat "$SLK_CONFIG")" "notifications.enabled = true" config
}

test_unwire_reports_when_nothing_is_wired() {
	local out
	setup_plugin
	printf '%s\n' '[sidebar]' 'width = 30' >"$SLK_CONFIG"
	out="$(run_unwire)"
	assert_contains "$out" "not wired" output
	assert_eq "$(backups)" "0" backups
}

test_setup_records_the_herdr_path_for_the_hooks() {
	setup_plugin
	HERDR_BIN_PATH="$(command -v herdr)" run_setup >/dev/null
	assert_eq "$(cat "$TEST_TMP/state/herdr-bin")" "$(command -v herdr)" "herdr-bin"
}

test_setup_edits_the_target_of_a_symlinked_config() {
	local real="$TEST_TMP/dotfiles/slk.toml"
	setup_plugin
	mkdir -p "$(dirname "$real")"
	printf '%s\n' '[notifications]' 'enabled = true' >"$real"
	ln -s "$real" "$SLK_CONFIG"
	run_setup >/dev/null
	[[ -L "$SLK_CONFIG" ]] || fail "setup replaced the symlink with a file"
	assert_contains "$(cat "$real")" "$WANT_STATUS" "symlink target"
	run_unwire >/dev/null
	[[ -L "$SLK_CONFIG" ]] || fail "unwire replaced the symlink with a file"
	assert_eq "$(cat "$real")" "[notifications]
enabled = true" "symlink target"
}

test_unwire_removes_a_hook_key_with_a_trailing_comment() {
	setup_plugin
	printf '%s\n' '[notifications]' "$WANT_STATUS # herdr badge" 'enabled = true' >"$SLK_CONFIG"
	run_unwire >/dev/null
	assert_eq "$(cat "$SLK_CONFIG")" "[notifications]
enabled = true" config
}

test_setup_sees_a_commented_hook_key_as_already_wired() {
	local out
	setup_plugin
	printf '%s\n' '[notifications]' "$WANT_STATUS # herdr badge" "$WANT_NOTIFY" >"$SLK_CONFIG"
	out="$(run_setup)"
	assert_contains "$out" "already wired" output
}

test_startup_rerecords_the_herdr_path() {
	setup_plugin
	run_setup >/dev/null
	echo "/old/herdr" >"$TEST_TMP/state/herdr-bin"
	HERDR_BIN_PATH="$(command -v herdr)" run_plugin startup
	assert_eq "$(cat "$TEST_TMP/state/herdr-bin")" "$(command -v herdr)" "herdr-bin"
}

test_a_binary_outside_the_state_dir_does_not_log_next_to_itself() {
	setup_plugin
	mkdir -p "$TEST_TMP/copy" && cp "$SCRIPT" "$TEST_TMP/copy/slk-herdr"
	env -u HERDR_PLUGIN_STATE_DIR HERDR_ENV=1 "$TEST_TMP/copy/slk-herdr" setup >/dev/null 2>&1 || true
	[[ ! -e "$TEST_TMP/copy/slk-herdr.log" ]] || fail "logged next to a binary that is not the stable copy"
}

test_startup_keeps_the_badge_when_herdr_cannot_list_panes() {
	touch "$STATE_DIR/slk-herdr"
	echo "w1 3" >"$BADGE_FILE"
	flaky_herdr
	HERDR_BIN_PATH="$TEST_TMP/flaky-herdr" run_plugin startup
	[[ -e "$BADGE_FILE" ]] || fail "the badge was forgotten"
}

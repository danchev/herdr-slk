# shellcheck shell=bash
# `slk-herdr doctor` is the slk.doctor action. Run outside a herdr plugin
# command (no HERDR_PLUGIN_ID), it prints its report instead of opening the
# doctor popup.

# Runs doctor against slk and herdr configs under $TEST_TMP/xdg.
doctor() {
	XDG_CONFIG_HOME="$TEST_TMP/xdg" HERDR_CONFIG_PATH="$TEST_TMP/xdg/herdr/config.toml" \
		run_plugin doctor "$@" 2>&1
}

# A herdr config with the toggle key and the sidebar badge.
write_herdr_config() {
	mkdir -p "$TEST_TMP/xdg/herdr"
	cat >"$TEST_TMP/xdg/herdr/config.toml" <<-'EOF'
		[[keys.command]]
		key = "prefix+alt+s"
		type = "plugin_action"
		command = "slk.toggle"

		[ui.sidebar.spaces]
		rows = [["state_icon", "workspace", { token = "$slk_unread", fg = "#f38ba8" }]]
	EOF
}

# Wires slk's config through setup and turns notifications on.
wire_slk() {
	mkdir -p "$TEST_TMP/xdg/slk"
	printf '[notifications]\nenabled = true\n' >"$TEST_TMP/xdg/slk/config.toml"
	XDG_CONFIG_HOME="$TEST_TMP/xdg" run_plugin setup >/dev/null
}

test_doctor_flags_a_plugin_that_was_never_set_up() {
	local out
	write_herdr_config
	out="$(doctor)"
	assert_contains "$out" "FAIL  the copy slk's hooks run is missing" report
	assert_contains "$out" "FAIL  status_command is not set" report
	assert_contains "$out" "FAIL  notify_command is not set" report
	assert_contains "$out" "slk.setup" fix
}

test_doctor_is_all_good_once_everything_is_set_up() {
	local out
	write_herdr_config
	wire_slk
	out="$(doctor)"
	assert_contains "$out" "All good." report
	assert_not_contains "$out" "warn" report
	assert_not_contains "$out" "FAIL" report
}

test_doctor_flags_notifications_that_are_off() {
	local out
	write_herdr_config
	wire_slk
	sed -i.orig 's/enabled = true/enabled = false/' "$TEST_TMP/xdg/slk/config.toml"
	out="$(doctor)"
	assert_contains "$out" "warn  slk's notifications are off" report
}

test_doctor_flags_a_missing_key_and_sidebar_badge() {
	local out
	wire_slk
	mkdir -p "$TEST_TMP/xdg/herdr"
	# shellcheck disable=SC2016 # a literal $slk_unread, commented out
	printf '# command = "slk.toggle"\n# { token = "$slk_unread" }\n' >"$TEST_TMP/xdg/herdr/config.toml"
	out="$(doctor)"
	assert_contains "$out" "warn  no key runs slk.toggle" report
	assert_contains "$out" "warn  the Space sidebar does not show \$slk_unread" report
}

test_doctor_flags_a_hook_that_runs_something_else() {
	local out
	write_herdr_config
	mkdir -p "$TEST_TMP/xdg/slk"
	printf "[notifications]\nenabled = true\nnotify_command = 'my-notifier'\n" >"$TEST_TMP/xdg/slk/config.toml"
	XDG_CONFIG_HOME="$TEST_TMP/xdg" run_plugin setup >/dev/null
	out="$(doctor)"
	assert_contains "$out" "warn  notify_command in $TEST_TMP/xdg/slk/config.toml runs something else: 'my-notifier'" report
}

test_doctor_flags_an_slk_command_that_is_not_found() {
	local out
	write_herdr_config
	wire_slk
	echo "/nonexistent/slk --flag" >"$TEST_TMP/config/slk-command"
	out="$(doctor)"
	assert_contains "$out" 'FAIL  slk not found as "/nonexistent/slk"' report
}

test_doctor_flags_an_slk_started_before_its_hooks_changed() {
	local ws out
	write_herdr_config
	ws="$(new_workspace slack)"
	start_demo_slk "$(jq -r .root_pane.pane_id <<<"$ws")"
	sleep 1.1
	wire_slk
	out="$(doctor)"
	assert_contains "$out" "started before its hooks were last changed" report
	assert_contains "$out" "Quit slk and start it again." fix
}

test_doctor_is_happy_with_an_slk_started_after_setup() {
	local ws out
	write_herdr_config
	wire_slk
	sleep 1.1
	ws="$(new_workspace slack)"
	start_demo_slk "$(jq -r .root_pane.pane_id <<<"$ws")"
	out="$(doctor)"
	assert_contains "$out" "started after its hooks were last changed" report
}

test_doctor_reports_recent_warnings_from_the_log() {
	local out
	write_herdr_config
	wire_slk
	echo "$(date -u +%Y-%m-%dT%H:%M:%SZ) notify: herdr said no" >>"$STATE_DIR/slk-herdr.log"
	out="$(doctor)"
	assert_contains "$out" "1 warnings logged in the last day; the last: notify: herdr said no" report
}

test_doctor_pause_prints_the_report_and_waits_for_enter() {
	local out
	write_herdr_config
	out="$(echo | doctor --pause)"
	assert_contains "$out" "slk doctor" report
	assert_contains "$out" "Press Enter to close." prompt
}

test_doctor_exits_zero_with_problems() {
	local rc=0
	doctor >/dev/null || rc=$?
	assert_eq "$rc" "0" "exit code"
}

test_doctor_finds_slk_through_the_login_shell() {
	local bin out
	write_herdr_config
	wire_slk
	# An slk only the login shell's PATH holds, as when launchd starts herdr.
	bin="$TEST_TMP/login-bin"
	mkdir -p "$bin"
	printf '#!/bin/sh\necho "slk 0.33.0 (commit x)"\n' >"$bin/slk"
	# shellcheck disable=SC2016 # $PATH and $@ belong to the fake shell
	printf '#!/bin/sh\nPATH="%s:$PATH"; export PATH\nshift\nexec /bin/sh -c "$@"\n' "$bin" >"$TEST_TMP/login-shell"
	chmod +x "$bin/slk" "$TEST_TMP/login-shell"
	out="$(PATH="$(bare_path):/usr/bin:/bin" SHELL="$TEST_TMP/login-shell" doctor)"
	assert_contains "$out" "ok    slk 0.33.0 at $bin/slk" report
}

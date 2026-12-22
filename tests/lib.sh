# shellcheck shell=bash
# Helpers shared by the spec files. Sourced by tests/run.sh, which exports
# TESTS_DIR, TEST_TMP and the test session's HERDR_SOCKET_PATH.

SCRIPT="$(cd "$TESTS_DIR/.." && pwd)/bin/slk-herdr"

fail() {
	echo "FAIL: $*" >&2
	return 1
}

assert_eq() {
	[[ "$1" == "$2" ]] || fail "${3:-value}: expected [$2], got [$1]"
}

assert_contains() {
	[[ "$1" == *"$2"* ]] || fail "${3:-value}: expected [$1] to contain [$2]"
}

assert_not_contains() {
	[[ "$1" != *"$2"* ]] || fail "${3:-value}: expected [$1] not to contain [$2]"
}

STATE_DIR="$TEST_TMP/state"
# Every run gets a state dir, so the plugin never falls back to writing
# next to the binary in the repo; tests of that fallback unset it.
export HERDR_PLUGIN_STATE_DIR="$STATE_DIR"
# shellcheck disable=SC2034 # used by the spec files
BADGE_FILE="$STATE_DIR/badge"

# Closes every workspace in the test session and empties the plugin dirs
# and the XDG config dir tests point slk and herdr at.
reset_herdr() {
	local ws
	for ws in $(herdr workspace list | jq -r '.result.workspaces[].workspace_id'); do
		herdr workspace close "$ws" >/dev/null
	done
	rm -rf "$STATE_DIR" "$TEST_TMP/config" "$TEST_TMP/xdg"
	mkdir -p "$STATE_DIR" "$TEST_TMP/config"
}

# Runs `status` the way slk runs its status_command from inside a pane.
report_unread() { # pane_id unread other_unread
	HERDR_ENV=1 HERDR_PLUGIN_STATE_DIR="$STATE_DIR" HERDR_PANE_ID="$1" \
		SLK_UNREAD="$2" SLK_OTHER_UNREAD="$3" SLK_WORKSPACE="Demo" SLK_TITLE="slk" \
		"$SCRIPT" status
}

badge_cleared() { # workspace_id
	[[ -z "$(workspace_token "$1")" ]]
}

# Creates a workspace and prints its JSON (workspace, tab and root_pane).
new_workspace() { # label [--focus|--no-focus]
	herdr workspace create --label "$1" --cwd "$TEST_TMP" "${2:---focus}" | jq -c '.result'
}

workspace_token() { # workspace_id
	herdr workspace get "$1" | jq -r '.result.workspace.tokens.slk_unread // ""'
}

current_pane() {
	herdr pane current | jq -r '.result.pane.pane_id'
}

current_tab() {
	herdr pane current | jq -r '.result.pane.tab_id'
}

workspace_count() {
	herdr workspace list | jq '.result.workspaces | length'
}

pane_runs_slk() { # pane_id
	herdr pane process-info --pane "$1" |
		jq -e '.result.process_info.foreground_processes[]? | select(.name == "slk")' >/dev/null
}

# True once slk has drawn its UI, which is when it sets its terminal title.
# Keys sent before that are lost.
slk_ready() { # pane_id
	herdr pane get "$1" | jq -e '.result.pane.terminal_title_stripped // "" | startswith("slk")' >/dev/null
}

# Polls a command until it succeeds, for up to ~15 seconds.
wait_for() {
	local _
	for _ in $(seq 75); do
		"$@" && return 0
		sleep 0.2
	done
	fail "timed out waiting for: $*"
}

# Starts the real slk binary in its offline demo mode in a pane and waits
# until it is the pane's foreground process.
start_demo_slk() { # pane_id
	herdr pane run "$1" "slk --demo" >/dev/null
	wait_for pane_runs_slk "$1"
}

# A PATH holding only herdr, so no OS notifier can be found.
bare_path() {
	local dir="$TEST_TMP/bare-bin"
	mkdir -p "$dir"
	ln -sf "$(command -v herdr)" "$dir/herdr"
	echo "$dir"
}

# Runs the plugin the way herdr runs a plugin command.
run_plugin() { # subcommand
	HERDR_ENV=1 \
		HERDR_PLUGIN_STATE_DIR="$STATE_DIR" \
		HERDR_PLUGIN_CONFIG_DIR="$TEST_TMP/config" \
		"$SCRIPT" "$@"
}

# True once a program other than the pane's shell is in front.
pane_busy() { # pane_id
	herdr pane process-info --pane "$1" |
		jq -e '.result.process_info as $p | $p.foreground_processes | any(.pid != $p.shell_pid)' >/dev/null
}

pane_at_prompt() { # pane_id
	! pane_busy "$1"
}

# Writes $TEST_TMP/flaky-herdr, a herdr that fails only `pane list`, as a
# timeout would.
flaky_herdr() {
	cat >"$TEST_TMP/flaky-herdr" <<-EOF
		#!/bin/sh
		[ "\$1 \$2" = "pane list" ] && { echo "no answer" >&2; exit 1; }
		exec "$(command -v herdr)" "\$@"
	EOF
	chmod +x "$TEST_TMP/flaky-herdr"
}

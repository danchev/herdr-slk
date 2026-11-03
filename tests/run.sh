#!/usr/bin/env bash
# Runs every tests/*.spec.sh against a throwaway headless herdr session.
#
#   tests/run.sh                 all spec files
#   tests/run.sh status notify   only status.spec.sh and notify.spec.sh
#
# Each test_* function runs in its own subshell with `set -euo pipefail`,
# after every workspace in the test session has been closed.
set -uo pipefail

TESTS_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
export TESTS_DIR

TEST_SESSION="slk-test-$$"
# pwd -P: macOS sets TMPDIR with a trailing slash, and the plugin writes
# cleaned paths into slk's config.
TEST_TMP="$(mktemp -d "${TMPDIR:-/tmp}/slk-herdr-test.XXXXXX")"
TEST_TMP="$(cd "$TEST_TMP" && pwd -P)"
export TEST_TMP

# The tests drive the same binary the manifest runs.
(cd "$TESTS_DIR/.." && go build -o bin/slk-herdr .) || {
	echo "go build failed" >&2
	exit 1
}

cleanup() {
	herdr --session "$TEST_SESSION" server stop >/dev/null 2>&1
	herdr session delete "$TEST_SESSION" >/dev/null 2>&1
	rm -rf "$TEST_TMP"
}
trap cleanup EXIT

# Start the server with no HERDR_* variables, so it can't attach to the
# caller's session when the tests run from inside a herdr pane.
env -u HERDR_ENV -u HERDR_SOCKET_PATH -u HERDR_PANE_ID -u HERDR_TAB_ID \
	-u HERDR_WORKSPACE_ID -u HERDR_BIN_PATH \
	herdr --session "$TEST_SESSION" server >"$TEST_TMP/server.log" 2>&1 &

HERDR_SOCKET_PATH=""
for _ in $(seq 50); do
	HERDR_SOCKET_PATH="$(herdr --session "$TEST_SESSION" status 2>/dev/null | awk '/^ *socket:/ {print $2}')"
	[[ -S "$HERDR_SOCKET_PATH" ]] && break
	sleep 0.2
done
if [[ ! -S "$HERDR_SOCKET_PATH" ]]; then
	echo "herdr test session did not start; server log:" >&2
	cat "$TEST_TMP/server.log" >&2
	exit 1
fi
export HERDR_SOCKET_PATH
unset HERDR_ENV HERDR_PANE_ID HERDR_TAB_ID HERDR_WORKSPACE_ID HERDR_BIN_PATH

specs=()
if (($#)); then
	for name in "$@"; do specs+=("$TESTS_DIR/$name.spec.sh"); done
else
	specs=("$TESTS_DIR"/*.spec.sh)
fi

passed=0
failed=0
for spec in "${specs[@]}"; do
	echo "# $(basename "$spec")"
	tests="$(bash -c 'source "$1"; source "$2"; declare -F | awk "\$3 ~ /^test_/ {print \$3}"' _ "$TESTS_DIR/lib.sh" "$spec")"
	for t in $tests; do
		# Not `if ( ... )`: bash ignores set -e inside a subshell whose
		# status is tested, and the tests rely on set -e.
		(
			# shellcheck source=tests/lib.sh
			source "$TESTS_DIR/lib.sh"
			# shellcheck disable=SC1090
			source "$spec"
			reset_herdr
			set -euo pipefail
			"$t"
		) >"$TEST_TMP/out" 2>&1
		rc=$?
		if ((rc == 0)); then
			passed=$((passed + 1))
			echo "ok   $t"
		else
			failed=$((failed + 1))
			echo "FAIL $t"
			sed 's/^/     /' "$TEST_TMP/out"
		fi
	done
done

echo
echo "$passed passed, $failed failed"
((failed == 0))

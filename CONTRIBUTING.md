# Contributing

## Layout

The plugin is one Go package at the repository root, built into `bin/slk-herdr`:

| File | Holds |
|---|---|
| [main.go](main.go) | Subcommand dispatch and the warning log |
| [toggle.go](toggle.go) | `toggle` |
| [setup.go](setup.go) | `setup`, `unwire`, `startup` and the TOML edits to slk's config |
| [status.go](status.go) | `status` and `clear` |
| [notify.go](notify.go) | `notify`: toast sound, the active-tab check and the OS notification fallback |
| [events.go](events.go) | `event`, the manifest's event hooks |
| [doctor.go](doctor.go) | `doctor` and its checks |
| [badge.go](badge.go) | The unread badge: formatting and the `badge` state file |
| [herdr.go](herdr.go) | The herdr CLI wrapper |

It uses only the standard library and must build with the Go version in [go.mod](go.mod).

## Building and linking a checkout

```sh
go build -trimpath -o bin/slk-herdr .
herdr plugin link "$PWD"
herdr plugin action invoke slk.setup
```

`herdr plugin link` doesn't run the manifest's build step, so rebuild after every change. Re-run `setup` to refresh the copy slk's hooks run. Both use the plugin id `slk`, and herdr refuses to install over a linked plugin, so run `herdr plugin uninstall slk` (or `herdr plugin unlink slk`) before switching between a checkout and a GitHub install.

## Tests

```sh
go test ./...          # unit tests: badge formatting, config files, shell quoting, TOML edits, toast sounds, doctor parsing
tests/run.sh           # integration tests; builds bin/slk-herdr first
tests/run.sh toggle    # one spec file from tests/
go vet ./... && gofmt -l . && shellcheck -x tests/*.sh
```

The integration tests start a throwaway headless herdr server in a named session (`herdr --session slk-test-<pid> server`) and never touch your running session. The toggle tests run the real slk binary in its offline demo mode (`slk --demo`), so herdr and slk must be installed. Tests drive the binary the way herdr and slk do, through environment variables and the herdr CLI; there are no mocks. The test server doesn't link the plugin, so `tests/event.spec.sh` sends events itself, in the JSON shape herdr 0.9.5 passes in `HERDR_PLUGIN_EVENT_JSON`. Check that shape again when raising the herdr version.

New integration tests go in `tests/<subcommand>.spec.sh` as `test_*` functions. Each runs in its own subshell with `set -euo pipefail`, after every workspace in the test session has been closed.

CI runs the unit tests and linters on Linux, and the integration tests on macOS and Linux against the herdr and slk versions pinned in [.github/workflows/ci.yml](.github/workflows/ci.yml).

## Releasing

1. Update [CHANGELOG.md](CHANGELOG.md) and bump `version` in [herdr-plugin.toml](herdr-plugin.toml). The herdr marketplace shows this version.
2. If the release needs a newer herdr or slk, raise `min_herdr_version`, the versions pinned in CI, and the requirements in the README.
3. Commit, push `master`, and wait for CI to pass.
4. Tag and release:
   ```sh
   git tag -a vX.Y.Z -m "vX.Y.Z"
   git push origin vX.Y.Z
   gh release create vX.Y.Z --verify-tag --title "vX.Y.Z" --notes-file <notes>
   ```

Users get the release with `herdr plugin update slk`, which refetches the ref recorded at install (the default branch unless they installed with `--ref`).

## The herdr marketplace

The [marketplace](https://herdr.dev/tui/docs/marketplace/) indexes public GitHub repositories tagged `herdr-plugin` with a parseable `herdr-plugin.toml` on the default branch. It refreshes every 30 minutes. To list this repository:

```sh
gh repo edit danchev/herdr-slk --visibility public --accept-visibility-change-consequences
gh repo edit danchev/herdr-slk --add-topic herdr-plugin
```

# herdr-slk: a herdr plugin for slk

Date: 2026-11-02

## Summary

herdr-slk is a [herdr](https://herdr.dev/tui/docs/plugins/) plugin that makes
[slk](https://github.com/gammons/slk), the Slack TUI, feel built in:

1. **Toggle**: one key jumps to the slk tab, and the same key jumps back. If
   slk is not running, it starts slk in a new `slack` workspace.
2. **Unread badge**: slk's unread count shows on the herdr Space sidebar row of
   the workspace that holds slk, as a `$slk_unread` token.
3. **Toasts**: Slack mentions and DMs arrive as herdr notifications instead of
   slk's own OS notifications.

## Constraints

- slk cannot be driven from outside: there is no CLI to send a message, open a
  permalink or focus a channel. The plugin only consumes slk's two outbound
  hooks from `[notifications]` in `~/.config/slk/config.toml`:
  - `status_command` runs via `sh -c` on every unread-state change with
    `SLK_UNREAD` (unread channels in the active Slack workspace),
    `SLK_OTHER_UNREAD` (unreads in other Slack workspaces), `SLK_WORKSPACE` and
    `SLK_TITLE`. slk serializes these runs with newest-wins coalescing, so the
    plugin does not need `--seq` ordering.
  - `notify_command` runs via `sh -c` with `SLK_TITLE` and `SLK_BODY`, and
    replaces slk's built-in OS notification. It only fires when
    `notifications.enabled = true`; `status_command` runs regardless.
- slk runs inside a herdr pane, so it inherits `HERDR_ENV=1`,
  `HERDR_SOCKET_PATH`, `HERDR_WORKSPACE_ID`, `HERDR_TAB_ID` and
  `HERDR_PANE_ID`. Its hooks inherit them too and can call the `herdr` CLI,
  which honours `HERDR_SOCKET_PATH`.
- A herdr popup is not a pane and kills its process on close, so slk lives in a
  normal tab to stay connected.
- GitHub-installed plugin roots change on every update. slk's config must point
  at a stable path, so the plugin keeps a copy of its binary in
  `HERDR_PLUGIN_STATE_DIR`.
- Plugins cannot edit herdr's user config. The keybinding and the sidebar row
  token are documented in the README for the user to add.
- herdr has no "focus pane by id" call. Focusing a tab (`herdr tab focus`)
  also switches to its workspace, and that is the unit the toggle works on.

## Layout

```
herdr-plugin.toml        manifest: build step, actions toggle and setup, startup hook
main.go                  dispatch; one file per subcommand next to it
herdr.go, badge.go       herdr CLI wrapper; the badge file
*_test.go                unit tests for the pure parts
bin/slk-herdr            the built binary (ignored by git; herdr builds it on install)
tests/run.sh             integration test runner (builds, then isolated herdr session)
tests/*.spec.sh          integration tests, one file per subcommand
README.md                install, wiring, herdr config snippets
```

The plugin is one Go binary with no dependencies beyond the standard library;
`herdr` is the only runtime dependency. Go 1.22+ is needed at install time, because
herdr runs the manifest's `go build` then (`plugin link` does not, so local
checkouts build by hand). `osascript` (macOS) or
`notify-send` (Linux) are used for the notification fallback when present.

## Manifest

- `id = "slk"`, `min_herdr_version = "0.9.0"`, `platforms = ["linux", "macos"]`.
- `[[build]]` → `["go", "build", "-trimpath", "-o", "bin/slk-herdr", "."]`.
- `[[actions]] id = "toggle"` → `["./bin/slk-herdr", "toggle"]`.
- `[[actions]] id = "setup"` → `["./bin/slk-herdr", "setup"]`.
- `[[actions]] id = "unwire"` → `["./bin/slk-herdr", "unwire"]`.
- `[[startup]]` → `["./bin/slk-herdr", "startup"]`.

## Subcommands of `bin/slk-herdr`

Each subcommand is a function in its own Go file. All herdr calls go through
`herdr()` in `herdr.go`, which runs the CLI from `HERDR_BIN_PATH` (or `herdr`
on PATH, which is what slk's hooks get) and decodes its JSON.

### `toggle` (plugin action)

1. Find the slk pane: the first pane in `herdr pane list` whose
   `herdr pane process-info` shows a foreground process named `slk`. Every
   pane is checked, since slk's title cannot be relied on.
2. The current tab comes from `herdr pane current`, which honours
   `HERDR_PANE_ID` and otherwise returns the focused pane.
3. If the current tab is the slk pane's tab, focus the tab saved in
   `$HERDR_PLUGIN_STATE_DIR/return-tab`. If the file is missing or that tab no
   longer exists, do nothing.
4. Otherwise, if an slk pane exists, write the current `tab_id` to
   `return-tab` and `herdr tab focus` the slk pane's tab.
5. Otherwise, slk is not running, so any remembered badge is stale: clear it
   on its workspace and forget it. Write `return-tab`, run
   `herdr workspace create --label slack --cwd "$HOME" --focus`, then
   `herdr pane run <root pane> "<slk command>; '<binary>' clear"`. The slk
   command is the first line of `$HERDR_PLUGIN_CONFIG_DIR/slk-command` (eg. a
   full path or extra flags), or `slk`. The binary is the stable copy when it
   exists, else the running one. slk runs in the pane's shell, so quitting
   slk runs `clear` and leaves a shell behind, the same as starting slk by
   hand.

### `status` (called by slk's `status_command`)

- Outside herdr (`HERDR_ENV` not `1` or no `HERDR_SOCKET_PATH`): exit 0 and do
  nothing.
- Resolve the workspace with `herdr pane current`, which resolves
  `HERDR_PANE_ID` and follows the pane if it was moved. Fall back to
  `HERDR_WORKSPACE_ID` when `HERDR_PANE_ID` is unset or unknown.
- Format the token from `SLK_UNREAD` (u) and `SLK_OTHER_UNREAD` (o):
  u>0, o>0 → `"u +o"`; u>0, o=0 → `"u"`; u=0, o>0 → `"+o"`; both 0 → empty.
  Non-numeric or missing values count as 0.
- If the remembered badge (below) names a different workspace, the pane was
  moved: clear the token on that workspace first, ignoring errors because it
  may be closed.
- `herdr workspace report-metadata <ws> --source plugin.slk --token slk_unread=<value>`.
  An empty value clears the token.
- On success, remember `<ws> <value>` in the `badge` file of the state dir,
  or delete the file when the value is empty. The state dir is
  `HERDR_PLUGIN_STATE_DIR`, or the binary's own directory when that is unset,
  because slk runs the stable copy, which lives in the state dir.
- Always exit 0, so a herdr error never shows up as a failure in slk's debug
  log loop. Errors go to stderr.

### `clear` (run by the shell line `toggle` starts slk with)

`status` with both counts 0: it clears the token and forgets the badge. It
runs after slk exits, so a badge never outlives the slk it belongs to. slk
started by hand is not covered; the next `toggle` or herdr restart cleans up.

### `notify` (called by slk's `notify_command`)

- Inside herdr: `herdr notification show "$SLK_TITLE" --body "$SLK_BODY"`. If
  the result is not `shown: true` (for example `no_foreground_client` while no
  client is attached), fall back to the OS notification.
- Outside herdr: the OS notification.
- OS notification: `osascript` with the title and body passed as `argv`, not
  interpolated into the script, on macOS; `notify-send` on Linux. If neither
  exists, print to stderr.

### `setup` (plugin action)

1. Install the stable copy: copy `bin/slk-herdr` to
   `$HERDR_PLUGIN_STATE_DIR/slk-herdr` and `chmod +x` it.
2. Edit slk's config at `${XDG_CONFIG_HOME:-$HOME/.config}/slk/config.toml`:
   - Back it up to `config.toml.bak.<timestamp>` before any change. If the file
     does not exist, create it.
   - Wanted values:
     `status_command = '"<state dir>/slk-herdr" status'` and
     `notify_command = '"<state dir>/slk-herdr" notify'`.
   - A key counts as set when it appears in the `[notifications]` table or as
     a dotted `notifications.<key>` in the root table.
   - If a key is absent, add it right under the `[notifications]` header, or
     append the section when there is none. When the root table already uses
     dotted `notifications.*` keys, add a dotted key at the top of the file
     instead, because a `[notifications]` header would then be invalid TOML.
   - If a key already has the wanted value, leave it. If it has a different
     value, leave it and report a conflict.
   - Never change other keys, including `notifications.enabled`.
3. Report the outcome with `herdr notification show`: wired (restart slk to
   apply), already wired, or a conflict naming the key. Also print it to
   stdout for `herdr plugin log list`.

### `unwire` (plugin action)

The reverse of `setup` step 2, for uninstalling. Each hook key whose value is
exactly what `setup` writes is removed, after a backup. A key set to anything
else is left and reported. herdr has no uninstall hook, so the README tells
users to run `unwire` before `herdr plugin uninstall`: with `notify_command`
pointing at a deleted binary, slk would show no notifications at all.

### Robustness (all subcommands)

- Every herdr call has a 10-second timeout. slk runs `status_command` on one
  worker, so a hung herdr socket must not stall every later update.
- slk discards its hooks' stderr. Every warning is therefore also appended,
  timestamped, to `slk-herdr.log` in the state dir, rotated to `.log.1` past
  256 KB. Logging never fails a hook.
- `setup` records herdr's absolute path (`HERDR_BIN_PATH`, or `herdr` on
  PATH) in `herdr-bin` in the state dir. The herdr binary is
  `HERDR_BIN_PATH`, else `herdr` on PATH, else that recorded path, so the
  hooks work for an slk started with a `PATH` that lacks herdr.
- `startup` re-records that path whenever the stable copy exists, so a moved
  herdr (eg. after an upgrade) is picked up at the next server start.
- herdr is resolved once per run. Each call also sets `WaitDelay`, so the
  timeout holds even if a child process keeps herdr's output pipes open.
- Warnings are logged only where the plugin owns the directory: the state
  dir, or the stable copy's directory (recognised by its `herdr-bin` file).
  A binary run from the plugin checkout logs nothing next to itself.
- Config backups are created with `O_EXCL` and a numeric suffix on collision,
  so two changes in one second (setup then unwire) keep both backups.
- Config writes go through a symlinked `config.toml` to its target, so a
  dotfiles link survives.
- A trailing `# comment` after a hook value is ignored when comparing it
  with what setup writes, in both `setup` and `unwire`.
- `unwire` leaves an emptied `[notifications]` header in place: it is valid
  TOML, and there is no way to tell whether setup or the user created it.
- Log rotation is not locked across processes. Two hooks crossing the size
  limit at the same instant can drop the older log; hook output is unaffected.

### `startup` (startup hook)

Refresh the stable copy (step 1 of `setup`) when it already exists, so plugin
updates reach slk's hooks at the next herdr server start. If it does not exist,
leave it: wiring stays opt-in through `setup`.

Then restore the badge. herdr drops workspace tokens when its server restarts,
and slk only reports again on the next unread change. If a badge is
remembered and a pane runs slk, set the remembered value on that pane's
workspace (the remembered workspace id may be stale) and remember the new
workspace. If no pane runs slk, forget the badge.

## User configuration (README)

```toml
# ~/.config/herdr/config.toml
[[keys.command]]
key = "prefix+alt+s"
type = "plugin_action"
command = "slk.toggle"
description = "toggle slk"

[ui.sidebar.spaces]
rows = [
  ["state_icon", "workspace", { token = "$slk_unread", fg = "#f38ba8", bold = true }],
  ["branch", "git_status"],
]
```

## Testing

- `tests/run.sh` starts a headless herdr server in a throwaway named session
  (`herdr --session slk-test-<pid> server`), exports that session's
  `HERDR_SOCKET_PATH`, runs every `tests/*.spec.sh`, then stops and deletes the
  session. The user's live session is never touched.
- Tests call `bin/slk-herdr` with the same environment herdr and slk provide
  (`HERDR_ENV`, `HERDR_SOCKET_PATH`, `HERDR_PLUGIN_STATE_DIR`, `SLK_*`), and
  assert real outcomes through `herdr workspace get`, `herdr pane current` and
  the files on disk.
- The slk process for `toggle` tests is the real binary in offline demo mode
  (`slk --demo`), set through the `slk-command` config file.
- `setup` tests point `XDG_CONFIG_HOME` at a temporary directory.
- `notify` tests run with a `PATH` holding only `herdr`. The headless
  server answers `no_foreground_client`, so the fallback runs and ends at its
  stderr last resort, which the tests assert. The herdr toast and the
  `osascript`/`notify-send` paths are checked manually.
- `go test ./...` covers the pure parts: unread formatting, the slk command
  file, shell quoting and the TOML edits.
- `go vet ./...` and `shellcheck -x tests/*.sh` must pass.
- Manual end to end: link the plugin into the live herdr, run `setup`, restart
  slk in the `slack` workspace, and check the badge, a toast and the toggle.

## Out of scope

- Opening Slack permalinks in slk (slk has no external entry point).
- Sending messages to Slack from herdr.
- A popup placement for slk.

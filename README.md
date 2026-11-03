# herdr-slk

A [herdr](https://herdr.dev) plugin for [slk](https://github.com/gammons/slk), the Slack TUI.

- **Toggle:** one key jumps to the tab running slk, and the same key jumps back. If slk isn't running, it starts slk in a new `slack` workspace.
- **Unread badge:** slk's unread count shows next to the slk workspace in herdr's Space sidebar, for example `slack  3 +1` (3 unread channels in the active Slack workspace, 1 in others).
- **Toasts:** Slack mentions and DMs show up as herdr notifications. When no herdr client is attached, they fall back to an OS notification so you don't miss them.

slk has no way to be driven from outside, so the plugin works through slk's own `status_command` and `notify_command` hooks and herdr's CLI.

## Requirements

- herdr 0.9.0 or newer
- slk with `status_command` support (0.31.0 or newer)
- Go 1.22 or newer, to build the plugin at install time. herdr runs the manifest's `go build` during `plugin install` and `plugin update`, and doesn't install Go for you.
- macOS or Linux. The OS notification fallback uses `osascript` on macOS and `notify-send` on Linux.

## Install

```sh
herdr plugin install danchev/herdr-slk
```

For a local checkout, build it and link it instead (`plugin link` doesn't run build commands):

```sh
go build -o bin/slk-herdr .
herdr plugin link /path/to/herdr-slk
```

Then wire slk's hooks to the plugin:

```sh
herdr plugin action invoke slk.setup
```

`setup` copies the plugin binary to the plugin's state directory and adds these two keys to `[notifications]` in `~/.config/slk/config.toml` (or under `$XDG_CONFIG_HOME`):

```toml
status_command = '"<herdr plugin state dir>/slk-herdr" status'
notify_command = '"<herdr plugin state dir>/slk-herdr" notify'
```

It backs the file up to `config.toml.bak.<timestamp>` before changing it. It never overwrites a key you already set to something else; instead it reports a conflict as a herdr toast and in `herdr plugin log list --plugin slk`. It also records herdr's absolute path, so the hooks still find herdr when slk runs with a `PATH` that lacks it. A symlinked config (eg. from a dotfiles repo) is edited through the link. Restart slk afterwards.

slk only calls `notify_command` when `[notifications] enabled = true`. The unread badge works either way.

## herdr config

Add these to `~/.config/herdr/config.toml`. Plugins can't edit herdr's config, so this step is manual.

A key for the toggle. `prefix+s` is taken by herdr's Settings, so pick another free key:

```toml
[[keys.command]]
key = "prefix+alt+s"
type = "plugin_action"
command = "slk.toggle"
description = "toggle slk"
```

The unread badge in the Space sidebar. The plugin sets the `$slk_unread` token on the workspace that holds slk and clears it when everything is read:

```toml
[ui.sidebar.spaces]
rows = [
  ["state_icon", "workspace", { token = "$slk_unread", fg = "#f38ba8", bold = true }],
  ["branch", "git_status"],
]
```

Then run `herdr server reload-config`.

## Starting slk with a different command

When slk isn't running, the toggle starts it with plain `slk`. To use a full path or extra flags, put the command on the first line of `slk-command` in the plugin config directory:

```sh
echo "/opt/homebrew/bin/slk" > "$(herdr plugin config-dir slk)/slk-command"
```

## Uninstall

Unwire slk first, then uninstall:

```sh
herdr plugin action invoke slk.unwire
herdr plugin uninstall slk
```

`unwire` removes the two keys `setup` added (with a backup) and leaves any you set yourself. Do it before uninstalling: `notify_command` replaces slk's own notifications, so a config still pointing at the plugin would leave slk with no notifications at all. Restart slk afterwards. herdr keeps the plugin's state directory after uninstall; `herdr plugin config-dir slk` shows the config directory, and the state directory is next to it under `~/.local/state/herdr/plugins/slk`.

## Troubleshooting

- **Badge or toasts don't appear:** slk discards its hooks' output, so the plugin logs every warning to `slk-herdr.log` in its state directory (`~/.local/state/herdr/plugins/slk/slk-herdr.log`, rotated at 256 KB). Errors from `toggle`, `setup` and `unwire` also appear in `herdr plugin log list --plugin slk`.
- **Nothing happens at all:** slk reads `status_command` and `notify_command` only at startup. Restart slk after `setup`.
- **No toasts, but the badge works:** check `[notifications] enabled = true` in slk's config.
- **A herdr call hangs:** every call has a 10-second timeout, after which it's logged and skipped, so slk's status updates keep flowing.

## What it runs

Like every herdr plugin, this runs as your user with no sandbox. On install herdr runs `go build` in the plugin directory. At herdr server start it runs `slk-herdr startup`. The toggle, setup and unwire actions run only when you invoke them. `setup` and `unwire` edit `~/.config/slk/config.toml` and back it up first. slk itself runs the stable copy for its two hooks. The plugin only talks to herdr's CLI and your desktop notifier, never to the network.

## How it works

The plugin is one Go binary, `bin/slk-herdr`, built from the package at the repo root ([main.go](main.go) dispatches; [status.go](status.go), [notify.go](notify.go), [setup.go](setup.go), [toggle.go](toggle.go) hold one subcommand each; [herdr.go](herdr.go) wraps the herdr CLI; [badge.go](badge.go) keeps the badge file):

| Subcommand | Run by | Does |
|---|---|---|
| `toggle` | the `slk.toggle` action | Finds the pane whose foreground process is `slk` and focuses its tab, remembering the tab you came from. From the slk tab it focuses that saved tab. If slk isn't running, it takes down any leftover badge, creates a `slack` workspace and runs `slk; slk-herdr clear` in it. |
| `setup` | the `slk.setup` action | Installs the stable copy and wires slk's config, as described above. |
| `unwire` | the `slk.unwire` action | Removes those keys again, as described in [Uninstall](#uninstall). |
| `startup` | herdr at server start | Refreshes the stable copy after a plugin update, and puts the last badge back on the workspace running slk (herdr forgets workspace tokens when its server restarts). |
| `status` | slk's `status_command` | Sets the `slk_unread` token on the herdr workspace holding the slk pane, and remembers it in the `badge` file of the state dir. If the pane moved to another workspace, the old workspace's badge is cleared. |
| `clear` | the shell line `toggle` starts slk with, once slk exits | Takes the badge down. |
| `notify` | slk's `notify_command` | Shows a herdr toast, or an OS notification when herdr can't show one or slk runs outside herdr. |

slk runs inside a herdr pane, so its hooks inherit `HERDR_SOCKET_PATH` and `HERDR_PANE_ID` and can call `herdr` directly. Outside herdr, `status` does nothing and `notify` goes straight to the OS notification.

The badge is only cleared automatically when slk was started by the toggle. If you start slk yourself and quit it, the badge keeps its last value until the next toggle or herdr restart.

## Development

```sh
go test ./...           # unit tests for the pure parts (formatting, TOML editing)
tests/run.sh            # integration tests; builds bin/slk-herdr first
tests/run.sh toggle     # one spec file
go vet ./... && shellcheck -x tests/*.sh
```

The integration tests start a throwaway headless herdr session (`herdr --session slk-test-<pid> server`) and never touch your running one. The toggle tests run the real slk binary in its offline demo mode (`slk --demo`), so slk must be installed.

The design is in [docs/superpowers/specs/2026-11-02-herdr-slk-plugin-design.md](docs/superpowers/specs/2026-11-02-herdr-slk-plugin-design.md).

## Listing on the herdr marketplace

The [marketplace](https://herdr.dev/tui/docs/marketplace/) indexes public GitHub repositories tagged `herdr-plugin` that have a parseable `herdr-plugin.toml` on the default branch. This repository is private; to list it:

```sh
gh repo edit danchev/herdr-slk --visibility public --accept-visibility-change-consequences
gh repo edit danchev/herdr-slk --add-topic herdr-plugin
```

The index refreshes every 30 minutes and shows the manifest's `name` and `version`, so bump `version` in `herdr-plugin.toml` with each release.

## License

GNU General Public License v3.0. See [LICENSE](LICENSE).

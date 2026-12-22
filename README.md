# herdr-slk

[slk](https://github.com/gammons/slk), the Slack TUI, in [herdr](https://herdr.dev): one key to Slack and back, and an unread badge.

herdr is two programs, and this repository has a part for each. Pick the one you use:

| You use | Install | You get |
|---|---|---|
| The [Herdr app](https://herdr.dev), the desktop window | [the mod](#the-herdr-app-mod) in [`mod/`](mod) | Toggle key, unread badge under the terminals |
| [Herdr TUI](https://herdr.dev/tui/), `herdr` in a terminal | [the plugin](#the-herdr-tui-plugin) | Toggle key, unread badge in the Space sidebar, toasts, doctor |

They don't share anything, so you can have both.

## The Herdr app mod

![The slk chip under the terminals](mod/preview.png)

A chip under the terminals shows slk's unread count. Click it or press `ctrl-shift-s` to go to slk, back again, or to start slk. The mod reads slk's window title from Herdr's own data, so there is nothing to set up in slk, and it uses no network and no tokens. slk's desktop notifications keep working as they are. It needs slk 0.8.3 or newer.

Ask an agent running in the Herdr app:

> Read ~/.config/herdr-app/AGENTS.md, then add this mod: https://github.com/danchev/herdr-slk/tree/master/mod

Or by hand:

1. Copy [`mod/mods/slk`](mod/mods/slk) to `~/.config/herdr-app/mods/slk`.
2. Herdr's own layouts are read-only. If you use one, make a copy and switch to it:
   ```sh
   herdr-app do layout.clone '{"name":"main","as":"my-layout"}'
   ```
3. In `~/.config/herdr-app/layouts/my-layout.json`, replace the `work-bottom` node with:
   ```json
   { "id": "work-bottom", "type": "block", "size": { "px": 28 }, "content": { "mod": "slk" } }
   ```
   To share the bar with another mod, such as [session-bar](https://github.com/cybertron288/herdr-mods/tree/main/session-bar), make it a row:
   ```json
   { "id": "work-bottom", "type": "row", "size": { "px": 28 }, "children": [
     { "id": "slk", "type": "block", "size": { "px": 170 }, "content": { "mod": "slk" } },
     { "id": "status", "type": "block", "size": { "weight": 1 }, "content": { "mod": "session-bar" } }
   ] }
   ```
4. Add the key from [`mod/keys.json`](mod/keys.json) to `~/.config/herdr-app/keys.json`.
5. Run `herdr-app check ~/.config/herdr-app/mods/slk` to check the mod, then `herdr-app status` with the app open: it lists any errors in the files you edited.

To start slk with a full path or flags, edit `config.js` in the mod's folder. To remove the mod, take out the layout block and the key, then delete the folder. [`mod/RECIPE.md`](mod/RECIPE.md) describes how it looks and behaves in full.

### Matching slk's colors

slk draws its own background, so it stands out against Herdr's. [`themes/herdr.toml`](themes/herdr.toml) is an slk theme in the colors of Herdr's default dark theme, graphite. Copy it to `~/.config/slk/themes/herdr.toml`, restart slk, and pick "Herdr" with `ctrl-y` for one workspace or `ctrl-shift-y` for all. It doesn't follow Herdr when you switch themes.

### With the plugin

If you also use the plugin, its hooks do no harm in the app: the badge hook does nothing there, and notifications go to the desktop.

## The Herdr TUI plugin

- **Toggle:** one key jumps to the tab running slk, and the same key jumps back. If slk isn't running, it starts slk in a `slack` workspace.
- **Unread badge:** slk's unread count shows next to the slk workspace in herdr's Space sidebar, for example `slack  3 +1` (3 unread channels in the active Slack workspace, 1 in others). It follows slk's pane when you move it to another workspace, and goes away once slk quits.
- **Toasts:** Slack mentions and DMs show up as herdr notifications, with a sound: DMs play herdr's "request" sound and channel mentions the quieter "done". There's no toast while slk's tab is the one you're looking at. When no herdr client is attached, toasts fall back to an OS notification so you don't miss them.
- **Doctor:** `slk.doctor` checks the whole setup and tells you what to fix.

slk has no way to be driven from outside, so the plugin works through slk's own `status_command` and `notify_command` hooks and herdr's CLI.

### Requirements

- herdr 0.9.5 or newer
- slk with `status_command` support (0.31.0 or newer). Checked with slk up to 0.66.0.
- Go 1.22 or newer, to build the plugin at install time. herdr runs the manifest's `go build` during `plugin install` and `plugin update`, and doesn't install Go for you.
- macOS or Linux. The OS notification fallback uses `osascript` on macOS and `notify-send` on Linux.

### Install

```sh
herdr plugin install danchev/herdr-slk
```

For a local checkout, build it and link it instead (`plugin link` doesn't run build commands):

```sh
go build -trimpath -o bin/slk-herdr .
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

### herdr config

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

### Starting slk with a different command

When slk isn't running, the toggle starts it with plain `slk`. To use a full path or extra flags, put the command on the first line of `slk-command` in the plugin config directory:

```sh
echo "/opt/homebrew/bin/slk" > "$(herdr plugin config-dir slk)/slk-command"
```

### Toast settings

Two files in the plugin config directory change the toasts. Each holds one word on its first line:

| File | Values |
|---|---|
| `toast-sound` | `auto` (default): `request` for DMs, `done` for channel mentions and keywords. `none`, `done` or `request`: that sound for every toast. herdr's `[ui.sound]` config picks the sound files. |
| `toast-focused` | `hide` (default): no toast while slk's tab is herdr's active tab, as herdr does for its own popups. `show`: a toast anyway. |

```sh
echo none > "$(herdr plugin config-dir slk)/toast-sound"
```

herdr can't tell the plugin whether a client is attached, so with `hide`, a message that arrives while herdr is detached with slk's tab active gets no notification at all. Use `show` if you often leave slk in front and detach.

The hooks slk runs aren't told the config directory, so `setup` records it, and every herdr server start records it again. Run `setup` once after updating from 0.0.1, or restart the herdr server.

### Doctor

```sh
herdr plugin action invoke slk.doctor
```

Bind it to a key like `slk.toggle` if you like. It opens a popup that checks:

- the slk the toggle starts is found and is 0.31.0 or newer
- the copy slk's hooks run is installed and current
- slk's config runs both hooks, and its notifications are on
- herdr's config has a key for `slk.toggle` and shows `$slk_unread` in the Space sidebar
- a running slk started after its hooks last changed (slk reads them only at startup)
- the hooks logged no warnings in the last day

Each problem comes with the fix. When herdr can't open the popup, the report goes to `herdr plugin log list --plugin slk` and a toast sums it up.

### Uninstall

Unwire slk first, then uninstall:

```sh
herdr plugin action invoke slk.unwire
herdr plugin uninstall slk
```

`unwire` removes the two keys `setup` added (with a backup) and leaves any you set yourself. Do it before uninstalling: `notify_command` replaces slk's own notifications, so a config still pointing at the plugin would leave slk with no notifications at all. Restart slk afterwards. herdr keeps the plugin's directories after uninstall: the state directory `~/.local/state/herdr/plugins/slk` and the config directory that `herdr plugin config-dir slk` prints. Delete them to remove every trace.

### Troubleshooting

Start with `herdr plugin action invoke slk.doctor`; it checks most of the list below.

- **Badge or toasts don't appear:** slk discards its hooks' output, so the plugin logs every warning to `slk-herdr.log` in its state directory (`~/.local/state/herdr/plugins/slk/slk-herdr.log`, rotated at 256 KB). Errors from `toggle`, `setup` and `unwire` also appear in `herdr plugin log list --plugin slk`.
- **Nothing happens at all:** slk reads `status_command` and `notify_command` only at startup. Restart slk after `setup`.
- **No toasts, but the badge works:** check `[notifications] enabled = true` in slk's config.
- **A herdr call hangs:** every call has a 10-second timeout, after which it's logged and skipped, so slk's status updates keep flowing.

### What it runs

Like every herdr plugin, this runs as your user with no sandbox. On install herdr runs `go build` in the plugin directory. At herdr server start it runs `slk-herdr startup`. herdr runs `slk-herdr event` when a pane exits, closes, moves or gets focus, and when a workspace closes; it returns at once unless a badge is up. The toggle, setup, unwire and doctor actions run only when you invoke them. `setup` and `unwire` edit `~/.config/slk/config.toml` and back it up first. slk itself runs the stable copy for its two hooks. The plugin only talks to herdr's CLI and your desktop notifier, never to the network.

### How it works

The plugin is one Go binary, `bin/slk-herdr`, built from the package at the repo root ([main.go](main.go) dispatches; [status.go](status.go), [notify.go](notify.go), [setup.go](setup.go), [toggle.go](toggle.go), [events.go](events.go), [doctor.go](doctor.go) hold one subcommand each; [herdr.go](herdr.go) wraps the herdr CLI; [badge.go](badge.go) keeps the badge file):

| Subcommand | Run by | Does |
|---|---|---|
| `toggle` | the `slk.toggle` action | Finds the pane whose foreground process is `slk` and focuses its tab, remembering the tab you came from. From the slk tab it focuses that saved tab. If slk isn't running, it takes down any leftover badge and runs `slk; slk-herdr clear` in a new `slack` workspace, or in a new tab of the one it made last time. |
| `setup` | the `slk.setup` action | Installs the stable copy and wires slk's config, as described above. |
| `unwire` | the `slk.unwire` action | Removes those keys again, as described in [Uninstall](#uninstall). |
| `startup` | herdr at server start | Refreshes the stable copy after a plugin update, and puts the last badge back on the workspace running slk (herdr forgets workspace tokens when its server restarts). |
| `status` | slk's `status_command` | Sets the `slk_unread` token on the herdr workspace holding the slk pane, and remembers it and slk's pane in the `badge` file of the state dir. If the pane moved to another workspace, the old workspace's badge is cleared. |
| `clear` | the shell line `toggle` starts slk with, once slk exits | Takes the badge down. |
| `notify` | slk's `notify_command` | Shows a herdr toast with a sound, nothing while slk's tab is active, or an OS notification when herdr can't show one or slk runs outside herdr. |
| `event` | herdr's event hooks | Moves the badge when slk's pane moves (herdr gives a moved pane a new id), and takes it down when slk's pane exits or closes or its workspace closes. Quitting slk leaves its shell running, which herdr reports as no event, so on every focus change it also checks the remembered pane still runs slk. |
| `doctor` | the `slk.doctor` action | Opens the doctor popup, which runs `doctor --pause`: the checks in [Doctor](#doctor), then waits for Enter. |

slk runs inside a herdr pane, so its hooks inherit `HERDR_SOCKET_PATH` and `HERDR_PANE_ID` and can call `herdr` directly. Outside herdr, `status` does nothing and `notify` goes straight to the OS notification.

The badge goes away however slk was started: at once when slk's pane or workspace closes, at the next focus change when you quit slk and keep its shell.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) for building, tests and releases, and [CHANGELOG.md](CHANGELOG.md) for what changed.

## License

GNU General Public License v3.0. See [LICENSE](LICENSE).

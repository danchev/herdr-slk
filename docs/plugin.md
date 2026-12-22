# The Herdr TUI plugin

To install it, see the [README](../README.md#the-herdr-tui-plugin). [how-it-works.md](how-it-works.md) describes what it runs, and when.

## The unread badge

`slack  3 +1` means 3 unread channels in the active Slack workspace and 1 other workspace with unreads. The badge follows slk's pane when you move it to another herdr workspace, and is hidden when everything is read.

It goes away once slk is gone, however slk was started: at once when slk's pane or workspace closes, or at the next focus change when you quit slk and keep its shell.

## Toasts

DMs play herdr's "request" sound, and channel mentions and keywords the quieter "done". There is no toast while slk's tab is the active one. When no herdr client is attached, or slk runs outside herdr, you get an OS notification instead: `osascript` on macOS, `notify-send` on Linux.

slk sends notifications only when its config has `[notifications] enabled = true`. The badge works either way.

Two files in the plugin config directory change the toasts. Each holds one word on its first line:

| File | Values |
|---|---|
| `toast-sound` | `auto` (default): the sounds above. `none`, `done` or `request`: that sound for every toast. herdr's `[ui.sound]` config picks the sound files. |
| `toast-focused` | `hide` (default): no toast while slk's tab is the active one, as herdr does for its own popups. `show`: a toast anyway. |

```sh
echo none > "$(herdr plugin config-dir slk)/toast-sound"
```

herdr can't tell the plugin whether a client is attached. So with `hide`, a message that arrives while herdr is detached with slk's tab active gets no notification at all. Use `show` if you often leave slk in front and detach.

## Starting slk with a different command

The toggle starts slk with plain `slk`. To use a full path or extra flags, put the command on the first line of `slk-command` in the plugin config directory:

```sh
echo "/opt/homebrew/bin/slk" > "$(herdr plugin config-dir slk)/slk-command"
```

## What setup changes

`slk.setup` copies the plugin binary to the plugin's state directory, and adds two keys to `[notifications]` in `~/.config/slk/config.toml` (or under `$XDG_CONFIG_HOME`):

```toml
status_command = '"<herdr plugin state dir>/slk-herdr" status'
notify_command = '"<herdr plugin state dir>/slk-herdr" notify'
```

- It first backs the file up to `config.toml.bak.<timestamp>`.
- It never overwrites a key you set to something else. It reports the conflict as a herdr toast and in `herdr plugin log list --plugin slk`.
- It edits a symlinked config, for example from a dotfiles repository, through the link.
- It records herdr's absolute path, so the hooks find herdr even when slk's `PATH` lacks it.
- It records the plugin config directory, which slk's hooks aren't told. Every herdr server start records it again, so after updating from 0.0.1, run `setup` once or restart the herdr server.

Restart slk afterwards: it reads its hooks only at startup.

## Doctor

```sh
herdr plugin action invoke slk.doctor
```

You can bind it to a key, like `slk.toggle`. It opens a popup that checks:

- the slk the toggle starts is found and is 0.31.0 or newer
- the copy slk's hooks run is installed and current
- slk's config runs both hooks, and its notifications are on
- herdr's config has a key for `slk.toggle` and shows `$slk_unread` in the Space sidebar
- a running slk started after its hooks last changed
- the hooks logged no warnings in the last day

Each problem comes with the fix. When herdr can't open the popup, the report goes to `herdr plugin log list --plugin slk` and a toast sums it up.

## Troubleshooting

Start with the doctor; it checks most of this list.

- **Nothing happens at all:** restart slk. It reads its hooks only at startup.
- **Badge or toasts don't appear:** look in `~/.local/state/herdr/plugins/slk/slk-herdr.log`. slk discards its hooks' output, so the plugin logs every warning there. Errors from `toggle`, `setup` and `unwire` also appear in `herdr plugin log list --plugin slk`.
- **No toasts, but the badge works:** check `[notifications] enabled = true` in slk's config.
- **A herdr call hangs:** every call is given up after 10 seconds and logged, so slk's status updates keep flowing.

## Uninstalling

Unwire slk first, then uninstall, then restart slk:

```sh
herdr plugin action invoke slk.unwire
herdr plugin uninstall slk
```

`unwire` backs slk's config up and removes the two keys `setup` added, but none you set yourself. The order matters: `notify_command` replaces slk's own notifications, so a config still pointing at the removed plugin leaves slk with none.

Take the key and the `$slk_unread` token out of herdr's config too. herdr keeps the plugin's state directory, `~/.local/state/herdr/plugins/slk`, and its config directory, which `herdr plugin config-dir slk` prints. Delete both to remove every trace.

# How the plugin works

This is about the Herdr TUI plugin. For the app mod, see "Built from" in [RECIPE.md](../mod/RECIPE.md#built-from).

slk can't be driven from outside, so the plugin works through slk's `status_command` and `notify_command` hooks and herdr's CLI. It is one Go binary, `bin/slk-herdr`, built from the repository root. [CONTRIBUTING.md](../CONTRIBUTING.md#layout) lists what each source file holds.

## What it runs

Like every herdr plugin, it runs as your user with no sandbox. It talks only to herdr's CLI and your desktop notifier, never to the network.

- **On install and update,** herdr runs `go build` in the plugin directory.
- **When the herdr server starts,** herdr runs `slk-herdr startup`.
- **When a pane exits, closes, moves or gets focus, or a workspace closes,** herdr runs `slk-herdr event`. It returns at once unless a badge is up.
- **While slk runs,** slk runs `slk-herdr status` and `slk-herdr notify` from the stable copy, the one `setup` puts in the plugin's state directory.
- **Only when you invoke them:** `toggle`, `setup`, `unwire` and `doctor`. `setup` and `unwire` edit `~/.config/slk/config.toml`, after a backup.

## Subcommands

| Subcommand | Run by | Does |
|---|---|---|
| `toggle` | the `slk.toggle` action | Finds the pane whose foreground process is `slk` and focuses its tab, remembering the tab you came from. From the slk tab it focuses that saved tab. If slk isn't running, it takes down any leftover badge and runs `slk; slk-herdr clear` in a new `slack` workspace, or in a new tab of the one it made last time. |
| `setup` | the `slk.setup` action | Installs the stable copy and adds the hooks to slk's config. See [What setup changes](plugin.md#what-setup-changes). |
| `unwire` | the `slk.unwire` action | Removes the hooks again. See [Uninstalling](plugin.md#uninstalling). |
| `startup` | herdr, at server start | Refreshes the stable copy after a plugin update, and puts the last badge back on the workspace running slk: herdr forgets workspace tokens when its server restarts. |
| `status` | slk's `status_command` | Sets the `slk_unread` token on the herdr workspace holding slk's pane, and remembers it and the pane in the `badge` file of the state directory. If the pane moved to another workspace, it clears the old one's badge. |
| `clear` | the shell line `toggle` starts slk with, once slk exits | Takes the badge down. |
| `notify` | slk's `notify_command` | Shows a herdr toast with a sound, or nothing while slk's tab is active, or an OS notification when herdr can't show a toast or slk runs outside herdr. |
| `event` | herdr's event hooks | Moves the badge when slk's pane moves (herdr gives a moved pane a new id), and takes it down when that pane exits or closes or its workspace closes. Quitting slk but keeping its shell sends no event, so on every focus change it also checks that the pane still runs slk. |
| `doctor` | the `slk.doctor` action | Opens the doctor popup, which runs `doctor --pause`: the checks in [Doctor](plugin.md#doctor), then waits for Enter. |

slk runs inside a herdr pane, so its hooks inherit `HERDR_SOCKET_PATH` and `HERDR_PANE_ID` and can call `herdr` directly. Outside herdr, `status` does nothing and `notify` goes straight to the OS notification.

Warnings go to `slk-herdr.log` in the state directory, rotated at 256 KB.

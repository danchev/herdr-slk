# herdr-slk

[slk](https://github.com/gammons/slk), the Slack TUI, in [Herdr](https://herdr.dev): one key to Slack and back, and an unread badge.

<img src="mod/preview.png" width="480" alt="slk in the Herdr app, with the unread chip under the terminals">

Herdr is two programs, and this repository has a part for each. They work on their own, and you can install both.

| You use | Install | You get |
|---|---|---|
| The [Herdr app](https://herdr.dev), the desktop window | [the mod](#the-herdr-app-mod) | Toggle key, unread badge under the terminals |
| [Herdr TUI](https://herdr.dev/tui/), `herdr` in a terminal | [the plugin](#the-herdr-tui-plugin) | Toggle key, unread badge in the Space sidebar, toasts, doctor |

Neither uses the network or a Slack token: slk does the talking to Slack.

## The Herdr app mod

A chip under the terminals shows slk's unread count. Click it or press `ctrl-shift-s` to go to slk, to go back, or to start slk. There is nothing to set up in slk, and its desktop notifications keep working.

It needs slk 0.8.3 or newer, and is checked on macOS.

### Install

Ask an agent running in the Herdr app:

> Read ~/.config/herdr-app/AGENTS.md, then add this mod: https://github.com/danchev/herdr-slk/tree/master/mod

Or by hand:

1. Copy [`mod/mods/slk`](https://github.com/danchev/herdr-slk/tree/master/mod/mods/slk) to `~/.config/herdr-app/mods/slk`.
2. Herdr's own layouts are read-only. If you use one, make a copy, which also switches to it:
   ```sh
   herdr-app do layout.clone '{"name":"main","as":"my-layout"}'
   ```
3. In `~/.config/herdr-app/layouts/my-layout.json`, replace the `work-bottom` node with:
   ```json
   { "id": "work-bottom", "type": "block", "size": { "px": 28 }, "content": { "mod": "slk" } }
   ```
4. Add the key from [`mod/keys.json`](mod/keys.json) to `~/.config/herdr-app/keys.json`.
5. Check the mod, then the files you edited, with the app open:
   ```sh
   herdr-app check ~/.config/herdr-app/mods/slk
   herdr-app status   # "errors" should be empty
   ```

[docs/mod.md](docs/mod.md) covers an slk theme in Herdr's colors, sharing the bar with another mod, starting slk with other flags, and removing the mod.

## The Herdr TUI plugin

- **Toggle:** one key jumps to the tab running slk, and the same key jumps back. If slk isn't running, it starts slk in a `slack` workspace.
- **Unread badge:** `slack  3 +1` in the Space sidebar means 3 unread channels in the active Slack workspace and 1 other workspace with unreads.
- **Toasts:** Slack mentions and DMs show up as herdr notifications, with a sound.
- **Doctor:** `slk.doctor` checks the whole setup and tells you what to fix.

It needs macOS or Linux, herdr 0.9.5 or newer, slk 0.31.0 or newer (checked up to 0.66.0), and Go 1.22 or newer: herdr builds the plugin when you install or update it.

### Install

1. Install the plugin, and let it add its two hooks to slk's config (it makes a backup first):
   ```sh
   herdr plugin install danchev/herdr-slk
   herdr plugin action invoke slk.setup
   ```
2. Plugins can't edit herdr's config, so add a key for the toggle and the badge to `~/.config/herdr/config.toml` yourself. `prefix+s` is taken by herdr's Settings, so pick another free key:
   ```toml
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
3. Run `herdr server reload-config`, and restart slk: it reads its hooks only at startup.
4. Check the setup:
   ```sh
   herdr plugin action invoke slk.doctor
   ```

[docs/plugin.md](docs/plugin.md) covers toast settings, starting slk with another command, troubleshooting and uninstalling. Run `slk.unwire` before you uninstall, or slk is left without notifications.

## More

- [docs/mod.md](docs/mod.md): using the mod. [mod/RECIPE.md](mod/RECIPE.md) describes exactly how it looks and behaves.
- [docs/plugin.md](docs/plugin.md): using the plugin.
- [docs/how-it-works.md](docs/how-it-works.md): what the plugin runs, and when.
- [CONTRIBUTING.md](CONTRIBUTING.md): building, tests and releases.
- [CHANGELOG.md](CHANGELOG.md): what changed.

## License

GNU General Public License v3.0. See [LICENSE](https://github.com/danchev/herdr-slk/blob/master/LICENSE).

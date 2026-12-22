# Changelog

## 0.0.3

- New: a mod for the Herdr app, in [`mod/`](https://github.com/danchev/herdr-slk/tree/master/mod). A chip under the terminals shows slk's unread count, and a click or a key goes to slk, back, or starts it. It needs no setup in slk.
- New: [`themes/herdr.toml`](themes/herdr.toml), an slk theme in the colors of the Herdr app's default dark theme.
- The plugin's toggle starts slk in the `slack` workspace it made last time, instead of adding another one each time you quit slk. Pressed from that leftover shell, it keeps the older tab to return to.
- The toggle no longer starts a second slk, and a herdr server start no longer forgets the badge, when herdr fails to list its panes.
- `setup` and `unwire` keep the file mode of slk's config. They used to change it to 0600.
- Checked with slk 0.66.0.

## 0.0.2

- The badge follows slk's pane to another workspace at once, instead of at slk's next unread change.
- The badge goes away once slk is gone, however slk was started: when its pane exits or closes, when its workspace closes, or at the next focus change after you quit slk and keep its shell. 0.0.1 cleared it only for an slk started by the toggle.
- Toasts play a sound: herdr's "request" for DMs, "done" for channel mentions and keywords. Set it with `toast-sound` in the plugin config dir.
- No toast while slk's tab is herdr's active tab. `show` in `toast-focused` brings it back.
- `slk.doctor` action: checks slk's version, the hook wiring, slk's notifications, the toggle key, the sidebar badge, whether slk needs a restart, and recent warnings, in a popup with a fix for each problem.
- `setup` and `unwire` record when they changed slk's hooks, for the doctor's restart check, and `setup` and `startup` record the plugin config dir for slk's hooks. Run `setup` once after updating, or restart the herdr server.
- Checked with slk 0.32.0 to 0.35.0; none of them changed the hooks.

## 0.0.1

Initial release.

- `slk.toggle` action: jumps to the tab running slk and back, or starts slk in a new `slack` workspace.
- Unread badge: slk's unread counts on the slk workspace's row in herdr's Space sidebar, kept in step when slk quits, its pane moves, or the herdr server restarts.
- Toasts: Slack mentions and DMs as herdr notifications, falling back to an OS notification when no herdr client is attached or slk runs outside herdr.
- `slk.setup` and `slk.unwire` actions: wire slk's `status_command` and `notify_command` into its config with a backup, and remove them again.
- Requires herdr 0.9.5+, slk 0.31.0+ and Go 1.22+ at install time. Tested on macOS and Linux.

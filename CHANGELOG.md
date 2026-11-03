# Changelog

## 0.0.1

Initial release.

- `slk.toggle` action: jumps to the tab running slk and back, or starts slk in a new `slack` workspace.
- Unread badge: slk's unread counts on the slk workspace's row in herdr's Space sidebar, kept in step when slk quits, its pane moves, or the herdr server restarts.
- Toasts: Slack mentions and DMs as herdr notifications, falling back to an OS notification when no herdr client is attached or slk runs outside herdr.
- `slk.setup` and `slk.unwire` actions: wire slk's `status_command` and `notify_command` into its config with a backup, and remove them again.
- Requires herdr 0.9.5+, slk 0.31.0+ and Go 1.22+ at install time. Tested on macOS and Linux.

# The Herdr app mod

To install it, see the [README](../README.md#the-herdr-app-mod). [RECIPE.md](../mod/RECIPE.md) describes exactly how the mod looks and behaves.

## Matching slk's colors

slk draws its own background, so it stands out against Herdr's. [`themes/herdr.toml`](../themes/herdr.toml) is an slk theme in the colors of graphite, Herdr's default dark theme:

1. Copy it to `~/.config/slk/themes/herdr.toml`.
2. Restart slk.
3. Pick "Herdr" with `ctrl-y` for the current Slack workspace, or `ctrl-shift-y` for the default.

It doesn't change when you switch Herdr's theme.

## Sharing the bar with another mod

Make `work-bottom` a row. With [session-bar](https://github.com/cybertron288/herdr-mods/tree/main/session-bar), for example:

```json
{ "id": "work-bottom", "type": "row", "size": { "px": 28 }, "children": [
  { "id": "slk", "type": "block", "size": { "px": 170 }, "content": { "mod": "slk" } },
  { "id": "status", "type": "block", "size": { "weight": 1 }, "content": { "mod": "session-bar" } }
] }
```

## Starting slk with a different command

Edit `~/.config/herdr-app/mods/slk/config.js`, for example to use a full path:

```js
export const COMMAND = ["/opt/homebrew/bin/slk"];
```

## Using it with the TUI plugin

The plugin's hooks do no harm in the app: the badge hook does nothing there, and notifications go to the desktop.

## Removing it

Put the old `work-bottom` node back in your layout, or switch to another layout. Take `ctrl-shift-s` out of `~/.config/herdr-app/keys.json`, then delete `~/.config/herdr-app/mods/slk`.

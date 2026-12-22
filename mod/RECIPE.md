# slk: unread count and toggle

For people who already use [slk](https://github.com/gammons/slk), the Slack TUI: your unread count under the terminals, and one key to jump to slk and back. A small chip shows the workspace and its unread channels, and a click or a key goes to the terminal running slk, returns to where you were, or starts slk. It needs no tokens, no Slack app and no setup in slk, and it never touches the network.

![The slk chip under the terminals](preview.png)

## What you see

One bar, 28px high, on the `chrome` background with 8px side padding. It holds a single chip at the left: 20px high, 8px side padding, 5px radius, 6px between its parts.

- **Icon:** `chat.svg`, a 13px speech bubble with three dots, tinted. `foreground` when something is unread, else `dim`.
- **Label:** 12px. "Slack" and the active workspace's two-letter initials, as slk shows them: "Slack LL". Just "Slack" until slk has connected. `foreground` when something is unread, else `muted`.
- **Badge:** only when something is unread. 11px semibold `accent_foreground` on `accent`, 7px radius, 6px side padding. "3" is three unread channels in the active workspace, "+1" is one other workspace with unreads, "3 +1" is both.
- **Not running:** no badge; "not running" in 11px `dim` after the label.

All colors are theme tokens, so it follows light and dark themes.

## How it behaves

- **Click the chip, or run `slk.toggle`** (`ctrl-shift-s` in `keys.json`, "slk: go to Slack, or back" in the command palette):
  - slk runs somewhere else: its pane gets the focus, whatever space or tab it is in. If it has no pane (it was sent back with `terminal.park`), it gets a tab in the shown space.
  - slk has the focus: back to the pane you came from; to that pane's tab if the pane is gone; nothing if the tab is gone too.
  - slk isn't running: it starts in a new space called `slack`, in your home folder on this computer. If a space with that name is there from last time, slk starts in a new tab of it.
  - A second press within 5 seconds of starting slk does nothing, so you never get two.
- **The chip is lit** (`selected` background) while slk has the focus, and `hover` under the pointer. Its tooltip spells the badge out: "LL: 3 unread channels, and 1 other workspace with unreads", "LL: all read", or "Start slk".
- **The count is live:** it changes when slk's does, on a new message and on reading one. Muted channels don't count in the active workspace; slk leaves them out.
- **Agent statuses** (working, blocked, done, idle) play no part: slk is not an agent, and the chip looks the same whatever agents do.
- Nothing moves or animates, and there are no timers.
- **Notifications are slk's own:** its desktop notifications work in Herdr as they are. The mod adds none.

## Built from

- `mods/slk/main.js`: the view. `mods/slk/logic.js`: every decision, as pure functions without imports. `mods/slk/config.js`: `COMMAND`, the command that starts slk (`["slk"]`). `mods/slk/chat.svg`: the icon. `mod.json`: `"place": "none"` and the palette entry.
- It uses no shipped mods and takes no `props`.
- From `herdr`: `terminals`, `panes`, `spaces`, `focused`, `theme`, `home`, `run`, `nextCommand`. Commands: `pane.focus {pane}`, `tab.select {id}`, `terminal.keep {terminal, place}`, `space.new {name, folder, machine, argv}`, `tab.new {space, folder, argv}`.
- **Finding slk:** the live terminal whose `foreground.name`, or the file name of `foreground.argv[0]`, is `slk`. Once found, that terminal still counts while another program is in front of it (an editor slk opened), until its shell is back in front (`foreground.pid === pid`).
- **The count:** slk's window title, `slk LL (3) +1`, read with `/^slk(?: (\S+)(?: \((\d+)\))?(?: \+(\d+))?)?$/`. A title that doesn't match, such as an editor's, keeps the last count.
- **The way back:** `{pane, tab}` in `localStorage`, so it survives a restart.
- The only program it runs is slk, through `space.new` or `tab.new`. No `exec`, no `fetch`, no files read or written.

### Where it goes

Herdr's own layouts are read-only, so put the bar in a personal one: `herdr-app do layout.clone '{"name":"main","as":"my-layout"}'` if there is none yet. In a copy of `main`, replace the empty 8px `work-bottom` row under the terminals:

```json
{ "id": "work-bottom", "type": "block", "size": { "px": 28 }, "content": { "mod": "slk" } }
```

In any other layout, add the same block, with an `id` of its own, to a column that is always shown.

## Watch out

- `mod.json` says `"place": "none"` on purpose. With `"bottom"`, Herdr wraps the whole layout in a new root, and a copy of `main` loses its `"titlebar": "none"`: the system title bar comes back above the tabs.
- Commands only reach a shown copy. Put the bar in the sidebar and `slk.toggle` stops working while the sidebar is hidden.
- `mod.json` places nothing, so copying the folder alone shows nothing: the layout block is needed.
- `"machine": ""` in `space.new` matters: without it, a press from a space on another machine would start slk there.
- `COMMAND` runs in your interactive shell: programs and functions work, aliases don't. If slk isn't installed, the new tab shows the shell's "command not found".
- Quitting slk leaves its shell open, as with anything started this way. Starting slk again opens another tab beside it. From that shell, the way back stays the older one, not the shell.
- With several slk running, the chip follows the first it found.
- It needs slk 0.8.3 or newer, the first with unread counts in its window title; the format hasn't changed up to 0.66.0. Checked with slk 0.66.0 in demo mode, on the Herdr app 0.1.21 for macOS.

## Done when

- `herdr-app check` passes for `mods/slk`.
- With slk running and unread messages, the chip shows the same numbers as slk's window title in its pane header.
- Reading an unread channel in slk lowers the badge without a click.
- From another space, `herdr-app do slk.toggle` focuses slk and lights the chip; again, it focuses the pane you were in.
- After quitting slk, the chip says "not running". `slk.toggle` starts it again without a second `slack` space, and two presses in a row start only one.
- The chip is readable in a light and a dark theme.

// What the mod decides, apart from drawing: no imports, so node can test it.

/** The space the toggle starts slk in, as in the herdr TUI plugin. */
export const SPACE = "slack";

const count = (n, one, many) => `${n} ${n === 1 ? one : many}`;

/** slk's window title, "slk SW (3) +1": the active workspace's initials, its
 *  unread channels, and how many other workspaces have unreads. Just "slk"
 *  until a workspace is connected. Null when slk didn't set this title. */
export function parseTitle(title) {
  const m = /^slk(?: (\S+)(?: \((\d+)\))?(?: \+(\d+))?)?$/.exec(title ?? "");
  return m && { workspace: m[1] ?? "", unread: Number(m[2] ?? 0), other: Number(m[3] ?? 0) };
}

/** "3 +1", "3", "+1", or "" when everything is read. */
export function badge({ unread, other }) {
  return [unread > 0 && `${unread}`, other > 0 && `+${other}`].filter(Boolean).join(" ");
}

/** What the badge means, in words. Null: slk isn't running. */
export function tooltip(state) {
  if (!state) return "Start slk";
  const here = state.unread > 0 ? count(state.unread, "unread channel", "unread channels") : "all read";
  const others = state.other > 0
    ? `, and ${count(state.other, "other workspace", "other workspaces")} with unreads` : "";
  return `${state.workspace || "Slack"}: ${here}${others}`;
}

const isSlk = (p) => p?.name === "slk" || p?.argv?.[0]?.split("/").pop() === "slk";

/** The terminal running slk, or null. `known` is the address found last time:
 *  it wins over another slk, and still counts while a program slk opened (an
 *  editor) is in front. Once its shell is back in front, slk has quit. */
export function findSlk(terminals, known) {
  const live = terminals.filter((t) => t.state === "live" && t.foreground);
  const last = live.find((t) => t.address === known);
  if (last && (isSlk(last.foreground) || last.foreground.pid !== last.pid)) return last;
  return live.find((t) => isSlk(t.foreground)) ?? null;
}

/** The saved place to come back to, or null when there is none or it's damaged. */
export function readBack(text) {
  try { return JSON.parse(text || "null"); } catch { return null; }
}

/** What one press of the toggle does: the app commands to run, and the place
 *  to come back to. */
export function toggle({ slk, panes, spaces, focused, back, command, home }) {
  const here = focused ? { pane: focused.pane, tab: focused.tab } : null;
  if (!slk) {
    // Quitting slk leaves its space and shell: start there, not in a second one.
    const space = spaces.find((s) => s.named && s.name === SPACE && !s.machine);
    const start = space
      ? ["tab.new", { space: space.id, folder: home, argv: command }]
      : ["space.new", { name: SPACE, folder: home, machine: "", argv: command }];
    // From that shell there is nothing to go back to: keep the older place.
    return { steps: [start], back: space && focused?.space === space.id ? back : here };
  }
  if (focused?.terminal === slk.address) {
    if (back?.pane && panes.some((p) => p.pane === back.pane))
      return { steps: [["pane.focus", { pane: back.pane }]], back };
    if (back?.tab && spaces.some((s) => s.tabs?.some((t) => t.id === back.tab)))
      return { steps: [["tab.select", { id: back.tab }]], back };
    return { steps: [], back };
  }
  const pane = panes.find((p) => p.terminal === slk.address);
  const go = pane
    ? ["pane.focus", { pane: pane.pane }]
    : ["terminal.keep", { terminal: slk.address, place: "tab" }];
  return { steps: [go], back: here };
}

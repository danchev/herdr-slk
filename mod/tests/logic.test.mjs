// Unit tests for the mod's logic: node --test mod/tests/*.test.mjs
import test from "node:test";
import assert from "node:assert/strict";
import { parseTitle, badge, tooltip, findSlk, toggle, readBack } from "../mods/slk/logic.js";

const shell = { name: "zsh", pid: 10, argv: ["/bin/zsh", "-l"] };
const slkProc = { name: "slk", pid: 11, argv: ["slk"] };
const term = (address, foreground, more = {}) => ({ address, pid: 10, state: "live", title: "", foreground, ...more });

test("parseTitle reads every title slk sets", () => {
  const cases = [
    ["slk", { workspace: "", unread: 0, other: 0 }],
    ["slk SW", { workspace: "SW", unread: 0, other: 0 }],
    ["slk SW (3)", { workspace: "SW", unread: 3, other: 0 }],
    ["slk SW +1", { workspace: "SW", unread: 0, other: 1 }],
    ["slk SW (3) +1", { workspace: "SW", unread: 3, other: 1 }],
    ["slk ? (347) +12", { workspace: "?", unread: 347, other: 12 }],
    ["slk ÉÑ (1)", { workspace: "ÉÑ", unread: 1, other: 0 }],
  ];
  for (const [title, want] of cases) assert.deepEqual(parseTitle(title), want, title);
});

test("parseTitle is null for a title slk did not set", () => {
  for (const title of ["", undefined, "zsh", "slkk SW", "vim slk SW (3)", "slk SW (3) +1 more", "~/slk"])
    assert.equal(parseTitle(title), null, String(title));
});

test("badge matches the herdr TUI plugin's format", () => {
  assert.equal(badge({ unread: 3, other: 1 }), "3 +1");
  assert.equal(badge({ unread: 3, other: 0 }), "3");
  assert.equal(badge({ unread: 0, other: 2 }), "+2");
  assert.equal(badge({ unread: 0, other: 0 }), "");
});

test("tooltip says what the numbers mean", () => {
  assert.equal(tooltip(null), "Start slk");
  assert.equal(tooltip({ workspace: "SW", unread: 0, other: 0 }), "SW: all read");
  assert.equal(tooltip({ workspace: "", unread: 0, other: 0 }), "Slack: all read");
  assert.equal(tooltip({ workspace: "SW", unread: 1, other: 0 }), "SW: 1 unread channel");
  assert.equal(tooltip({ workspace: "SW", unread: 3, other: 1 }), "SW: 3 unread channels, and 1 other workspace with unreads");
  assert.equal(tooltip({ workspace: "SW", unread: 0, other: 2 }), "SW: all read, and 2 other workspaces with unreads");
});

test("findSlk finds slk by its process, wherever it was started", () => {
  const t2 = term("t2", slkProc);
  assert.equal(findSlk([term("t1", shell), t2], null), t2);
  const path = term("vps/t3", { name: "slk-0.66", pid: 9, argv: ["/opt/bin/slk", "--demo"] });
  assert.equal(findSlk([path], null), path);
});

test("findSlk ignores shells, finished terminals and other programs", () => {
  assert.equal(findSlk([], null), null);
  assert.equal(findSlk([term("t1", shell), term("t2", slkProc, { state: "finished" }), term("t3", null)], null), null);
  assert.equal(findSlk([term("t1", { name: "vim", pid: 12, argv: ["vim", "slk"] })], null), null);
});

test("findSlk keeps to the slk it already knows", () => {
  const t1 = term("t1", slkProc), t2 = term("t2", slkProc);
  assert.equal(findSlk([t1, t2], "t2"), t2);
  assert.equal(findSlk([t1], "t2"), t1);
});

test("findSlk still sees slk behind an editor it opened, not after it quit", () => {
  const editor = term("t2", { name: "nvim", pid: 12, argv: ["nvim", "/tmp/x"] });
  assert.equal(findSlk([editor], "t2"), editor);
  assert.equal(findSlk([editor], null), null);
  assert.equal(findSlk([term("t2", shell)], "t2"), null);
});

const world = (more) => ({
  slk: null, panes: [], spaces: [], focused: { pane: "p1", tab: "tab1", terminal: "t1" },
  back: null, command: ["slk"], home: "/h", ...more,
});

test("toggle starts slk in a slack space on this computer", () => {
  assert.deepEqual(toggle(world()), {
    steps: [["space.new", { name: "slack", folder: "/h", machine: "", argv: ["slk"] }]],
    back: { pane: "p1", tab: "tab1" },
  });
});

test("toggle reuses the slack space slk left behind", () => {
  const spaces = [
    { id: "far", name: "slack", named: true, machine: "vps" },
    { id: "auto", name: "slack", named: false, machine: null },
    { id: "s1", name: "slack", named: true, machine: null },
  ];
  assert.deepEqual(toggle(world({ spaces })).steps, [["tab.new", { space: "s1", folder: "/h", argv: ["slk"] }]]);
});

test("starting slk from the shell it left behind keeps the older way back", () => {
  const spaces = [{ id: "s1", name: "slack", named: true, machine: null }];
  const focused = { space: "s1", pane: "p2", tab: "tab2", terminal: "t2" };
  const back = { pane: "p1", tab: "tab1" };
  assert.deepEqual(toggle(world({ spaces, focused, back })).back, back);
  assert.deepEqual(toggle(world({ spaces, back: null })).back, { pane: "p1", tab: "tab1" });
});

test("toggle goes to slk and remembers where from", () => {
  const got = toggle(world({ slk: { address: "t2" }, panes: [{ pane: "p2", tab: "tab2", terminal: "t2" }] }));
  assert.deepEqual(got, { steps: [["pane.focus", { pane: "p2" }]], back: { pane: "p1", tab: "tab1" } });
});

test("toggle gives slk a tab when it has no pane", () => {
  assert.deepEqual(toggle(world({ slk: { address: "t2" } })).steps, [["terminal.keep", { terminal: "t2", place: "tab" }]]);
});

test("toggle on slk goes back, to the tab when the pane is gone, else stays", () => {
  const at = { slk: { address: "t2" }, focused: { pane: "p2", tab: "tab2", terminal: "t2" }, back: { pane: "p1", tab: "tab1" } };
  const spaces = [{ id: "s", name: "api", tabs: [{ id: "tab1" }] }];
  assert.deepEqual(toggle(world({ ...at, panes: [{ pane: "p1", tab: "tab1" }], spaces })),
    { steps: [["pane.focus", { pane: "p1" }]], back: at.back });
  assert.deepEqual(toggle(world({ ...at, spaces })).steps, [["tab.select", { id: "tab1" }]]);
  assert.deepEqual(toggle(world(at)).steps, []);
  assert.deepEqual(toggle(world({ ...at, back: null })).steps, []);
});

test("toggle works with nothing focused", () => {
  assert.equal(toggle(world({ focused: null })).back, null);
});

test("readBack: a damaged saved place counts as none", () => {
  assert.deepEqual(readBack('{"pane":4,"tab":2}'), { pane: 4, tab: 2 });
  for (const text of [null, "", "null", "{", "undefined"]) assert.equal(readBack(text), null);
});

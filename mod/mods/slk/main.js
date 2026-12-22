// slk, the Slack TUI, in the Herdr app: its unread count in a bar under the
// window, and one key (or click) to go to slk and back, or start it.
//
// Everything comes from Herdr's live data: which terminal runs slk, and the
// window title slk sets. No hooks, no network, no files, nothing to wire up.

import { View, div, svg } from "gpui-kit";
import { h_flex } from "gpui-base";
import { focused, home, nextCommand, panes, run, spaces, terminals, theme } from "herdr";
import { COMMAND } from "./config.js";
import { badge, findSlk, parseTitle, readBack, toggle, tooltip } from "./logic.js";

// How long a started slk gets to show up, so a second press doesn't start two.
const START_MS = 5000;

export default class Slk extends View {
  init(_props, cx) {
    this.known = null; // slk's terminal
    this.counts = null; // its last title, parsed
    this.startedAt = 0;
    cx.spawn(async (cx) => {
      for (;;) {
        const command = await nextCommand();
        // One failed press must not end the loop, or the key stays dead.
        try {
          if (command === "toggle") this.toggle();
        } catch (e) { console.log(`slk.toggle failed: ${e}`); }
        cx.notify();
      }
    });
  }

  /** slk's terminal now, or null. */
  find() {
    const slk = findSlk(terminals(), this.known);
    if (slk?.address !== this.known) this.counts = null;
    this.known = slk?.address ?? null;
    // An editor slk opened sets its own title: keep slk's last one.
    if (slk) this.counts = parseTitle(slk.title) ?? this.counts ?? parseTitle("slk");
    return slk;
  }

  toggle() {
    const slk = this.find();
    if (!slk && Date.now() - this.startedAt < START_MS) return;
    const { steps, back } = toggle({
      slk, back: readBack(localStorage.getItem("back")),
      panes: panes(), spaces: spaces(), focused: focused(), command: COMMAND, home: home(),
    });
    if (!slk) this.startedAt = Date.now();
    localStorage.setItem("back", JSON.stringify(back));
    for (const [name, args] of steps) run(name, args);
  }

  render() {
    const t = theme();
    const slk = this.find();
    const counts = slk ? this.counts : null;
    const unread = counts ? badge(counts) : "";
    const here = Boolean(slk) && focused()?.terminal === slk.address;
    return h_flex().id("root").size_full().items_center().px(8).bg(t.chrome).child(
      h_flex().id("slk").h(20).px(8).gap(6).items_center().rounded(5).cursor_pointer()
        .when(here, (el) => el.bg(t.selected))
        .hover((s) => s.bg(t.hover))
        .tooltip(tooltip(counts))
        .on_click(() => this.toggle())
        .child(svg("mods/slk/chat.svg").size(13).flex_none().text_color(unread ? t.foreground : t.dim))
        .child(div().text_size(12).text_color(unread ? t.foreground : t.muted)
          .child(counts?.workspace ? `Slack ${counts.workspace}` : "Slack"))
        .when(Boolean(unread), (el) => el.child(
          div().px(6).rounded(7).bg(t.accent).text_color(t.accent_foreground)
            .text_size(11).font_semibold().child(unread)))
        .when(!slk, (el) => el.child(div().text_size(11).text_color(t.dim).child("not running"))));
  }
}

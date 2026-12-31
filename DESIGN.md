# tuikit design guide

Every app built on tuikit should look like it belongs to one family, and feel calm: modern and easy to read, not
merely dense with information. This guide is the contract. It started from pulse, whose redesign from a cluttered,
htop-like grid into padded cards is what these rules preserve.

## The frame

```
                                                              ← one blank row of breathing room
 █▀█ █ █ █   █▀▀ █▀▀                     host  ·  up 3d  ·  ● live 1s
 █▀▀ █▄█ █▄▄ ▄▄█ ██▄   Overview   Processes   System   Learn
──────────────────────━━━━━━━━━━━━────────────────────────────────────
                                                              ← blank row
 ╭─ Card ──────────────── info ─╮ ╭─ Card ───────────────────────╮
 │                              │ │                              │
 │  27%   ● user 20%            │ │  14.4 GiB  of 24.0 GiB       │
 ╰──────────────────────────────╯ ╰──────────────────────────────╯
  ↑↓ select    enter details    / filter    ? all keys    q quit
```

- **Use `chrome.Screen`** for every frame. It owns the header, the rule, the margins and the footer, and fills the
  terminal exactly. Never print outside it.
- **The logo** is the app's name, two rows tall in half blocks, shaded along the theme gradient. It is the only
  decoration.
- **Tabs** sit beside the logo's lower half. The active one is bold, with an accent underline in the rule; the rest
  are muted. Give every tab a short name for narrow terminals. Number keys select tabs, and tabs are clickable.
- **The status** (right of the logo) lists context from least to most important, because narrow terminals drop items
  from the front. The last item is the app's state: live, paused, ended, connected…
- **The footer** shows at most six or seven hints for the current screen, ending with `? all keys` and `q quit`. Any
  question (`Kill process 123?`) replaces the footer through `chrome.Question`, never a modal.
- **Showing the past** (rewind) replaces the footer with `chrome.Timeline`: when, how long ago, and where that is in
  what the app remembers. `[` `]` step, `{` `}` jump between marked moments, a click on the bar goes there, and `esc`
  returns to live. The header says `◀ rewind`, in purple.
- **Menus and prompts are not modals either.** A choice between actions (reset soft, mixed or hard) is a focused
  card, `widget.Menu`, drawn in place of the card it is about (usually the detail beside a list), each item with its
  key and, muted below it, what it runs. Text to type (a branch name, a commit summary) goes in the footer through
  `chrome.Prompt`. Mark choices that lose work `Danger`, and say why one is `Disabled` rather than hiding it.

## Cards

- **Two card styles**, chosen by the user (`style.SetCards`; apps offer `--cards` and a `cards` setting, next to the
  theme). *Bordered*, the default: a faint rounded border with the title set in the top edge. *Filled*: no border, a
  background barely off the terminal's, a blank row above the title, two columns between cards beside each other and
  a blank row above the footer. Mono keeps borders, with a filled card's sizes. Never assume either: geometry comes
  from `widget.CardChrome`, `widget.CardTop`, `layout.GapX` and `chrome.Height`, which follow the setting, so read them
  when laying out, not into constants at startup.
- **Content lives in cards** (`widget.Card`): a title, an optional info string on the right of the title's row, one
  row of padding below it and two columns of side padding.
- **Whitespace separates, lines don't.** Cards are separated by gaps (`layout.Row`, `layout.Stack`), never by shared
  borders or ruled grids. Inside a card, use blank lines, not separators.
- **One headline per card.** A card leads with the one number that answers its question (`27%`, `14.4 GiB`) in
  `style.S.Big`, followed by a muted qualifier (`of 24.0 GiB`). Detail comes below it, never beside it.
- **The focused card** (where keys go) gets the highlighted border, or when filled a touch bluer background and its
  title in the accent colour. Only one at a time.
- **Help and Learn** are cards too: `chrome.Help`, and `learn.Render` inside a scrolling viewport.

## Colour

- **Colour means something, or it isn't there.** Text is the default and muted; colour marks values that need
  attention or that the user must tell apart. Labels, units and borders are never coloured.
- **Give each hue one meaning per app** and keep it everywhere, in charts, legends and tables alike. pulse: green is
  user work, red is kernel work or danger, cyan inbound, purple outbound, teal reads, orange writes.
- **Severity is a traffic light**, `style.Severity`: green, yellow, orange, red at 50, 75 and 90%. Don't invent other
  thresholds for "how full".
- **Always use roles and hues** from `style.C`, never hex values, so every theme works. Check new views in all four
  themes; tests should render them with `frametest.WithTheme`.
- **Mono must stay readable**: it shows alarm colours as bold, muted ones as faint, and bar segments as distinct
  glyphs. A view that depends on colour alone to carry meaning is wrong in mono too.

## Bars, graphs and numbers

- **Bars are thin** heavy rules (`━`) on a faint track, with half-cell precision (`widget.Bar`). Stacked bars
  (`widget.StackedBar`) always get a legend whose dots (`style.Dot`) match the segments, in mono as well.
- **History is an area graph** (`widget.Graph`) with the newest sample on the right; colour it solidly or as a heat
  scale. Normalise rates to the window's peak (`widget.Normalize`) with a sensible floor, and show the peak.
- **Numbers are short and aligned**: IEC units (`format.Bytes`: `14.4 GiB`), right-aligned in columns, two or three
  significant digits. Show names, not paths, in tables; full detail belongs in a detail view.
- **Lists are tables** (`widget.Table`): muted column titles, the sorted one in the accent colour with ▼ or ▲, the
  selection as a full-width highlighted row. Give each column a priority so narrow terminals drop the least useful
  first, and let one column (a name or command) take the width left over.

## Layout and size

- **Every view must fill every size**, from `chrome.MinWidth`×`chrome.MinHeight` (70×20) to ultrawide, in every
  theme, with no line too long or missing. Test it with `frametest.Check` across `frametest.Sizes`.
- **Degrade gracefully.** When space shrinks, drop the least important content first: an info string, then a
  graph's height, then a whole card. Never shrink text below readability or wrap tables.
- **Give the width to what needs it.** A list beside its detail takes no more than its rows need
  (`Table.Width`), so a short list of names leaves the room to the detail, where lines are long. Text meant to be
  read whole, such as a menu item's description or a key's help, wraps or gets its room rather than being cut with
  `…`; cut only what is repeated in full elsewhere, such as a message in a list whose detail shows it.
- **Hit-testing uses the same layout as drawing.** Compute geometry once (like `Header.Layout`) and use it for both,
  so clicks always land where things are drawn.

## Teaching

tuikit apps explain what they show. Every number a newcomer might not understand gets a `learn.Topic`: what it is,
why it behaves as it does, and its exact source (the kernel interface, git object or API endpoint). Link to it from
the help screen. When data is missing, say why and what would fix it, as pulse's `doctor` does.

## Checklist for a new view

1. Built from `widget.Card`s joined by `layout.Row` and `layout.Stack`, inside `chrome.Screen`.
2. One headline per card; no colour without a meaning; legends for every stacked bar.
3. Renders exactly at every `frametest.Sizes` entry in all themes (`style.Names()`) and both card styles
   (`style.CardStyles()`, `frametest.WithCards`), checked by a test.
4. Mono output passes `frametest.NoColour` and is still readable.
5. Footer hints updated; new keys listed in the help groups.
6. A Learn topic for anything that needs explaining.
7. Looked at with your own eyes: render screenshots with `ansisvg` before calling it done.

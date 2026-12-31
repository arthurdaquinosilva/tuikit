# Changelog

All notable changes to tuikit. The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and
versions follow [Semantic Versioning](https://semver.org/); below v1, minor versions may break the API.

## [Unreleased]

## [0.9.0] - 2026-12-30

### Added
- `Table.Width`: how wide a card the table needs to show every cell in full, for an app giving a short list only
  the room it needs and its detail the rest. `widget.CardInnerPad`: what a card adds around its content.
- DESIGN.md: give the width to what needs it, and wrap text meant to be read whole rather than cutting it.

### Changed
- A menu item's description (or why it is disabled) wraps below its label instead of being cut with `…`.
  `MenuLines` takes the menu's width, to count the lines a description takes: a breaking change.
- Help's key column widens to fit the longest keys (up to a third of a column), instead of cutting them at 12.

## [0.8.1] - 2026-12-16

### Fixed
- In mono with filled cards, a card keeps its border, but its body started a row above `widget.CardTop`, so clicks
  landed on the row above. Its body now starts at `CardTop`.

## [0.8.0] - 2026-12-16

### Added
- Filled cards: `style.SetCards("filled")` draws each card on a background barely off the terminal's, without a
  border, with a blank row above its title; cards beside each other get two columns between them, so gaps look even,
  and the frame a blank row above the footer. The focused card is a touch bluer, with its title in the accent colour.
  Mono keeps borders. `style.CardStyles`, `style.Cards`, `style.IsFilled`; `frametest.WithCards`.
- `widget.CardTop`: the rows above a card's body, for hit-testing.

### Changed
- `widget.CardChrome`, `layout.GapX` and `chrome.Height` are variables, not constants: they follow the card style.
  Code that used them in a constant must read them instead.

## [0.7.0] - 2026-12-15

### Added
- `chrome.Timeline`: the footer of an app showing its past, which pulse and harbor each had a copy of: the moment
  shown, a bar of all the readings remembered with the moments worth jumping to marked, and what a click on it means.
  `format.Elapsed` writes the time since: "45s", "3m 12s", "1h 05m".

## [0.6.1] - 2026-12-12

### Fixed
- `ansisvg` draws underlined (SGR 4) and struck-through (SGR 9) text, which it dropped: a screenshot of a view that
  marks cells that way, so that mono shows them too, now shows them.

## [0.6.0] - 2026-12-12

### Added
- `chrome.HelpScrolled`: the help screen from a line offset, with "a–b of n" in its info when the keys do not all
  fit; `chrome.HelpLines` gives the lines, so a caller knows how far it scrolls. `Help` is `HelpScrolled` at 0.

## [0.5.0] - 2026-12-12

### Added
- `widget.Table.Count`: what the rows in view show, for the "1–20 of 312" info, when an item takes more than one
  row (a graph with lines between its commits counts commits, not rows).

## [0.4.0] - 2026-12-11

### Added
- `widget.Menu`: a focused card of choices, each with its key, a description of what it runs, and Danger or
  Disabled marks; it scrolls to keep the selection in view. `chrome.Prompt`: a footer that asks for text.
  DESIGN.md says where each goes: menus replace the card they are about, prompts the footer, never a modal.

## [0.3.1] - 2026-12-11

### Fixed
- `learn.Render` wraps the intro, topic titles and sources as well as the body: in a narrow viewport they were cut
  off. A source's continuation lines align under it, and in a narrow column the "source" label gets a line of its
  own. It no longer panics in a viewport narrower than 4 cells, as a terminal reporting 0×0 gives.

## [0.3.0] - 2026-12-11

### Added
- `chrome.Logo.Colors`: an app can shade its logo in its own colours instead of the theme's gradient, so sibling
  apps tell apart at a glance. `style.Ramp` spreads colours evenly over n letters, blending between them.

### Fixed
- A logo with more letters than the gradient has colours started the gradient again; it is now spread over them.

## [0.2.0] - 2026-12-11

### Added
- `widget.Table`: rows under column titles in a card, the selected row highlighted, scrolled to keep it in view,
  with "1–20 of 312" in the card's info when not every row fits. `widget.FitColumns` drops columns by priority and
  gives the width left over to the flex column; `widget.Cursor` keeps a selection in view; `widget.PlainBar` is a
  bar for a selected row. pulse's process table and harbor's tables both use it.

## [0.1.0]

### Added
- First version, extracted from pulse v0.4.0: `style` (themes, `NO_COLOR`, mono glyphs), `layout`, `widget` (cards,
  bars, graphs, history ring), `chrome` (logo, header with tabs and status, footer, questions, help, the full-screen
  frame), `learn`, `format`, `ansisvg`, `termsetup`, and `frametest` for testing frames.
- DESIGN.md, the design guide all apps follow, and `examples/demo`.

### Fixed
- A card too narrow for its title drew its top edge one cell too wide.
- A footer with a status message now drops hints before cutting off the last one ("q quit").

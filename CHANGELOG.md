# Changelog

All notable changes to tuikit. The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and
versions follow [Semantic Versioning](https://semver.org/); below v1, minor versions may break the API.

## [Unreleased]

### Added
- First version, extracted from pulse v0.4.0: `style` (themes, `NO_COLOR`, mono glyphs), `layout`, `widget` (cards,
  bars, graphs, history ring), `chrome` (logo, header with tabs and status, footer, questions, help, the full-screen
  frame), `learn`, `format`, `ansisvg`, `termsetup`, and `frametest` for testing frames.
- DESIGN.md, the design guide all apps follow, and `examples/demo`.

### Fixed
- A card too narrow for its title drew its top edge one cell too wide.
- A footer with a status message now drops hints before cutting off the last one ("q quit").

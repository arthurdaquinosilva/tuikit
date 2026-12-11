# tuikit

Shared UI module for a family of terminal apps (pulse, and sibling tools for Docker and git). Changes here affect
every app, so:

- Follow DESIGN.md. Propose changes to it explicitly rather than drifting from it in code.
- Keep the API small and documented; every exported identifier has a doc comment. Breaking changes need a CHANGELOG
  entry and a minor version bump while below v1.
- Every component must fill its box exactly at every size and theme: test with `frametest`.
- After changing anything visual, check pulse still renders identically (`make screenshots` in ../pulse and
  `git status docs/`), unless the change is meant to be visible.
- `make check` before committing.

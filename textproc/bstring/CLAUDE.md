# bstring

Upstream's port (2026-12-25) plus one change, not sent yet:

- [ ] The `tests` variant needs `pkg-config` (`path:bin/pkg-config:pkgconfig`): meson looks up
  `check` with it, and on a machine without it `+tests` stops with "Tests requested but check
  library not found". On main since 2026-12-28; `+tests` builds and the test suite passes 3/3
  on macOS 15, 26 and 27 (runs 52474222939 and 52474263512). Left: a macports-ports PR, after
  the user's review. Normal builds don't get the dependency, so no revision bump.

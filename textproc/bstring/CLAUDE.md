# bstring

Upstream's port (2026-12-25) plus one change that upstream doesn't have yet.

## Next version bump

- [ ] Include the `tests` variant fix in the macports-ports update PR; no separate PR for it
  (Blake, 2026-12-28). Syncing the Portfile from upstream first drops it, so put it back:

  ```tcl
  variant tests description {Build and run tests} {
      depends_build-append    path:bin/pkg-config:pkgconfig \
                              port:check
  ```

  Why: meson looks up `check` with `pkg-config`. Without it installed, `+tests` stops with
  "Tests requested but check library not found". Normal builds don't get the dependency.
  Tested on macOS 15, 26 and 27: `+tests` builds and the suite passes 3/3 (blakeports commit
  c0a54fb, runs 52474222939 and 52474263512).

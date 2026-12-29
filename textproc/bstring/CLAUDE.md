# bstring

Identical to upstream (2026-12-25).

- [ ] `+tests` fails to configure on a freshly built VM (macOS_27, run 52457009549, 2026-12-29):
  meson finds no `pkg-config`, then "Tests requested but check library not found". Probably the
  variant needs a pkgconfig build dependency beside `port:check`; not confirmed yet.

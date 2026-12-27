# previous

Identical to upstream (2026-12-25).

## At the next update

- [ ] Add `platforms           {darwin >= 20}` after `categories`, the same
  minimum SDL3 has (macOS 11), so older systems stop at once instead of
  building subversion and other dependencies first. Include it in the next
  version update PR, not on its own (decided 2026-12-26). Tested 2026-12-26:
  builds on 11, 26 and 27; 10.15 and 10.5 i386 refuse with "previous is known
  to fail". With it, add a row to `PLATFORM_CUTOFFS.md` and drop the 10.5-10.15
  inputs from `build-previous.yml`.

## Known

- Doesn't build on the legacy runners: SDL3 is `known_fail` there. On 10.6 it
  stops earlier, at subversion 1.15.0 (`macos_keychain.c`: undeclared `kSecClass`
  and others; seen 2026-12-25), and so do 10.5 i386 and ppc. On 10.7 it stops
  at apr 1.7.6 (Trac [#73581](https://trac.macports.org/ticket/73581));
  subversion has no ticket. See
  `findings/broken-dependencies.md`.

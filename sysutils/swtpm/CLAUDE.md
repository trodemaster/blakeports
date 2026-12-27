# swtpm

Identical to upstream (2026-12-25).

## Open

- [ ] 10.5 i386: the dbus dependency (through glib2) fails, "#pragma GCC
  diagnostic not allowed inside functions". Trac
  [#74836](https://trac.macports.org/ticket/74836) (reported on ppc).
- [ ] 10.5 i386: brotli 1.2.1 fails first (`immintrin.h` not found, gcc-4.2;
  seen 2026-12-26). No Trac ticket.
- [ ] 10.5 ppc: libtpms fails there (`noreturn`), see `security/libtpms/CLAUDE.md`.

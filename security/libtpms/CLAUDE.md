# libtpms

## Open

- [ ] 10.5 ppc: gcc `-Werror`, `tpm2/RunCommand.c:105` "'noreturn' function
  does return" (`longjmp` isn't marked noreturn in 10.5's headers). No Trac
  ticket (checked 2026-12-26). 10.5 i386 builds.

## Known

- Identical to upstream: 0.10.3 merged 2026-12-26 (PR
  [#37993](https://github.com/macports/macports-ports/pull/37993)).
- `-Wno-missing-braces`: 0.10.3 fails without it on 10.10-10.14
  (`tpm2/NVDynamic.c:677`, `-Werror`).

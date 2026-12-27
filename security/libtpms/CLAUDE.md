# libtpms

## Open

- [ ] 10.5 ppc doesn't build: gcc `-Werror`, `tpm2/RunCommand.c:105`
  "'noreturn' function does return" (`longjmp` isn't marked noreturn in
  10.5's headers). Fixed by the change below. swtpm needs dbus there too,
  which is also broken (#74836). 10.5 i386 stops at libomp first (#74871).

## At the next update

- [ ] Patch `-Werror` out of `configure.ac` (`patchfiles patch-no-werror.diff`)
  and drop the `-Wno-missing-braces` block. Include it in the next version
  update PR, not on its own (decided 2026-12-26). Portfile and patch are on
  branch `test/libtpms` (`Portfile.fixed`, `files/`). Precedent: ideviceinstaller,
  poly2tri-c. Passed on 18 systems 2026-12-26: 10.5 ppc and 10.6 to 27.
  Upstream still hardcodes `-Werror` (master and stable-0.10, 2026-12-26);
  check again first.

## Known

- Identical to upstream: 0.10.3 merged 2026-12-26 (PR
  [#37993](https://github.com/macports/macports-ports/pull/37993)).
- `-Wno-missing-braces`: 0.10.3 fails without it on 10.10-10.14
  (`tpm2/NVDynamic.c:677`, `-Werror`).

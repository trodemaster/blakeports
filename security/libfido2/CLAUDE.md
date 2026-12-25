# libfido2

libfido2 links `libcbor` (`depends_lib-append port:libcbor`). libcbor's
library name carries its minor version (`libcbor.0.13.dylib`,
`libcbor.0.14.dylib`), so **libfido2's `revision` must be bumped whenever
libcbor's minor version changes**. See `devel/libcbor/CLAUDE.md` for the
2026-11-27 breakage (`fido2-assert` could not open `libcbor.0.13.dylib`) and
how CI missed it.

- This Portfile follows upstream macports-ports. Upstream's precedent for the
  rebuild is `libfido2: rebuild with libcbor.0.13` (2025-09-04).
- A libfido2 version update does not need this; only a libcbor soname change
  does.
- Check with `gh workflow run "Check dependents" --ref <branch> -f lib=libcbor
  -f base_ref=<sha>` (installs libfido2 from the old tree, upgrades libcbor
  from the new one, reports any binary linking a missing library).
- libcbor 0.15 is on hold for a separate reason (empty arrays and maps come
  back as NULL, libfido2 1.17.0 rejects them); see
  `devel/libcbor/CLAUDE.md`. When it lands it will change the library name again.

## Open

- [ ] 10.5 i386: clang `-Werror` rejects `patch-hid_osx.diff` (returns the
  address of a local buffer, reads an uninitialized variable). ppc only
  builds because `patch-werror.diff` hides it. No Trac ticket found
  2026-12-25.

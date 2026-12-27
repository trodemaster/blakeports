# netatalk

The Portfile is identical to upstream (2026-12-25).

## Open: dependencies on 10.5

Work through
[findings/leopard-netatalk-deps-worklist.md](../../findings/leopard-netatalk-deps-worklist.md)
one port at a time (reproduce with upstream's Portfile on cleaned 10.5 i386
and ppc, minimal fix, verify on all builders, write up, draft PR for review).
Since 2026-12-25 main has no copies of these ports, so the builders use
upstream's and netatalk may fail on 10.5. Each copy is on its own branch,
`port/<name>`: icu, libevent, libgcrypt, libomp, python314.

- [ ] **icu** — upstream PR [#36312](https://github.com/macports/macports-ports/pull/36312)
  (icu and icu-devel, `path:share/doc/libgcc/README:libgcc`) closed
  2026-11-03 after barracuda156 argued the libgcc dependency belongs in
  whatever implements `macports-libstdc++`, not in each port; opened Trac
  [#74656](https://trac.macports.org/ticket/74656) for guidance. Kept:
  branch `port/icu`, test branch `test/icu-libgcc` on origin and the
  fork branch `devel/icu-libgcc-dep`. Once fixed upstream: delete all
  three, then cache upstream icu on packages.jibb.tv.
- [ ] **libomp** — destroot fails on 10.5: `libgomp.1.dylib` is moved but the
  old openmp-3.8.1 build doesn't make it. Trac
  [#74871](https://trac.macports.org/ticket/74871), filed 2026-12-26. Fix
  tested on branch `test/libomp`, PR [#38027](https://github.com/macports/macports-ports/pull/38027) open since 2026-12-26; it replaces
  `port/libomp`. Once merged, delete both branches.
- [ ] **libevent** — next. Trac [#74414](https://trac.macports.org/ticket/74414);
  blakeports patch guards `#pragma GCC diagnostic` for gcc ≥ 12. Reproduced
  with upstream's port on 10.5 i386 and ppc 2026-12-26.
- [ ] **libgcrypt** — widen `gcc-4.2` blacklist to `*gcc-4.2` (llvm-gcc-4.2
  fails on McEliece asm, i386). No Trac ticket; re-prove on upstream (1.12.5).
- [ ] **python314** — `_hmac` SIMD blake2 needs `posix_memalign` on 10.5;
  blakeports presets the `-msse`/`-mavx2` checks to no. Re-prove on
  upstream (3.14.11); [#73578](https://trac.macports.org/ticket/73578) is
  closed (`_blake2`).

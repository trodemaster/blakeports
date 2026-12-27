# nrsc5

## Open

- [ ] 10.5 (i386 and ppc): libusb 1.0.30, needed through rtl-sdr, doesn't
  build. Trac [#74242](https://trac.macports.org/ticket/74242); fixed in
  libusb's main, not released. Wait for the next libusb release.
- [ ] 10.6: doxygen 1.18.0_1, needed through rtl-sdr, doesn't link
  (`___cxa_thread_atexit` isn't exported by macports-libcxx). Trac
  [#74872](https://trac.macports.org/ticket/74872), filed 2026-12-26.
  nrsc5 itself is not the cause.

## Known

- Identical to upstream: 3.3.1 merged 2026-12-26 (PR
  [#37997](https://github.com/macports/macports-ports/pull/37997)).
- `reinplace` on `CMakeLists.txt` makes `nrsc5 -v` report the version
  instead of "unknown" (the release tarball has no git data).
- `USE_FAAD2` is on by default. The build clones faad2 from GitHub and
  applies nrsc5's HDC patch, so there is no faad2 dependency. The HDC patch
  isn't expected to be accepted by faad2.
- The ppc condition around `USE_NEON`/`USE_SSE` stays as it is.

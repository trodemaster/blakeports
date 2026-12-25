# nrsc5

## Open

- [ ] macports-ports PR for 3.3.1 (upstream has 3.2.0). Draft in the orac
  vault: `Computer/blakeports/open/macports-ports nrsc5 3.3.1 update.md`.
- [ ] 10.5 (i386 and ppc): libusb 1.0.30, needed through rtl-sdr, doesn't
  build. Trac [#74242](https://trac.macports.org/ticket/74242); fixed in
  libusb's main, not released. Wait for the next libusb release.
- [ ] 10.6: doxygen failed there in October; re-check.

## Known

- `reinplace` on `CMakeLists.txt` makes `nrsc5 -v` report the version
  instead of "unknown" (the release tarball has no git data).
- `USE_FAAD2` is on by default. The build clones faad2 from GitHub and
  applies nrsc5's HDC patch, so there is no faad2 dependency. The HDC patch
  isn't expected to be accepted by faad2.
- The ppc condition around `USE_NEON`/`USE_SSE` stays as it is.

# previous

Identical to upstream: 4.6 (r1901, released 2026-12-29) with the
`platforms {darwin >= 20}` cutoff (SDL3 needs macOS 11), merged 2026-12-30 (PR
[#38082](https://github.com/macports/macports-ports/pull/38082)). Built and
started on 11, 12, 13, 14, 15, 26 and 27. Nothing open.

## Known

- The cutoff was tested on 4.5, 2026-12-26: builds on 11, 26 and 27; 10.15
  and 10.5 i386 refuse with "previous is known to fail". `build-previous.yml`
  offers only 11 and later.
- Upstream releases by commit to trunk, not by tarball: the release is the
  "Updating trunk to version X" commit.

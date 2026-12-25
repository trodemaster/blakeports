# libcbor

libcbor's shared library name carries the minor version: 0.13.0 installs
`libcbor.0.13.dylib` (the name in the 2026-11-27 report below and in the
2025-09-04 libfido2 rebuild, `6a2116bf7b3` upstream). A minor bump is
therefore a binary-incompatible change for everything linked against it.

**Every update that changes the minor version (0.13 → 0.14, 0.14 → 0.15)
needs a `revision` bump of every port that links libcbor**, in the same
change. Today that is `security/libfido2`. A patch bump (0.14.0 → 0.14.1)
keeps the library name.

## Don't override the library name in the port

Upstream sets it on purpose. `src/CMakeLists.txt` (v0.13.0, v0.14.0, v0.14.1)
sets `SOVERSION ${MAJOR}.${MINOR}` and the Mach-O compatibility version to
`MAJOR.MINOR.0`, and refuses to configure once the major version is not 0
until the scheme is changed (a pointer to libcbor issue 52). While libcbor is
0.x, every minor release is allowed to break the ABI, and its changelog says
when one does: the unreleased section after 0.14.1 lists "ABI BREAKING"
(`cbor_incref` and `cbor_decref` become inline and are no longer exported,
so a binary linked against the old library fails to resolve them).

Forcing a major-only name (`libcbor.0.dylib`) in the port would make an old
libfido2 load the new library and then fail at symbol lookup at run time,
instead of failing early with a missing file. It would also make the port
differ from upstream macports-ports for no gain. The version in the name is
the safe signal; the cost is the revbump, and the CI check enforces it.

## Why it matters

MacPorts only rebuilds a dependent when its own version or revision changes.
Without the bump, a machine that had libfido2 installed keeps binaries that
still ask for the old library:

```
Could not open /opt/local/lib/libcbor.0.13.dylib: Error opening or reading file (referenced from /opt/local/bin/fido2-assert)
```

Neither 0.14.0 (merged upstream 2026-07-26; its library is `libcbor.0.14.dylib`)
nor 0.14.1 (2026-11-18; same name) bumped libfido2. The break was reported on the 0.14.1 PR on 2026-11-27
(macports-ports PR #36855, neverpanic). The fix is a libfido2 revision bump
upstream; blakeports mirrors upstream for both ports.

## Why CI missed it

`build-libcbor.yml` removes libcbor *and* libfido2, builds only libcbor, and
runs only for `devel/libcbor/**`. `build-libfido2.yml` runs only for libfido2
changes and builds it fresh against whatever libcbor is installed. Nothing
ever put an old libfido2 binary next to a new libcbor.

MacPorts' own rev-upgrade hides it too: after `port upgrade libcbor` it finds
the broken libfido2 and rebuilds it from source. That repairs one machine; it
does not replace the revbump (the binary archives stay stale for everyone who
installs from them, and the rebuild happens on every user's machine).

## How to check a libcbor change

```bash
gh workflow run "Check dependents" --ref <branch> \
  -f lib=libcbor -f base_ref=<sha of the tree with the old version>
```

It installs the dependents from `base_ref`, switches to the branch's tree
(MacPorts' automatic rev-upgrade switched off), upgrades what is outdated and
fails if an installed binary links a library that no longer exists. Validated
2026-11-29 on `macOS_26` and `macOS_27`: libcbor 0.13.0 → 0.14.1 with libfido2
unchanged fails (6 binaries need `libcbor.0.13.dylib`); with libfido2
`revision 1` it passes. See `scripts/check-dependents`.

## Open

- [ ] **libcbor 0.15.x on hold** (latest 0.15.2, 2026-12-19) — it returns NULL handles for empty
  arrays/maps/strings and libfido2 1.17.0 rejects them (`set_attstmt({})`
  → `FIDO_ERR_INVALID_ARGUMENT`, reproduced 2026-11-17; libfido2's own
  tests still pass). Fix is libfido2 PR [#1018](https://github.com/Yubico/libfido2/pull/1018),
  merged to its main 2026-11-30 (GitHub shows it closed), not yet in a
  release (latest is 1.17.0). 0.14.1 has two low-severity advisories fixed
  in 0.15.1 and 0.15.2 (GHSA-395p-m7q2-jqh7; GHSA-jjp4-73pq-ppx9, not in
  default builds). 0.14.1 (security only) committed 10392db, built on all 19
  runners; upstream PR [#36855](https://github.com/macports/macports-ports/pull/36855)
  merged 2026-11-18 (blakeports matches it). Trac [#74715](https://trac.macports.org/ticket/74715) filed. Bump 0.15 once libfido2
  releases the fix; that also needs a libfido2 revision bump upstream.
  Decision 2026-11-29: no patch import; wait for the next libfido2
  release. Tags run about yearly (1.16.0 2025-05-06, 1.17.0 2026-04-15),
  so expect 1.18 around March-April 2027. The libfido2 revbump for libcbor 0.14 (upstream
  PR [#37335](https://github.com/macports/macports-ports/pull/37335))
  merged 2026-11-30 (upstream is at revision 1; blakeports stays at 0,
  since it has no revbumps). libfido2 is the only port that uses libcbor.

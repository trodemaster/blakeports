# Broken ports that affect the ports we maintain

One row per failure in someone else's port, or in one of ours, that stops a
maintained port from building on some system. Last checked 2026-12-26: the
first full `Refresh cache` run, which cleaned every runner with macOS 14 or
older and installed everything from upstream's ports. No new failures.

Keep it current: update it after every Refresh cache run, when a ticket is
filed or closed, and when a listed port gets a new version. Details of one
port's own problems stay in that port's `CLAUDE.md`.

## Has a Trac ticket

| Broken port | Systems | Blocks | Failure | Ticket |
|---|---|---|---|---|
| libomp 3.8.1 | 10.5 i386 | bstring, libfido2, libtpms, nrsc5 (all through clang-11) | destroot: `libgomp.1.dylib` doesn't exist | [#74871](https://trac.macports.org/ticket/74871), ours, new. Moving that file only for 20.1.6 and later builds on 10.5 i386, 10.6, 10.7, 10.13, 10.15, 14, 26 and 27 (2026-12-26, branch `test/libomp`); PR [#38027](https://github.com/macports/macports-ports/pull/38027) open |
| libevent 2.1.13 | 10.5 ppc and i386 | netatalk | `event.c:1358`: `#pragma GCC diagnostic` inside a function, gcc-4.2 | [#74414](https://trac.macports.org/ticket/74414), new; has a fix in a comment. Reported for ppc only; i386 fails the same way |
| dbus 1.16.6 | 10.5 i386 (ppc per the ticket) | swtpm (through glib2) | `config-loader-expat.c:227`: same pragma error | [#74836](https://trac.macports.org/ticket/74836), new; reported for ppc only, i386 fails the same way |
| libusb 1.0.30 | 10.5 ppc and i386 | nrsc5 (through rtl-sdr) | `darwin_usb.c:995`: `kUSBVendorString` | [#74242](https://trac.macports.org/ticket/74242), new; fixed in libusb's main, waiting for a release |
| doxygen 1.18.0 | 10.6 | nrsc5 (through rtl-sdr) | link: `___cxa_thread_atexit` | [#74872](https://trac.macports.org/ticket/74872), ours, new |
| apr 1.7.6 | 10.7 | previous (through subversion) | `apr_general.h:107`: `__has_builtin(__builtin_offsetof)` rejected by Xcode 4.6.3 clang | [#73581](https://trac.macports.org/ticket/73581), accepted ("Will fix"), filed for 1.7.5 |
| SDL3 | 10.15 and older | previous | marked `known_fail` | [#72761](https://trac.macports.org/ticket/72761), assigned. Not a bug to chase: SDL3 needs macOS 11 |
| icu 78.3 | 10.5 i386 | netatalk and others, only when icu is built from source | links libgcc's libstdc++ without depending on libgcc | [#74656](https://trac.macports.org/ticket/74656), ours, new. Hidden for now: icu installs from the cache |

## No Trac ticket

Checked 2026-12-26 against Trac's open tickets for each port (custom query on
the port field) and by error text.

| Broken port | Systems | Blocks | Failure | Proven on the current version? |
|---|---|---|---|---|
| libtpms 0.10.3 (ours) | 10.5 ppc | libtpms, swtpm | `tpm2/RunCommand.c:105`: "'noreturn' function does return", `-Werror` | Yes, 2026-12-26. Patching `-Werror` out of `configure.ac` builds on 10.5 ppc and 10.6 to 27 (branch `test/libtpms`); held for the next libtpms update |
| brotli 1.2.1 | 10.5 i386 | swtpm; also curl, freetype, gnutls | `c/enc/matching_tag_mask.h:12`: `immintrin.h` not found, gcc-4.2 | Yes, 2026-12-26. Including `emmintrin.h` instead builds on 10.5 i386, 10.7, 15 and 27 (branch `test/brotli`); PR [#38028](https://github.com/macports/macports-ports/pull/38028) open. Not a gcc-4.2 blacklist: curl needs brotli, and that would take its build dependencies from 1 port to 55 |
| subversion 1.15.0 | 10.5 ppc and i386, 10.6 | previous (its fetch) | `macos_keychain.c:467`: `errSecSuccess`, `kSecClass` and others undeclared | Yes, 2026-12-25. No ticket needed for us: previous will require macOS 11 from its next update |
| libfido2 1.17.0 (ours) | 10.5 i386 | libfido2 | clang `-Werror` rejects `patch-hid_osx.diff` | Not reached now: libomp fails first |
| libgcrypt | 10.5 i386 | netatalk | llvm-gcc-4.2 fails on `mceliece6688128f.c` | No: last seen with 1.12.3 (October), now 1.12.5. #73821 (thread-local storage, ppc) is a different failure |
| python314 | 10.5 i386 | netatalk and others | `_hmac` doesn't load: `posix_memalign` missing on 10.5 | No: last seen with 3.14.7 (October), now 3.14.11. #73578 (closed) and #74361 are about `_blake2` |

subversion and apr only matter for previous, which SDL3 blocks on the same
systems anyway, so fixing them wouldn't make it build.

## To confirm

- libgcrypt and python314 on 10.5 i386, with the current versions.
- libfido2 on 10.5 i386, once libomp is fixed.

## What builds where

After the full clean run on 2026-12-26 (26: the test run the same day):

| System | Builds | Fails |
|---|---|---|
| 10.5 i386 | libcbor | bstring, libfido2, libtpms, swtpm, netatalk, nrsc5 |
| 10.5 ppc | bstring, libcbor, libfido2 | libtpms, swtpm, netatalk, nrsc5 |
| 10.6 | bstring, libcbor, libfido2, libtpms, swtpm, netatalk | nrsc5 |
| 10.7 to 10.15 | all seven | |
| 11 | all eight (with previous) | |
| 12, 13, 14 | all nine (with previous and snowemu) | |
| 26 | all nine (with previous and snowemu) | |

"Builds" includes ports installed as a binary from the official mirrors, so it
doesn't prove each one compiles there. previous isn't tried on 10.15 and older
(it needs SDL3).

# netatalk_client on macOS 27: worklist

One entry per atomic change. Nothing here is posted upstream: the user
approves each text first, and no PR goes in until upstream welcomes one.
Issues may link to the blakeports patch. netatalk-client only, never macFUSE.

Patches rebased on upstream `main` at
[7bdddf39](https://github.com/Netatalk/netatalk-client/commit/7bdddf39ab8d9af7f33bf75befda17c295b36635)
on 2026-12-30. The findings below were checked at
[de759669](https://github.com/Netatalk/netatalk-client/commit/de759669de8de71a9e5c89c1612201fdc6ed6e6a)
on 2026-11-23. Search for duplicates again before filing.

Evidence levels: **source** = read in the code; **CI** = shown on the macOS_27
runner; **live** = shown on a FSKit mount. "Live (Oct)" means it was shown
with the 1.0.0-era build in October (see CLAUDE.md) and not repeated since.

## Remaining changes

| # | Change | Patch | Upstream issue | Evidence |
|---|---|---|---|---|
| 1 | Mount without `/dev/macfuse0`, through FSKit | [fskit](files/patch-fuse-macos-fskit.diff) | part of [#386](https://github.com/Netatalk/netatalk-client/issues/386) | source, live |
| 2 | Unmount on macOS | [unmount](files/patch-fuse-macos-unmount.diff) | part of #386 | source, live |
| 3 | `/Volumes` mount points macFUSE creates | [volumes](files/patch-fuse-macos-volumes-mountpoint.diff) | part of #386 | source, live |
| 4 | `afpc fs exit` leaves the volume mounted, no logout | [exit-reply](files/patch-fuse-manager-exit-reply.diff) | not filed | source, live (fixed) |
| 5 | SIGTERM to a mount daemon: not unmounted, no logout | [sigterm](files/patch-sigterm-ending-hook.diff) | not filed | source, live (fixed) |
| 6 | A dead daemon's mount is not released | [dead-mount](files/patch-fuse-macos-dead-mount.diff) | not filed | source, live (fixed, but see below) |
| 7 | Manager sends a daemon two exit commands | in 4's patch | not filed | source |
| 8 | `afpgetstatus host:port` fails | [getstatus](files/patch-getstatus-host-port.diff) | not filed | source, CI |
| 9 | A daemon reads no replies while it ends | [ending-replies](files/patch-ending-replies.diff) | not filed | source, live (fixed) |

### 1. Mount without `/dev/macfuse0`

`check_mountpoint()` in `fuse/commands.c` refuses every macOS mount unless
`/dev/macfuse0` exists. Only the kernel extension creates it; FSKit has no
device. Nothing passes `-o backend=fskit`, and the kernel backend is still
macFUSE's default. Test group: `backend`.

### 2. Unmount on macOS

`fuse_unmount_volume()` in `fuse/daemon.c` is compiled out on macOS and
returns -1, so `afpc fs unmount` fails. `afpc fs mount --foreground` also
gives up after one attempt there (`fuse/client.c`). Groups: `unmount`,
`busy`, `foreground`.

### 3. `/Volumes` mount points

FSKit mounts must be under `/Volumes`, which is root's. macFUSE's helper
creates a missing directory there and removes it on unmount, but
`check_mountpoint()` requires it to exist. Group: `mountpoint`.

### 4 to 7. Shutdown

All live on macOS 27.2.1, macFUSE 5.5.0, upstream de759669.

**4.** The manager's `send_exit_to_socket()` writes the command byte, then
shuts the socket down and closes it. The mount daemon's
`fuse_scan_extra_fds()` sets SO_RCVTIMEO after accept(), and closes the
connection if that fails. macOS refuses setsockopt() with EINVAL once the
peer has closed (a socketpair shows it, and the byte is still readable), so
the command is dropped unread. The manager waits 10 s, then its SIGTERM ends
the daemon with the volume mounted (see 5). The patch keeps the connection
until the daemon answers. Linux is not known to be affected.

The October `exit-unmount` patch is gone: 9 covers what it was for, the
wait during the unmount.

**5.** SIGTERM and SIGINT set `exit_program = 2` (`lib/loop.c`), which leaves
the main loop without the ending hook that unmounts. The patch asks for the
ending, as an exit command does; a second signal ends the loop at once. Not
macOS-specific in the source; shown on macOS only.

**6.** stat(2) on a dead FSKit mount gives ENXIO (6); `mount_is_dead()`
accepts only ENOTCONN. ENXIO alone was not enough (run 45422321640): the
manager probes as it reaps the daemon, and the mount may not answer for a
minute. On macOS the patch skips that probe, as the daemon has ended, and
forces the unmount of this user's macFUSE mount found in the mount table, in
a child the manager does not wait long for.

Left, in macFUSE: after a kill just after the mount or during writes, access
is sometimes unanswered for 60 to 64 s, and the path cannot be mounted again
until then. The module logged nothing for 64 s (run 45422321640), and with
the forced unmount macFUSE ended the unmount after 62 s (run 45423494557).
Never seen after an idle kill. A request under way at the kill fits, but is
not shown: seven kills in run 45425913479, five with `daemon_timeout=10`, all
ended at once. The tests report it as TODO.

**9.** From the exit on, the main loop served no descriptor, so a request of
the ending timed out: each unmount waited 5 s for afpGetVolParms (log of run
45422321640), and two used up the manager's 10 s. The patch serves the
servers, only, until the ending is done; exits now take under 1 s.

### 8. `afpgetstatus host:port`

Usage says `getstatus [afp_url|ipaddress[:port]]`, but `cmdline/getstatus.c`
brackets every address that has a colon as IPv6, so `127.0.0.1:10548` ends in
`getaddrinfo: nodename nor servname provided`. The `afp://` form works.
Not macOS-specific. Shown by upstream's own `test_afpgetstatus.t` on a
non-default port: 12 of 16 fail.

## Fixed upstream since the last snapshot (patches dropped)

- Truncating through an open fork: PR #394.
- FUSE thread writing into a returned stack frame: PR #410 (row 30).

Port-only, not an upstream bug: MacPorts' macfuse puts a FUSE 2
compatibility `fuse.h` in `${prefix}/include`. Now an include path in the
Portfile instead of a patch.

## macFUSE 5.5.0 (MacPorts since 2026-11-07)

- Fixes the hang after the daemon dies (#1201) and adds `daemon_timeout`.
- Works around an FSKit data corruption bug (#1188): empty READ replies now
  fail with EIO. A file that changes size on the server can give read errors
  (group `remote`).
- Sends FUSE_FLUSH on close and FUSE_REMOVEXATTR. `notify` is still
  unimplemented; #1207 (zero timeouts), #1222 (size changed elsewhere) and
  #1232 (extension stops being enabled) are open.
- Ships a newer privileged helper. Going 5.4.0 to 5.5.0 and back on far-star
  (2026-11-23), the first 5.5.0 mount asked for an admin password, and then
  5.4.0 logged `fsmodule.macfuse-local not enabled` and no longer mounted.
  Whether enabling only "macFUSE" restores it is not known.

## Tests (`tests/`)

Run by `Build netatalk_client` on macOS_27; results show as annotations.

| Test | What | State |
|---|---|---|
| `port test` | upstream's unit tests | pass, CI |
| `upstream-tests.sh` | upstream's `afpcmd`/`afpgetstatus` tests against `port:netatalk` on loopback | 36 pass, 2 skip (Linux only), CI run 45327708994 |
| `fskit-test.sh` | live FSKit mount tests, one group per entry above | see the runs below |

Upstream's `test_afpcmd_interactive.t` is Linux-bound (`ps -C`, `/tmp` not
resolved to `/private/tmp`, a local test account) and is not run.

Runs (tests changed after the first; 65 and 66 match macFUSE #1222: TODO):

| Run | Exit patches | Failures |
|---|---|---|
| 45334492759 | none | 11, some test faults |
| 45338383682 | none | exit 25, 27, 30; SIGTERM 31, 33; dead 34, 35 |
| 45338753151 | exit-unmount | the same seven |
| 45339838075 | both | 31, 33, 35 |
| 45340300388 | exit-reply | 31, 33, 34, 35 |

Later runs, with exit-reply and 5; from 45423494557 with 6's forced unmount
and 9. The dead group was rewritten twice, so numbers differ:

| Run | Failures |
|---|---|
| 45422321640 | SIGTERM: daemon ends late; dead: hang, not released |
| 45423494557 | dead: path not mountable (62 s); 12 that follow from it |
| 45424178133 | none (the kill right after the mount was not tested) |
| 45424644347 | hang after a kill during writes (now TODO) |
| 45425251130 | hang after a kill right after the mount (now TODO) |
| 45425913479 | none |
| 45426426386 | none counted; the hang after both kills (TODO), 60 and 64 s |

macOS 15 and 26 (both variants build, +fuse unit tests pass, no mounts): run
45516556584.

Snapshot 20261227 (2026-12-30): builds and unit tests pass on 12, 14, 15, 26
and 27 (run 52883079595; its one failure was our rewrite of upstream's
refused-port test, fixed since). Mount tests on 27.3.1, macFUSE 5.5.0: 86 ok,
none counted, only #1222 (run 52885361982). The hang after a kill did not
show in that run; it was intermittent before.

macOS 13 (2026-12-30): `+fuse` hung in configure because Apple clang 14.0.3
(CLT 14.3.1) loops forever on `__typeof__(int (int a)) f;` in C, which is how
macFUSE's `fuse3/fuse.h` declares its Darwin functions
(`FUSE_DARWIN_EXTEND_FUNCTION`). `FUSE_DARWIN_ENABLE_EXTENSIONS=0` hangs too. The
Portfile blacklists clang 1403 to 1599 for `+fuse`, as `port:sshfs` does (Trac
[#72517](https://trac.macports.org/ticket/72517)); 13 then builds with
macports-clang-17. All six versions pass (run 52887162532).

The macos-27 VM, rebuilt 2026-12-28, was set up again on 2026-12-30: macFUSE's
helper (`setup_macfuse=true`), the `/Library/Filesystems/macfuse.fs` link, and
both the "macFUSE" and "macFUSE (local)" modules. With only "macFUSE" on, 5.5.0
refuses the mount and logs `fsmodule.macfuse-local not enabled` (run
52884527298), though nothing passes `-o local`. The runner ("node") also needs
two prompts allowed: administer the computer, and files on a network volume.
A rebuild loses all of this, and the mount tests then skip while CI is green.
DeskVNC on far-star can drive the VM's screen (saved there as "Golden Gate"). Enable modules under **By Category**:
toggles under By App fail with EPERM (macFUSE #1194). Run these tests on the
runners only, not on far-star.

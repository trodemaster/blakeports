# Platform cutoffs

Ports in BlakePorts that refuse to install below a minimum OS version, and
why. A cutoff is set with `platforms {darwin >= N}` in the Portfile; MacPorts
then reports the port as unsupported on older systems instead of trying to
build it.

Keep this table in step with the Portfiles. To list every cutoff:

```bash
grep -rn --include=Portfile -E '^platforms .*>=' . | grep -v _resources
```

## Cutoffs

| Port | Minimum | Darwin | Set in | Why |
|---|---|---|---|---|
| [vd_agent](sysutils/vd_agent/Portfile) | macOS 11 Big Sur | `>= 20` | `5d147a1` | Not recorded; the port also requires Xcode 15 or later |
| [previous](emulators/previous/Portfile) | macOS 11 Big Sur | `>= 20` | the 4.6 update | SDL3 requires macOS 11 or later |
| [netatalk_client](net/netatalk_client/Portfile) | macOS 12 Monterey | `>= 21` | `7f979a5` | Matches macFUSE 5.x's own minimum |
| [SwiftKHD](sysutils/SwiftKHD/Portfile) | macOS 13 Ventura | `>= 22` | `7400e96` | Upstream requires macOS 13 or later |
| [ekctl](sysutils/ekctl/Portfile) | macOS 13 Ventura | `>= 22` | this commit | Upstream requires macOS 13 or later |
| [omlx-app](aqua/omlx-app/Portfile) | macOS 15 Sequoia | `>= 24` | `78b72ad` | Requires macOS 15; a `pre-fetch` check also enforces it |
| [quickrecorder](aqua/quickrecorder/Portfile) | macOS 27 | `>= 27` | this commit | Only used on macOS 27; a `pre-fetch` check also enforces it |

Other ports maintained in MacPorts (libfido2, libtpms, swtpm, nrsc5) follow
upstream's supported systems, so they have no local cutoff. The ones set on
2026-10-23 were removed on 2026-12-25.

## Adding a cutoff

1. Put `platforms {darwin >= N}` after `license` in the Portfile, with a
   one-line comment giving the reason.
2. Remove anything that only applied below the cutoff: `os.major` patch
   branches, patch files, and `legacysupport` lines that no longer apply.
3. Drop the inputs and matrix entries for the excluded systems from
   `.github/workflows/build-<port>.yml`.
4. Run `portindex`, then `port lint --nitpick <port>`.
5. Add a row here, plus a detail section if the reason takes more than a
   line.

## Darwin versions

| Darwin | macOS | Darwin | macOS |
|---|---|---|---|
| 9 | 10.5 Leopard | 20 | 11 Big Sur |
| 10 | 10.6 Snow Leopard | 21 | 12 Monterey |
| 11 | 10.7 Lion | 22 | 13 Ventura |
| 12 | 10.8 Mountain Lion | 23 | 14 Sonoma |
| 13 | 10.9 Mavericks | 24 | 15 Sequoia |
| 14 | 10.10 Yosemite | 25 | 26 Tahoe |
| 15 | 10.11 El Capitan | 27 | 27 (Darwin skipped 26) |

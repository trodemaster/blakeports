# CLAUDE.md — macports-cache

## Purpose

macports-cache is a local HTTP server that caches MacPorts binary archives (`.tbz2` files) and serves them to MacPorts clients on the local network. The primary use case is avoiding repeated from-source builds for ports that take a long time to compile, especially on beta OS versions (macOS 26 Tahoe) or vintage build machines (macOS 10.5–10.7).

MacPorts already has a binary archive protocol — this server speaks that protocol for a self-hosted cache, so no changes to MacPorts itself are needed.

## How MacPorts binary archives work

MacPorts checks `archive_sites.conf` for configured servers before compiling from source (`buildfromsource ifneeded` is the default). For each port it constructs a URL:

```
{base_url}/{subport}/{archive_filename}.tbz2
{base_url}/{subport}/{archive_filename}.tbz2.rmd160
```

Where `archive_filename` encodes the platform:
```
{portname}-{version}_{revision}+{variants}.darwin_{os_major}.{arch}
```

It fetches the archive and a signature (`.sig`, then `.rmd160`), verifies the signature with a key from `pubkeys.conf` (`.pub` keys for `.sig`, `.pem` keys for `.rmd160`), then installs. If fetching or verification fails it falls back to building from source (unless `-b` binary-only mode is set).

The filter in `portarchivefetch.tcl` also checks `cxx_stdlib` and `delete_la_files` fields in `archive_sites.conf` against the local MacPorts config before even attempting to fetch — these must match or the server is silently skipped. `setup-client.sh` detects the Darwin kernel version and writes the correct values.

## Signing — the critical detail

MacPorts uses RSA PKCS#1 v1.5 with RIPEMD-160 hashing. The signature must use the Teletrust OID `1.3.36.3.2.1` in the DigestInfo structure — this is what `openssl dgst -ripemd160 -sign` produces.

**Go 1.22+ uses the ISO OID `1.0.10118.3.0.49` for RIPEMD-160** when you call `rsa.SignPKCS1v15(rand, key, crypto.RIPEMD160, hash)`. This is a different OID and OpenSSL rejects the signature.

The fix in `main.go` (see `rmd160DigestInfo` and the `sign` function): manually construct the DigestInfo bytes with the Teletrust OID and sign with `hash=0` (raw bytes, no DigestInfo wrapping by Go). This produces signatures that verify correctly with both MacPorts OpenSSL and the `openssl` CLI.

Do not change this signing approach without re-running the compatibility test:
```bash
# Sign with Go-generated key, verify with MacPorts openssl
/opt/local/bin/openssl dgst -ripemd160 -verify pubkey.pem \
    -signature archive.tbz2.rmd160 archive.tbz2
```

### signify `.sig` — needed for build-dependency planning

The signer also writes a signify (Ed25519) `.sig` next to every `.rmd160`, with a
second key published as `signify.pub`. Fetching would work with `.rmd160` alone, but
before planning a port's build dependencies MacPorts checks `archive_site_local` for
the archive **and a signature of the official mirrors' type**, which is `.sig`
(`portutil.tcl` `_eval_archive_available`, `archive_sigtype(macports_archives) sig` in
`_resources/port1.0/fetch/archive_sites.tcl`). With only `.rmd160` on the server, every
cached archive counted as unavailable: on a clean Leopard VM all 6 checks in one run came
back `0 0`, so every dependency's whole build toolchain was planned, and every port got
a distfile prefetch next to its archive fetch.

Those prefetches also set off a base bug: when the archive arrives, base cancels the
distfile job, and if that job had already finished the cancel goes to its old worker
thread and aborts whatever download that thread is doing now ("Transfer cancelled",
then a silent "Archive not available, building locally"). Traced on Leopard: the
cmake distfile job's cancel killed the 167 MB `gcc10-bootstrap` archive download.
Serving `.sig` removes the prefetches, so this no longer happens to us.

Format (OpenBSD signify, what `signify -V -p key.pub -x file.sig -m file` expects):
two lines, `untrusted comment: ...` then base64 of `"Ed" || keynum[8] || data`, where
data is the 32-byte public key or the 64-byte Ed25519 signature of the whole archive
(not a digest, so the signer reads each archive into memory). The private side is
`.signify.key` in `-key-dir` (base64 of keynum || seed, mode 0600). That's this server's
own format, not signify's passphrase-protected one. Test after any change:
```bash
/opt/local/libexec/macports/bin/signify -V -p signify.pub -x archive.tbz2.sig -m archive.tbz2
```

## File structure

```
tools/macports-cache/
├── main.go                   Server and signer
├── upload.go                 HTTP uploads
├── recipe.go                 Upstream recipe check
├── upload_test.go            Tests for both (GOWORK=off go test ./...; needs git, tar, bzip2)
├── go.mod / go.sum           One external dep: golang.org/x/crypto/ripemd160
├── Makefile                  Build, install, day-to-day management
├── config.mk                 Git-ignored local overrides (PORT, CACHE_DIR, MOUNT)
├── README.md                 User-facing docs
├── CLAUDE.md                 This file
└── scripts/
    ├── submit-archive.sh     Run on build machines to push archives to cache
    ├── cache-ports.sh        Build ports and publish as they finish ("Cache ports" and "Refresh cache" workflows)
    ├── on-mirror.sh          Does an official mirror already serve this archive?
    ├── prune-cache.sh        Delete archives the cache no longer needs ("Prune cache" workflow)
    └── setup-client.sh       Run on client machines to configure MacPorts
```

The cache directory layout on disk:
```
CACHE_DIR/
├── .privkey.pem              RSA-2048 private key, mode 0600
├── .signify.key              signify (Ed25519) private key, mode 0600
├── pubkey.pem                RSA public key, served at GET /pubkey.pem
├── signify.pub               signify public key, served at GET /signify.pub
└── {subport}/
    ├── {imagename}.tbz2
    ├── {imagename}.tbz2.rmd160
    └── {imagename}.tbz2.sig
```

## Key design decisions

**Publishing via file share, or HTTP PUT from macOS 12 on.** Older build machines mount the cache directory (AFP/SMB) and copy archives directly. Modern macOS can't serve a share Leopard can mount (no AFP server, Leopard is SMB1-only), which is why production uses netatalk on darkstar. This means:
- The share path needs no authentication logic in the server (uploads do, see below)
- `submit-archive.sh` needs only `bash`, `cp`, `cmp` — runs on Mac OS X 10.5
- Server auto-signs newly-arrived archives every 15 seconds (configurable via `-sign-interval`)
- Additionally signs on-demand if a `.rmd160` or `.sig` GET arrives before the scan fires (HTTP mode only)

**Uploads (`upload.go`).** From macOS 12, a process writing to a network volume needs a
privacy permission (TCC) that a CI job can't get, so those machines upload:
`PUT /<port>/<archive>.tbz2` with `Authorization: Bearer <token>` and
`X-Checksum-Sha256`. The archive is written to `*.part` and renamed only after its size,
checksum and recipe pass. Answers: 201 stored, 422 refused recipe or damaged archive,
401 token, 400/411/413 bad request, 503 can't check the recipe now.
`PUT /upload-check` answers 204 if the token is right, so a job fails before a long build,
not after. Nothing can be read or deleted this way.

**Recipe check (`recipe.go`, `-recipes`).** Only archives built from an upstream Portfile
are published, because clients trust whatever the cache signs. Each archive carries its
Portfile as `+PORTFILE`; the checker computes its git blob id and looks for it in a bare
clone of macports-ports `master`, so any revision ever committed passes, and a local
change or an unmerged PR doesn't. An unknown recipe triggers a `git fetch` (at most every
5 minutes). It's enforced in `sign`, so archives copied over the share are covered too:
they stay unsigned, which clients ignore, and the journal says `REFUSED`. It doesn't see a
change that is only in `files/` or a PortGroup. Found necessary 2026-12-25: a python314 built
from an old blakeports copy was one job away from being published.

**Single file server, no routing logic.** `http.ServeFile` handles GET requests at `/{portname}/{filename}`. MacPorts constructs the exact URL it needs based on its own platform — the server just has to have the file.

**Keypairs generated on first run.** The RSA and signify private keys live in `-key-dir` (default the cache directory; `.privkey.pem` and `.signify.key`, mode 0600); `pubkey.pem` and `signify.pub` are (re)written into the cache directory on every start. If a private key is lost, a new one is generated and all client machines need to re-run `setup-client.sh`.

**Multiple platforms coexist naturally.** The platform is encoded in the filename. No routing or platform-detection logic in the server.

## macports-cache server flags

```
-port int           HTTP listen port (default 8030); 0 = sign only, no HTTP
-dir string         Cache directory, also the file-share root
-key-dir string     Where .privkey.pem and .signify.key live (default: -dir); pubkey.pem and signify.pub are always written to -dir
-recipes path       Bare clone of macports-ports master; refuse archives not built from one of its Portfiles
-upload-addr addr   Accept uploads (HTTP PUT) here; needs -recipes and -upload-token-file
-upload-token-file  File holding the upload token (32+ characters)
-sign-interval dur  How often to scan for unsigned archives (default 15s)
```

The signer skips archives modified within the last interval (still arriving over the
share) and re-signs any archive newer than its `.rmd160` or `.sig`, or missing either
(replaced on resubmit; the first start after adding `.sig` signs the whole cache).

## Production deployment: packages.jibb.tv on darkstar

The live cache is **`http://packages.jibb.tv`** (named after `packages.macports.org`):
Caddy `file_server` serves `/media/blake/jonesfarm/macports-packages` over plain HTTP,
LAN-only; this tool runs beside it with `-port 0` as the `macports-signer` systemd unit;
build machines submit as `macports`/`macports` through the `[packages]` share, which
darkstar exports twice: macOS 12 and older (the legacy VMs among them) use the netatalk volume
(`mount_afp afp://macports:macports@darkstar.jibb.tv/packages /Volumes/packages`), and
macOS 13+ uses the Samba share (`mount_smbfs //macports:macports@darkstar.jibb.tv/packages /Volumes/packages`).
Samba's share is limited to the `macports` user and writes files owned by it, 0644/0755.
Clients' `archive_sites.conf` entry is named `jibb_archives`. All of the darkstar side
(unit, Caddy site, afp.conf, account script) is in machine-cfg `darkstar/macports-packages/`.
Go isn't installed on darkstar: cross-compile with
`GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build` and copy the binary over.

The launchd/Makefile flow below is for running a standalone server on a Mac.

## Makefile targets

- `make install` — build, install to `~/bin/macports-cache`, write launchd plist, load agent
- `make reinstall` — rebuild and reload without touching cache data (use after code changes)
- `make uninstall` — unload agent and remove binary/plist; cache data is left untouched
- `make submit PORTNAME=xxx [MOUNT=path]` — wrapper around `submit-archive.sh`
- `make setup-client HOST=xxx` — wrapper around `setup-client.sh` (requires sudo)
- `make status` — launchd list + `GET /status`
- `make logs` — `tail -f` the log

## submit-archive.sh behavior

MacPorts 2.x keeps every installed port as a finished archive at
`software/{portname}/{imagename}.tbz2`, the same file archive_sites clients fetch, so the
script only copies those (verified on leopard-ppc: `curl-8.23.0_0+ssl.darwin_9.ppc.tbz2`).
That holds only where base defaults to `portimage_mode archive`. Where Pextlib's
`fs_clone_capable` reports the software dir can clone (10.15 and later, and the Lima
runners), MacPorts 2.12 defaults to `portimage_mode directory` and keeps no `.tbz2`, so a
port built from source leaves nothing to submit ("warning: no archive for ...").
`setup-client.sh` sets `directory_and_archive` there; ports built before that have to be
rebuilt to get an archive. On 10.12–10.14 `fs_clone_capable` throws (even on APFS), base
falls back to `archive`, and the `.tbz2` is already kept.
It skips files already on the share with the same name and size, copies to `*.part`
then renames, and with no port names submits every installed port. `-a N` skips archives
modified in the last N seconds: MacPorts writes a freshly built archive in place
(`portinstall.tcl` `create_archive`), so a running build can expose a partial one. `-q`
stays silent when there's nothing to submit. There is no repacking: the old "tar up a
directory image" path was for pre-2.0 layouts and has been removed. Archives an official
mirror already serves are skipped (`-M` turns that off); see "Keeping the cache lean".

**The cache is for dependencies only.** Ports in the blakeports tree (and their
subports) are never submitted: a cached archive of one would stand in for the Portfile
a CI build is meant to test. The denylist is the tree's `PortIndex` (`-x`, default the
blakeports checkout the script lives in; `cache-ports.sh` runs `portindex` first and
passes its own). With no `PortIndex` the script refuses to submit anything rather than
risk publishing blakeports ports. This also covers any blakeports override of a common
dependency, which then always builds from source on the legacy VMs.

## cache-ports.sh behavior

Driven by the `Cache ports` workflow: directly on a modern runner, over ssh on a legacy
VM. It uploads over HTTP on macOS 12+ (Darwin 21; the workflow passes the `CACHE_UPLOAD_TOKEN`
secret) and mounts the share over AFP before that (`PACKAGES_UPLOAD_URL` or
`PACKAGES_SHARE_URL` override it). It configures the VM as a client (so cached
dependencies install as binaries), checks that the cache accepts archives, then for each
spec runs `port install` in the background and calls `submit-archive.sh -a 120 -q` every
`PUBLISH_INTERVAL` (60s) until it exits, then flushes. Each dependency reaches the cache
about a minute after it finishes, so failed, timed-out or cancelled runs keep their work.
`mount` reports the share under `/private/tmp`, so `MNT` is built from the physical path.

**Why macOS 12+ doesn't mount the share.** macOS's Network Volumes privacy setting (TCC)
denied the writes on 12, 13 and 14 (`Operation not permitted`), and on 27 they hung on a
prompt nobody saw. SIP is on, so a script can't grant it. curl runs through sudo because
macOS 15 and later also guard local network access, from which root is exempt.

**Not on macOS_15** (since 2026-11-20): the official buildbots cover its
dependencies, so the workflow leaves it out.

The install's output goes to a log (followed on stdout with `tail -f`); if it failed with
"X cannot be built while Y is active" (gcc vs libunwind-headers on Leopard), it deactivates
Y, retries up to 3 times, and reactivates Y afterwards, as `scripts/install-deps` does.

## Refresh cache workflow

`.github/workflows/refresh-cache.yml` rebuilds every port we maintain in MacPorts from a
clean start and publishes the dependencies, so runners and cache match upstream. Per runner:
`cache-ports.sh --publish-only` (saves what is installed; the job stops if it fails),
`scripts/cleanupmacports`, then `cache-ports.sh` with `FORCE_SYNC=1`.

```bash
gh workflow run refresh-cache.yml                                    # macOS 14 and older, all ports
gh workflow run refresh-cache.yml -f runners="lion leopard"          # some runners
gh workflow run refresh-cache.yml -f runners=lion -f ports=nrsc5 -f clean=false
```

- **It uninstalls everything but curl and git** on the runners it's given (`clean=false`
  skips that). Don't start it while a runner holds a test build you still need.
- macOS 14 and older only (16 runners); 15, 26 and 27 are left out on purpose.
- Started by hand for now; a schedule comes later.
- The runner table in the workflow lists each runner's extra ports and known failures. A
  known failure doesn't fail the job, and one that builds reports
  `built-was-known-failure`: take it off the list. Keep the list in step with
  `findings/broken-dependencies.md`.
- A port built from a changed Portfile (a test of an open PR) is refused by the recipe
  check, which is reported but doesn't fail the job.
- Tested 2026-12-26 on lion, snowleopard and macOS_26 without cleaning, then on those,
  leopard and leopard-ppc with cleaning.

## Keeping the cache lean

The cache should hold only what clients can't get elsewhere: dependencies built for
platforms or variants the official buildbots don't publish (all of Leopard, non-default
variants such as `curl +ssl` or `git +pcre`, and ports the buildbots skip). Before this
flow existed, about 80% of the cache (7.9 GB of 9.5 GB, Oct 2026) duplicated archives fcix
already served. Every client's `archive_sites.conf` lists the official mirrors next to
`jibb_archives` (and `macports.conf` prefers `mirror.fcix.net`), so a duplicate is never
needed. Two places enforce this:

**At submit time, `submit-archive.sh`** asks `on-mirror.sh` about each archive it would
copy, after the same-name-and-size and `-a` checks, and skips one that a mirror has.
`on-mirror.sh` sends a HEAD request for `<port>/<archive>.tbz2` to each URL in
`OFFICIAL_MIRRORS` (default fcix over https, then MIT `bos.us.packages.macports.org` over
plain http, because system curl on old OS X can't do modern TLS; MacPorts' curl is used when
installed). Only a 200 counts as mirrored. A 404, timeout or outage means "submit it",
so a failed check makes the cache too big rather than leaving a client without an archive.
`cache-ports.sh` publishes every minute, so it exports `MIRROR_MEMO` (a temporary file)
listing archives already found on a mirror, and each archive gets one check per run.

**Afterwards, `prune-cache.sh`**, run weekly by the `Prune cache` workflow
(`.github/workflows/prune-cache.yml`) on a modern runner that mounts the share over SMB.
Scheduled runs delete; manual dispatches default to `dry_run`. For each `<port>/*.tbz2` it
applies the first matching rule and deletes the archive and its `.rmd160`:

1. `blakeports`: the port directory is in the checkout's PortIndex (the workflow runs
   `portindex` first). This is a safety net for the deps-only rule.
2. `mirrored`: `on-mirror.sh` says an official mirror has it. The buildbots often
   publish after we cached something.

It also deletes `*.part` files older than a day (left by an interrupted copy) and removes
empty port directories. It refuses to run unless `-m` holds `pubkey.pem`, so a wrong mount
path can't delete anything. Output is one `PRUNE <reason> <bytes> <path>` line per
archive plus a summary line, which the workflow turns into a job summary table.

**Why there is no "older version" rule.** A rule of "delete an archive once a newer one
for the same port, variants and platform has been on the share for 30 days" was built and
dropped before it ever ran. The real cache showed that older versions keep being
submitted after newer ones, because legacy VMs pin older versions:
`curl-ca-bundle` 8.22.0 arrived after 8.23.0_1, `py314-setuptools` 80.10.2 after 84.2.1,
and `py314-meson` 1.12.0 `darwin_9` after 1.12.1. `darwin_any`/`any_any` noarch archives
are shared by every OS, so several versions really are in use at once. Neither "newest
mtime" nor "highest version" says which ones are dead. Every outdated archive in that
data was on fcix anyway, so the `mirrored` rule removed it. What's left is pinned
versions that only we have, and those are worth keeping.

Known limits, and how to change the flow:

- **Unused-but-unmirrored archives are never removed.** An archive for a version no
  client asks for any more stays forever. The right signal is the last download:
  Caddy's access log on darkstar records every fetch. A prune by "not fetched in N days"
  has to run on darkstar (or read logs exported from it), not in a GitHub Action.
- **Mirror checks are sequential**: about 1000 HEAD requests (roughly 4 minutes for 815
  archives). Parallelize in `prune-cache.sh` if the cache grows a lot.
- **Changing what counts as mirrored**: edit `OFFICIAL_MIRRORS` in `on-mirror.sh`. Both
  scripts use it. Keep at least one plain-http mirror for Leopard.
- **Adding a prune rule**: add it to the `while read` loop in `prune-cache.sh`. The first
  matching rule wins, and cheap local checks go before the network check. Also add a counter
  (`n_<reason>`), the summary line, and the header comment.

## setup-client.sh behavior

Runs on each MacPorts machine that should consume from the cache. Every CI job runs it
(modern and legacy) through `scripts/preparemacports`, so all runners are clients; the
legacy cleanup keeps only curl and git and relies on the cache for the toolchain. It:

1. Downloads `pubkey.pem` from the server (default `http://packages.jibb.tv`) to `/opt/local/share/macports/jibb_archives-pubkey.pem`, and `signify.pub` to `/opt/local/share/macports/jibb_archives.pub` (a missing `signify.pub` is a warning, not an error)
2. Appends both paths to `/opt/local/etc/macports/pubkeys.conf`
3. Appends an entry to `/opt/local/etc/macports/archive_sites.conf` with:
   - The server URL
   - `cxx_stdlib libc++` or `libstdc++` depending on Darwin major version (threshold: 13)
   - `delete_la_files yes` or `no` depending on Darwin major version (threshold: 13)
4. Adds `archive_site_local <server URL>/` to `/opt/local/etc/macports/macports.conf` (left alone if already set to another value). Base decides whether to skip a port's build-time dependencies by looking for its archive on `archive_site_local` and the official mirror only (`_eval_archive_available` in `portutil.tcl`); `archive_sites.conf` entries are not consulted until the fetch. Without this a port served only by the cache (all of Leopard) still has its whole build toolchain planned and installed before the cached archive is fetched: `libgcc15` on a clean 10.5 VM planned texinfo, autoconf, `ld64-127` and `llvm-3.3` even though `libgcc15-15.3.0_0+stdlib_flag.darwin_9.i386` was in the cache. The check asks for a `.sig`, so this only works once the server publishes them (see "signify `.sig`" above). Before that it had no effect.
5. Adds `portimage_mode directory_and_archive` to `macports.conf` (left alone if set to anything else), but only where `fs_clone_capable` on the software dir returns true, asked through `port-tclsh` the way `macports.tcl` picks its default. There the default keeps installed images as directories only, so there would be no archive to publish (seen 2026-11-07: Big Sur, Catalina, macOS 12 and the Lima runners submitted nothing). Everywhere else it removes the line if an earlier run added it: on 10.12–10.14 `fs_clone_capable` throws, and with a directory mode forced, `_activate_files` (`registry2.0/portimage.tcl`) calls it without a `catch`, so every activation failed ("Failed to activate libcxx", sierra/highsierra/mojave, 2026-11-08 to 11-17).

## Common tasks

**After changing PORT or CACHE_DIR:**
```bash
make reinstall   # rewrites plist with new values and reloads
```

**Key rotation (e.g. after cache dir wipe):**
```bash
make restart     # new key generated on start; re-run setup-client on all clients
```

**Check what's in the cache:**
```bash
curl http://localhost:8030/status
find ~/Library/Caches/macports-cache -name "*.tbz2" | sort
```

**Manually verify a signature:**
```bash
/opt/local/bin/openssl dgst -ripemd160 \
    -verify ~/Library/Caches/macports-cache/pubkey.pem \
    -signature ~/Library/Caches/macports-cache/portname/archive.tbz2.rmd160 \
    ~/Library/Caches/macports-cache/portname/archive.tbz2
```

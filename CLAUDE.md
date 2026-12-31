# CLAUDE.md - AI Assistant Guide for BlakePorts

## Project Overview

BlakePorts is a personal MacPorts repository with custom ports and automated CI/CD workflows. It serves as:
1. A development environment for MacPorts Portfiles
2. A staging area before submitting ports to the official macports-ports repository
3. A CI/CD pipeline for testing ports across multiple macOS versions

## Repository Structure

```
blakeports/
├── .github/workflows/     # GitHub Actions workflow definitions
├── _resources/            # MacPorts build system files (synced from upstream)
│   ├── macports1.0/      # MacPorts core resources
│   └── port1.0/          # Port groups, compilers, fetch settings
├── audio/                 # Audio category ports
│   └── nrsc5/            # HD Radio software-defined radio
├── devel/                 # Development category ports
│   └── libcbor/          # CBOR protocol library
├── emulators/            # Emulator category ports
│   └── previous/         # NeXT computer emulator
├── net/                   # Networking category ports
│   ├── netatalk/         # AFP file server (with netatalk4 subport)
│   └── openssh9-client/  # Legacy SSH compatibility client
├── security/             # Security category ports
│   └── libfido2/         # FIDO2 authentication library
├── textproc/             # Text processing category ports
│   └── bstring/          # Better String library
├── docker/               # Docker configurations for runners
├── scripts/              # Build and utility scripts
├── PortIndex             # MacPorts port index file
├── PortIndex.quick       # Quick port index lookup
└── setupenv.bash         # Environment setup for MacPorts
```

## Key Files

| File | Purpose |
|------|---------|
| `setupenv.bash` | Sources MacPorts environment (PATH, MANPATH) |
| `PortIndex` | Generated port index - run `portindex` to regenerate |
| `.cursorrules` | Comprehensive MacPorts development rules and conventions |
| `README.md` | User-facing documentation with quick reference |
| `AGENTS.md` | Agent instructions for session workflow |
| `findings/` | Write-ups of CI investigations (evidence and conclusions); index in `findings/README.md` |
| `PLATFORM_CUTOFFS.md` | Ports with a minimum OS (`platforms {darwin >= N}`), why, and how to add one — update it with any new cutoff |

## Open Work

Keep this list current: add items when work is left for a later session,
remove them when done. Detail lives in the linked findings.

**Ports maintained in MacPorts** — open items and known details are in each
port's own `CLAUDE.md` (`net/netatalk`, `audio/nrsc5`, `security/libtpms`,
`security/libfido2`, `devel/libcbor`, `sysutils/swtpm`, `emulators/previous`,
`emulators/snowemu`, `textproc/bstring`). Read it before working on the port
and update it there, not here.

**Broken dependencies** — every broken port that blocks one we maintain, with
its Trac ticket, is in [findings/broken-dependencies.md](findings/broken-dependencies.md).
Update it after each Refresh cache run and when a ticket is filed or closed.

- [ ] 10.5 i386: libomp #38027 (merged 2026-12-30) and brotli #38028 (merged
  2026-12-28) are done. The libtpms fix (10.5 ppc) waits for its next update.
  Confirm first: libgcrypt, python314 and libfido2 on 10.5 i386.

**omlx-app** — far-star's oMLX serves Hindsight for the Claude Code sessions on
far-star, umac and darkstar, so an upgrade there interrupts all of them.

- [ ] Wait for the stable 0.8.10 (skip 0.8.10.dev2), then follow "Upgrading
  far-star while Hindsight depends on it" in
  [aqua/omlx-app/CLAUDE.md](aqua/omlx-app/CLAUDE.md).

**netatalk_client on macOS 27 (FSKit)** — on main since 2026-11-24;
`net/netatalk_client/WORKLIST.md`. Nothing posted upstream without approval.

- [ ] Snapshot 20261227 is green: mount tests on macOS_27 (run 52885361982),
  builds and +fuse unit tests on 12, 13, 14, 15, 26 and 27 (run 52887162532). A rebuilt
  macOS_27 VM skips the mount tests until macFUSE is set up again (WORKLIST.md). Left: macFUSE sometimes
  holds a killed daemon's mount for a minute, and #1222 (both TODO in the
  tests). Issue texts are drafted in the orac vault,
  `Computer/blakeports/open/netatalk-client *.md`, and wait for the user's review.
- [ ] Keep working netatalk_client upstream: file the issues (after the
  user's review) and open PRs for fixes, one at a time.
- [ ] Get blakeports' `netatalk_client` into MacPorts. The port is already
  there at 0.9.4 (macports-ports PR
  [#32573](https://github.com/macports/macports-ports/pull/32573), checked
  2026-12-06), so this is an update PR, reviewed by the user first.
- [ ] far-star: ports restored (macfuse 5.4.0, October netatalk_client); the
  user still has to re-enable the macFUSE extension there ("macFUSE (local)" too,
  at least with 5.5.0).

**MacPorts CDN speed** — Trac [#65160](https://trac.macports.org/ticket/65160)
(slow Fastly cache misses). ryandesign enabled `beresp.do_stream` on
2026-11-13 and asked whether it helps.

- [ ] 2026-11-18: posted far-star numbers (Fastly first fetch ~4 MB/s,
  fcix ~22, second fetch ~18; ping ranks Fastly first). 2026-11-19:
  saagarjha confirmed the same (uses fcix for a year); posted the
  `preferred_hosts mirror.fcix.net` workaround. By 2026-11-29 (checked 2026-12-27):
  Fastly blames the 1-day `Surrogate-Control`, jmroot says that doesn't match
  Fastly's docs, and nobody has said the setting was changed. Nothing is asked
  of us. Runner data from `Fetch speed` runs 44440298079 and
  44453169662; findings/ write-up not done.

**lima-devl (macOS guests)** — per-patch detail in
[sysutils/lima-devl/TODO.md](sysutils/lima-devl/TODO.md). Nothing goes
upstream without the user's review.

- [ ] 2.3.2-dev.20261224 with the reviewed patches (B2 r23, A1 r5, U1 r1, P1 r20) is
  on main since 2026-12-27, CI green on 15, 26 and 27 (run 52230916379), installed on
  far-star and umac; new macOS 15, 26 and 27 guests pass on far-star, and umac's rebuilt
  macOS 15 (`macOS_15`, 2026-12-28) passes before and after a restart.
  Left: the user's manual test.
- The 15, 26 and 27 runner VMs run headless (`video.display: "headless"`) since 2026-12-28, all
  rebuilt that way. To see a screen, use any VNC app (since 2026-12-31): `umac.jibb.tv:5915`,
  `far-star.jibb.tv:5926` or `:5927`, user `blake`, password `MACOS_PASSWORD` in `lima_mac/.envrc`
  (git-ignored, the same on far-star and umac). Dotfiles are never applied; `dotfiles.sh` in
  lima_mac does it by hand.
- Stop or restart a runner VM with `make stop-NN` / `restart-NN` in lima_mac, not a bare
  `limactl stop`: that can leave the runner's session open on GitHub and jobs sit queued.
- [ ] PRs: A1, users-before-mounts (U1), B2 and P1 each have a local branch, a fresh-session
  review and a PR text in the orac vault (`Computer/blakeports/open/lima *.md`). Left: the
  user reads each diff and text and signs off. Order: A1 and U1, then B2, then P1; A1 before
  any macOS 27 setup screen fix.
- [ ] Upstream, waiting for replies (none by 2026-12-26): issue
  [#5953](https://github.com/lima-vm/lima/issues/5953)
  (`suppressFirstLoginSetup` broken on 27) and the password reply on
  [#5516](https://github.com/lima-vm/lima/issues/5516).

**Toolchain reporting** — done, on main 2026-12-16, verified on every runner
2026-12-17: every workflow that builds ports prints the port's active
toolchain (`.github/actions/toolchain-report`, `scripts/getsysteminfo`), and
`updatemacports` the compiler base is rebuilt with. (Check dependents: give
`base_ref=origin/main`, not `main`.)

**Refresh cache workflow** — `refresh-cache.yml`, started by hand; see
`tools/macports-cache/CLAUDE.md`.

- First full run 2026-12-26: all 16 runners green, 7 to 24 minutes each;
  only the known 10.5 and 10.6 failures.
- [ ] Decide on a schedule.
- [ ] `scripts/syncports`: rsync.macports.org was unreachable at times on 4 of
  16 runners ("No route to host") and failed Mavericks. It retries 3 times,
  10 s apart; wait longer between tries.

**Runner problems**

- [ ] Port failures seen in the December toolchain runs (not toolchain related): ekctl's `swift test` has 5 failures on 15/26/27; icu on 10.10 (clang-11-bootstrap
  "cannot create executables"); qemu-mac99-smp on 13 (its coexistence test
  expects stock qemu with the ppc target; the runner's qemu has none);
  qemu-cat7 on 12 and 13 (bench tests fail to
  link); lima-devl golangci-lint step on 13/14 (version not found in
  `hack/tools/go.mod`).

**Infrastructure reminders:**

- [ ] far-star ghrunnerd doesn't clear a stale `.runner_migrated` in the
  guest: on 2026-12-17 `runner_up macos-27` dropped the GitHub
  registration, then `config.sh` refused ("already configured"). Moved
  aside by hand (`/opt/actions-runner/.runner_migrated.stale-20261217`).
  The fix is the `guest.go` cleanup, committed on darkstar since; update
  far-star's binary.
- far-star `config/distfiles-cache` (the curl bootstrap distfiles the
  Update MacPorts workflow needs for leopard-ppc) was missing; copied from
  darkstar's on 2026-12-17. Refresh it with darkstar's
  `host/cache-distfiles-from-vm.sh` when that one is refreshed.
- [ ] Back up the packages.jibb.tv signing key,
  darkstar `/var/lib/macports-packages/key/.signify.key`.
- [ ] umac ghrunnerd: pull actions_runners `cc706bd` (launchd
  `ProcessType` `Interactive`), render the plist into
  `~/Library/LaunchAgents` and reload the agent, then restart macos-15
  through ghrunnerd. Check with `ps -M` (31T, not 20T/4T); see
  machine-cfg `kb/LAUNCHD_PROCESS_TYPE.md`.
- [ ] darkstar actions_runners: untracked `darkstar/vm/vnc-screenshot`; commit it
  or drop it. (The rest was pushed; checked 2026-12-26.)

## Scripts Reference

| Script | Purpose |
|--------|---------|
| `scripts/installmacports` | Installs MacPorts and configures BlakePorts as default source |
| `scripts/preparemacports` | Run by every CI job: regenerates PortIndex, runs syncports, sets the mirror order (setmirrors), configures the packages.jibb.tv binary cache |
| `scripts/setmirrors` | Mirror order for MacPorts: `preferred_hosts mirror.fcix.net packages.jibb.tv`, Fastly as the fallback (it has every file the origin has); removes old `archive_sites.conf` overrides that disabled the official archive mirrors. Idempotent, `sudo`, 10.5+ |
| `scripts/cleanupmacports` | Uninstalls every port except curl and git (MacPorts Cleanup workflow, modern and legacy) |
| `scripts/syncports` | Syncs the official ports tree when it is more than a day old |
| `scripts/install-deps` | Installs dependencies for a port (build + runtime or runtime-only); on exit prints the toolchain MacPorts builds that port with |
| `scripts/getsysteminfo [portdir]` | Installed Xcode/CLT, and the active build toolchain MacPorts uses for the port (Xcode or CLT version, DEVELOPER_DIR, `configure.compiler`, SDK); 10.5 to 27. Quote its "Active build toolchain" line in macports-ports PRs, not the installed Xcode |
| `scripts/syncfromgitports` | Syncs `_resources` and port directories from upstream MacPorts |
| `scripts/check-updates.sh` | Reports ports with newer upstream releases and others' macports-ports PRs; `--all` adds blakeports-only ports (see the `check-updates` skill) |
| `scripts/fulltest` | Comprehensive test - recreates runners and triggers all builds |
| `scripts/ghrunner` | GitHub runner management script |
| `scripts/portcompiler.tcl` | Prints the compiler (and blacklist) each Portfile picks on this machine, without building: `port-tclsh scripts/portcompiler.tcl <dir>...` |
| `scripts/fetchspeed.tcl` | Times mirror downloads as base does them (sortsites ranking, Pextlib curl): CDN cold and warm, origin, fcix. Run on every runner by the `Fetch speed` workflow, for [#65160](https://trac.macports.org/ticket/65160) |

## CI/CD Architecture

### Self-Hosted Runners

Every macOS from 10.5 to 27 has a runner, as of 2026-11-07 (10.4 is out of
scope: MacPorts doesn't support it). There are three kinds:

- **Lima VMs** (`vz`, arm64): 15, 26, 27. Started from the
  [lima_mac](../lima_mac) Makefile and registered with `scripts/ghrunner -lima`.
- **Legacy, SSH from a container**: 10.5–10.15 and 11, x86 VMware VMs on
  darkstar, plus 10.5 PPC (QEMU G5 on far-star). Each is a Linux docker runner
  (`<id>-runner`) that reaches its VM over legacy SSH. The VMs are disposable
  and are reverted to their `known-good` snapshots.
- **Runner inside the VM**: 12, 13, 14, x86 VMware VMs on darkstar
  (`vmware-guest` backend in ghrunnerd), registered as `macOS_12/13/14`.
  They also have `known-good` snapshots.

| Runner | macOS | Host | Kind |
|---|---|---|---|
| `macOS_27` | 27 | far-star (this machine) | Lima `macos-27`, `make runner-27` in `~/Developer/lima_mac` |
| `macOS_26` | 26 Tahoe | far-star (this machine) | Lima `macos-26`, `make runner-26` |
| `macOS_15` | 15 Sequoia | umac | Lima `macos-15`, started manually by the user — don't start it here |
| `macOS_14` | 14 Sonoma | darkstar | runner in the VM (`sonoma`) |
| `macOS_13` | 13 Ventura | darkstar | runner in the VM (`ventura`) |
| `macOS_12` | 12 Monterey | darkstar | runner in the VM (`monterey`) |
| `bigsur-runner` | 11 Big Sur | darkstar | legacy |
| `catalina-runner` | 10.15 Catalina | darkstar | legacy |
| `mojave-runner` | 10.14 Mojave | darkstar | legacy |
| `highsierra-runner` | 10.13 High Sierra | darkstar | legacy |
| `sierra-runner` | 10.12 Sierra | darkstar | legacy |
| `elcapitan-runner` | 10.11 El Capitan | darkstar | legacy |
| `yosemite-runner` | 10.10 Yosemite | darkstar | legacy |
| `mavericks-runner` | 10.9 Mavericks | darkstar | legacy |
| `mountainlion-runner` | 10.8 Mountain Lion | darkstar | legacy |
| `lion-runner` | 10.7 Lion | darkstar | legacy |
| `snowleopard-runner` | 10.6 Snow Leopard | darkstar | legacy |
| `leopard-runner` | 10.5 Leopard (i386) | darkstar | legacy |
| `leopard-ppc-runner` | 10.5 Leopard (ppc) | far-star | legacy, QEMU |

The 15 darkstar VMs are sized so all of them can build at once: 4 vCPUs
(one socket x 4 cores; 10.5–10.7 report `hw.ncpu 4` too) and 8 GB each,
60 vCPUs / 120 GB on darkstar's 16C/32T, 251 GB. At 8 vCPUs / 16 GB a
19-runner dispatch hung the guests (host soft lockups, SSH health checks
failed, 2026-11-19). Each has one snapshot, `known-good`, on its base
disk plus one delta.

All 15 `known-good` snapshots were retaken on 2026-12-31: MacPorts 2.12.7, ports
tree and ports updated, only curl and git (and what they need) installed, mirrors and
the packages.jibb.tv cache configured, automatic update checks and Gatekeeper off,
auto-login on, Screen Sharing usable. Checked by reverting each one and building
libcbor. When retaking them:

- **10.5 i386 must keep `libgcc`**: the cached icu needs it without declaring it
  (Trac [#74656](https://trac.macports.org/ticket/74656)). Run MacPorts Cleanup there
  with `keep_ports=libgcc`.
- `Update MacPorts on Legacy VMs` covers 10.5 to 10.11 only.
- ghrunnerd's `vm_snapshot` deletes the old `known-good` before it takes the new one.
  Take a snapshot under another name with `vmrun` first, validate it, then
  `vm_consolidate`.
- On 10.15 and later, Screen Sharing turned on from the command line shows a black
  screen. Turn it off and on in the guest's Sharing settings, through VMware's VNC.

The darkstar VMs' plan and build log is
`/media/blake/jonesfarm/actions-runners/os_x_runners.md` on darkstar; installer
ISOs (oldest per version) are in far-star `/Volumes/zen/iso`.

**Manage runners through ghrunnerd first.** Each host (darkstar, far-star, umac)
runs a `ghrunnerd` MCP server, registered here as `ghrunnerd-darkstar`,
`ghrunnerd-far-star` and `ghrunnerd-umac`. Use the `ghrunnerd` skill
(`.claude/skills/ghrunnerd/`) for any status, start, stop, restart, log or
snapshot work; the `make runner-NN` flow below is the fallback.

`make runner-NN` boots the VM if it isn't running, then (re)registers the
runner via `scripts/ghrunner` unless GitHub already reports it online.
Virtualization.framework allows only **2 macOS VMs per host**, so this machine
can run 26 and 27 together but not a third.

In a sandboxed Claude session, `limactl start`/`stop` (and so `make runner-NN`)
must run with the sandbox disabled; `limactl list` and `limactl shell` work
sandboxed. If jobs sit queued, check runner status first:

```bash
gh api repos/trodemaster/blakeports/actions/runners \
  --jq '.runners[] | "\(.name)\t\(.status)"'
```

Queued jobs fail after 24h waiting for a runner. If `macOS_15` is offline,
dispatch without it: `gh workflow run "Build <Portname>" -f run_macos15=false`.

### Matrix Build Strategy
**Automatic on push/PR:** macOS 15, 26 and 27 (most `build-*.yml`; a few
ports with a minimum OS build fewer).

**Manual dispatch only:** every other runner, one checkbox each and all off
by default: `run_leopard_ppc`, `run_leopard`, `run_snowleopard`, `run_lion`,
`run_mountainlion`, `run_mavericks`, `run_yosemite`, `run_elcapitan`,
`run_sierra`, `run_highsierra`, `run_mojave`, `run_catalina`, `run_bigsur`,
`run_macos12`, `run_macos13`, `run_macos14`. A workflow only lists the ones
its port supports: `platforms darwin >= 22` ports, and lima-devl
(Lima needs macOS 13), offer only 13 and 14 of these.

### Workflow Naming Conventions
- `build-<portname>.yml` - Consolidated workflow supporting both modern and legacy builds
- `vmwvm-*.yml` - VM lifecycle management workflows

## Development Workflow

### Creating/Modifying a Port

1. **Edit the Portfile**:
   ```bash
   # Portfiles are in: category/portname/Portfile
   vim devel/libcbor/Portfile
   ```

2. **Update the port index**:
   ```bash
   portindex
   ```

3. **Lint the Portfile**:
   ```bash
   port lint --nitpick <portname>
   ```

4. **Test locally**:
   ```bash
   # Clean any existing installation
   sudo port uninstall <portname>
   sudo port clean --dist <portname>

   # Build and install
   sudo port install -sv <portname>
   ```

### Version Update Workflow

1. Update version number in Portfile
2. **Keep existing checksums** (do NOT remove them)
3. Run `sudo port checksum <portname>` to get new checksums from error output
4. Update Portfile with new checksums
5. Run `sudo port checksum <portname>` again to verify
6. Test the build

### Triggering CI Builds

**Automatic triggers** (push/PR): macOS 15, 26 and 27. Nothing older
builds automatically.

**Manual triggers** (workflow_dispatch):

```bash
# Default dispatch: 15, 26 and 27
gh workflow run "Build libcbor"

# Add older runners with their checkboxes
gh workflow run "Build libcbor" -f run_leopard=true -f run_leopard_ppc=true
gh workflow run "Build netatalk" -f run_macos12=true -f run_bigsur=true -f branch=main

# Only macOS 27
gh workflow run "Build lima-devl" -f run_macos26=false -f run_macos15=false

# Monitor builds
gh run view -w              # Open in browser
gh run view --log-failed    # View failed logs
```

**Workflow inputs**:
- `branch`: Branch to build from (default: main)
- `run_macos27`, `run_macos26`, `run_macos15`: default true
- `run_<name>` for every older runner (see Matrix Build Strategy): default false

### Testing a Candidate Fix (`Test port` workflow)

`.github/workflows/test-port.yml` builds one port on chosen runners, for
upstream-PR investigations (see `findings/`). Use a `test/<port>` branch
whose `<category>/<port>/Portfile` is upstream's verbatim and whose
`Portfile.fixed` holds the candidate change:

```bash
gh workflow run "Test port" --ref test/libarchive \
  -f port=libarchive -f runners="leopard, leopard-ppc" -f portfile=fixed \
  -f port_test=true -f check='...smoke test...'
# -f build=false: only report the compiler each Portfile picks (fast, all runners)
```

- Each job first reports the compiler both Portfiles pick on that runner,
  then (if `build`) installs deps, cleans and builds from source.
- `--ref` runs the workflow file **from that branch**: after changing the
  workflow on main, merge main into the test branch before dispatching.
- Run `MacPorts Cleanup` first for a clean-VM result. On leopard-ppc, wait
  for the runner to be online after any `runner_up`.
- Stage files explicitly when committing on test branches (`git commit -a`
  once swept a findings edit onto one).

## Portfile Conventions

### Required Structure
```tcl
# -*- coding: utf-8; mode: tcl; tab-width: 4; indent-tabs-mode: nil; c-basic-offset: 4 -*- vim:fenc=utf-8:ft=tcl:et:sw=4:ts=4:sts=4

PortSystem          1.0
PortGroup           github 1.0    # if using GitHub

github.setup        owner repo version [tag_prefix]
revision            0

categories          category
maintainers         {@trodemaster icloud.com:manuals-unread2u} openmaintainer
license             LICENSE

description         Short description
long_description    {*}${description}, extended details.

checksums           rmd160  HASH \
                    sha256  HASH \
                    size    SIZE

# dependencies, configure args, variants...
```

### Indentation
- Use 4 spaces, no tabs
- Align values with consistent spacing

### Dependencies
- `depends_build` - Build-time only (compilers, tools)
- `depends_lib` - Library dependencies (linked)
- `depends_run` - Runtime dependencies

## Commit Message Standards

### Subject Line Format
- Start with port name: `libfido2: update to 1.15.0`
- Keep under 55 characters (max 60)
- Be specific about the change

### Body Format
- Separate from subject with blank line
- Wrap at 72 characters
- Use full URLs for tickets/PRs, except GitHub issues and PRs in other
  repos (macports/macports-ports above all): a blakeports commit that
  links one adds a "referenced this" entry to that PR's timeline. Name it
  in words instead ("upstream snowemu 1.6.0 PR"). Links in file content
  (CLAUDE.md, findings/) don't do this; only commit messages, and issue
  or PR text, do. Trac URLs are fine.
- Explain the "why" not just the "what"

### Examples
```
libfido2: update to version 1.15.0

* add support for new USB HID features
* fix build issues on macOS 14+

Closes: https://trac.macports.org/ticket/67890
```

```
netatalk: new port, version 4.4.0

Open Source AFP fileserver for Unix-like systems.

* supports Time Machine backups
* Spotlight search integration
* modern authentication support
```

## MacPorts Submission Workflow

When ready to submit to official macports-ports:

1. **Create branch**: `git checkout -b category/portname-new-port`
2. **Copy files**: from blakeports to macports-ports, only `Portfile` and
   `files/`. Never the port's `CLAUDE.md`; check with
   `git diff --name-only upstream/master` before pushing
3. **Run lint**: `port lint category/portname`
4. **Commit**: following MacPorts commit standards
5. **Create PR**: with testing checklist

See `.cursorrules` for detailed PR templates and guidelines.

## Common Commands Quick Reference

Claude's shell already has MacPorts on `PATH` — do not source `setupenv.bash`
in an interactive Claude session. `setupenv.bash` is only needed in CI
workflows, which start from a bare shell.

```bash
# Port index management
portindex                          # Regenerate index

# Testing
port lint --nitpick <portname>     # Strict lint check
port deps <portname>               # Show dependencies
sudo port install -sv <portname>   # Verbose install

# Cleanup
sudo port uninstall <portname>     # Remove port
sudo port clean --dist <portname>  # Clear downloads

# Checksum workflow
sudo port checksum <portname>      # Verify/get checksums

# Runner management
cd ~/Developer/lima_mac && make runner-26   # Boot VM + register runner
cd ~/Developer/lima_mac && make status      # limactl list
scripts/ghrunner -list                      # Registered runners
scripts/ghrunner -remove macOS_26           # De-register a runner
scripts/ghrunner -lima macos-26             # Register (VM must be running)
```

## Important Notes for AI Assistants

1. **Always run `portindex`** after modifying any Portfile
2. **Never remove checksums** when updating versions - MacPorts needs them to show correct values
3. **Use `port lint --nitpick`** for strict compliance checking
4. **Source `setupenv.bash`** before running port commands in CI workflows only — Claude's interactive shell already has MacPorts on `PATH`, so don't source it there
5. **Matrix builds run on macOS 27, 26 and 15** - ensure compatibility
6. **The `_resources` directory is synced from upstream** - don't modify directly
7. **Check `.cursorrules`** for comprehensive MacPorts development standards
8. **URLs must be formatted as clickable links** in all documentation and PR descriptions
9. **Check [Open Work](#open-work) at session start** and update it before ending a session

## Troubleshooting

### Checksum Mismatches
```bash
sudo port clean --dist <portname>
sudo port checksum <portname>
# Copy new checksums from error output
```

### Port Not Found
```bash
portindex                    # Regenerate port index
sudo port sync              # Sync MacPorts index
```

### Runner Issues
```bash
scripts/ghrunner -remove macOS_26
cd ~/Developer/lima_mac && make runner-26
# VZErrorDomain Code=6 on start = 2-VM limit reached; stop another macOS VM
```

### Build Failures
```bash
gh run view --log --job "build-<port> (<runner>)"
```

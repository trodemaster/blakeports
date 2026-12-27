---
name: macports
description: MacPorts package manager development workflow including Portfile creation, updates, testing, debugging build failures, and port command usage. Use when working with MacPorts ports, Portfiles, port testing, version updates, checksum updates, dependency management, build debugging, or any MacPorts development tasks.
---

# MacPorts Development

## Overview

Comprehensive guide for MacPorts port development workflows: creating and updating Portfiles, testing ports, debugging build failures, and mastering the `port` command-line tool.

## Ports I Maintain in MacPorts

As a MacPorts maintainer, my job is to keep these ports current in the official
`macports/macports-ports` tree: watch for upstream releases, update them in blakeports,
test them in CI, and submit the update PRs. These are the ports to check when asked
"are my ports up to date?"

| Port | Directory | Notes |
|---|---|---|
| `bstring` | `textproc/bstring` | |
| `libcbor` | `devel/libcbor` | |
| `libfido2` | `security/libfido2` | update check uses livecheck (developers.yubico.com) |
| `libtpms` | `security/libtpms` | |
| `netatalk` | `net/netatalk` | |
| `netatalk4` | `net/netatalk` | subport of netatalk |
| `nrsc5` | `audio/nrsc5` | |
| `previous` | `emulators/previous` | SVN-hosted (SourceForge) |
| `snowemu` | `emulators/snowemu` | |
| `swtpm` | `sysutils/swtpm` | |

Every other port in blakeports is a **personal port**: local-only, or a local override
or test copy of someone else's port (for example qemu, qemu-cat7, lima, lima-devl,
netatalk_client, openssh9-client, omlx-app, vault; the icu, libevent, libgcrypt,
libomp and python314 copies are on `port/<name>` branches, not on main). Don't track those for upstream
updates or submit them to MacPorts unless asked, even if the blakeports copy lists
`@trodemaster`.

**Keep this table current.** When I create a new port or adopt an existing one in
MacPorts, add it here once the PR is merged; remove ports I stop maintaining. To check
the table against MacPorts (the list as of 2026-10-28, 10 ports, matched it):

```bash
curl -s https://ports.macports.org/api/v1/maintainer/trodemaster/ | jq -r '.[].ports[]' | sort
```

`scripts/check-updates.sh` reads that same API, so it follows MacPorts automatically;
this table is what tells an agent which ports are mine.

## Core Workflows

### 1. Checking for Updates

Check if any GitHub-hosted or SVN-hosted ports have new versions available:

```bash
bash scripts/check-updates.sh           # Check all ports in current directory
```

The script will:
- Find all Portfiles using GitHub PortGroup or SVN fetch
- **Skip ports where @trodemaster is not an upstream maintainer** — the list comes from
  the ports.macports.org API (`/api/v1/maintainer/trodemaster/`, same as the web search
  with `maintainers_exact=trodemaster`), not the local Portfile, so ports we only test
  locally (qemu, lima) or that aren't upstream are ignored even if the blakeports copy
  lists us
- **Fall back to `port -v livecheck`** for maintained ports with neither a GitHub nor SVN
  source (e.g. libfido2, plain `master_sites`); warns if livecheck can't answer either
- Query GitHub API for latest releases
- Query SourceForge RSS feeds for SVN release commits
- Compare current version/revision with latest
- Display color-coded results (✓ up to date, ✗ update available)
- **List PRs by others against our ports** in `macports/macports-ports`: every open
  PR plus any merged/closed in the last 45 days (`PR_DAYS=N` to change). A `MERGED`
  hit means upstream moved without us (e.g. bstring #35282, a 1.1.1 bump by
  commitmaniac) — diff the port against `macports-ports` and sync blakeports before the
  next bump. An `OPEN` hit needs a look: review, test, or coordinate so we don't
  submit a duplicate bump.

**Supported sources:**
- GitHub-hosted ports (via GitHub API)
- SourceForge SVN ports (via RSS feed parsing for "Releasing" commits)

**Script available:** `scripts/check-updates.sh` (in repo root `scripts/`) automates version checking.

**Native alternative:** `port -v livecheck maintainer:<handle>` checks every port you
maintain in one pass. `scripts/check-updates.sh` predates this and additionally parses
SourceForge SVN release RSS, which livecheck does not do. In a Portfile:
- `livecheck.url ${github.homepage}/releases/latest` — track the latest GitHub *release*
  (skips pre-releases the default git-tag check would catch)
- `livecheck.type none` — for archived/dead upstreams, and in subports to suppress
  duplicate livecheck hits

### 2. Testing a Port

**Prefer CI over local builds for verification.** Run `portindex` and `port lint
--nitpick <portname>` locally (fast, no build), update checksums locally (required to
even fetch the source), then push and trigger the `Build <portname>` GitHub Actions
workflow rather than running `sudo port install -sv <portname>` on this machine:

```bash
portindex                                # Regenerate port index
port lint --nitpick <portname>           # Strict compliance check
git add <portname-portfile> && git commit -m "..." && git push
gh workflow run "Build <Portname>"       # e.g. "Build netatalk"
gh run watch                             # or: gh run list -L 5
```

Reserve a local `sudo port install -sv <portname>` for when CI itself is failing and
you need to reproduce/debug the failure interactively on this machine — not as the
default verification step for an ordinary version bump.

Local test sequence (only when actually debugging on this machine):
```bash
portindex                                # Regenerate port index
port lint --nitpick <portname>           # Strict compliance check
sudo port uninstall <portname>           # Remove existing installation
sudo port clean --dist <portname>        # Clear downloaded files
sudo port install -sv <portname>         # Install with verbose output
```

**Script available:** `scripts/test-port.sh <portname>` (in repo root `scripts/`) automates this sequence.

**Force a source build when the version is unchanged:** `port install` pulls a prebuilt
binary archive whenever `version`/`revision`/`epoch` match an existing archive, so it can
silently skip your local Portfile change. Force it to build from source:

```bash
sudo port clean <portname> && sudo port -s install <portname>
```

Or validate destroot staging in isolation: `sudo port destroot <portname>`.

### 3. Updating Port Version

When bumping version number:

1. Update `version` field in Portfile
2. **Keep existing checksums** (do NOT delete)
3. Run `sudo port bump <portname>` — fetches the new distfile, rewrites the
   `checksums` line in place (rmd160, sha256, size) and resets `revision`, then prints
   a suggested commit message. Run it from the Portfile's repo (blakeports) so it picks
   up the local Portfile.
4. Verify with `sudo port checksum <portname>`, then `portindex` and
   `port lint --nitpick <portname>`
5. Test the build (via CI)

`port bump` replaces the old copy-the-hashes-from-the-error-output step. Only fall back
to that manual flow if `bump` can't rewrite the Portfile (unusual `checksums` layout):
`sudo port checksum` fails and logs `Distfile checksum:` lines in the port's `main.log`;
`port distfiles <portname>` also prints rmd160/sha256/size for fetched distfiles.

**Why keep old checksums:** `bump` (and the manual flow) need an existing `checksums`
entry to rewrite and to fetch the new file.

**Version bump touches every `version`:** ports with subports/stubs (netatalk's
`netatalk4`) carry their own `version` line — bump those by hand; `port bump` only
handles checksums.

**Script available:** `scripts/update-checksums.sh <portname>` (in repo root `scripts/`) guides this workflow.

### 4. Creating New Port

```bash
# 1. Create directory structure
mkdir -p category/portname
cd category/portname

# 2. Create Portfile (use template from assets/Portfile.template)

# 3. Generate checksums
portindex
sudo port checksum portname

# 4. Test
port lint --nitpick portname
sudo port install -sv portname
```

**Template available:** `assets/Portfile.template` provides standard structure.

### 5. Submitting to MacPorts (Creating PRs)

**CRITICAL REQUIREMENTS**:
- **STOP AND WAIT** before running `gh pr create` — always show the full PR description to the user and wait for explicit approval. This is a strict rule with no exceptions.
- **STOP AND WAIT** before committing — always show the commit message to the user and wait for explicit approval.
- MacPorts PRs must contain **exactly ONE commit** - squash/amend if needed
- Port lint must pass with **0 errors and 0 warnings** (use `--nitpick`)
- **GitHub pull requests are STRONGLY PREFERRED** over Trac tickets (faster workflow)

Reference: https://guide.macports.org/chunked/project.contributing.html

#### Where drafts live (orac vault)

Every message meant for an outside project — a PR description, an issue, a
comment, a Trac ticket, for any repo (macports-ports, netatalk-client, lima,
...) — is drafted in the orac Obsidian vault, so the user can preview and
edit it in Obsidian. Not in blakeports, which is public, and not only in the
chat.

- One note per PR or issue, flat, in `~/orac/Computer/blakeports/open/`
  (capital C): `<project> <number> <description>.md`, e.g.
  `netatalk-client 386 FSKit backend.md`. Before it is filed there is no
  number (`netatalk-client getstatus host port.md`).
- A second message for the same item gets its own note with the kind
  added: `lima 5528 guest os version issue.md`,
  `lima 5098 screenshot PR review.md`, `<...> reply 2026-12-01.md`.
- Frontmatter holds what is not posted: `repo`, `kind` (issue, comment, PR,
  ticket), `title`, `target` (URL being answered), `status` (draft,
  approved, held <date> and why), `checked` (date and upstream commit). The
  body is exactly the text to paste.
- Write with the Read/Write/Edit tools (the vault's convention). The user
  edits these notes, so read the note again before changing it, and post
  the note's current body, not an earlier copy from the conversation.
- Posting still needs the user's explicit approval of that note.
- **Delete the note once it is posted.** Confirm the post is live, record its
  URL where the work is tracked (the port's `CLAUDE.md`,
  `findings/broken-dependencies.md` or Open Work), then remove the note. The
  vault keeps no posted copies and no archive folder; `open/` holds only
  what is not posted yet.
- Links in the drafts follow the commit message rule below: a link to
  another GitHub repo's issue or PR adds an entry to its timeline once
  posted, so name such issues in words where the user wants no activity
  (macFUSE, for example).

The lima drafts follow the same layout; the `lima-devl` skill points here.
Notes that aren't drafts (`New ports.md`) stay in `Computer/blakeports/`
itself.

#### Trac tickets

**When to use Trac instead of a PR:** a port fails and its own project has
already merged a fix that isn't released. We don't backport unreleased upstream
fixes as patch files. Add the upstream details to the existing ticket, or draft
a new ticket if there is none. For a change we are submitting ourselves, open a
PR, not a ticket. A PR can link the ticket of a dependency that doesn't build,
as the reason a system is untested.

**Look up (no login).** Search first, then read the whole ticket, comments
included, so a comment only adds what is missing:

```bash
curl -sS -m 25 -o s.html 'https://trac.macports.org/search?q=<port>+<error+words>&noquickjump=1&ticket=on'
curl -sS -m 25 -o t.html 'https://trac.macports.org/ticket/<n>'
```

- In a sandboxed session, list `trac.macports.org` in `allowed_domains`.
- The site runs a bot check (Anubis). Its page comes back with HTTP 200, so
  look for "Making sure you're not a bot" in the file before concluding "no
  results". On 2026-12-25 search and ticket pages came through and `/query`
  got the check. Don't try to get around it; use the browser below or ask.
- Search by port name plus a word or two of the error. Results include closed
  tickets, so check the status.

**Write the comment.** Short facts: the upstream fix (URL, merge date, whether it
is released), the exact OS and architecture, the compiler, what was tested. No
blakeports or CI mentions, no patch offers. Trac uses WikiFormatting, not
Markdown: backticks and bare URLs work, code blocks are `{{{` ... `}}}`. Draft it
in the vault as `macports <ticket> <description>.md` with `repo: macports (Trac)`
and `kind: comment` or `ticket`, and get the user's approval.

**Post through the browser** (`safari-browser` skill, Safari Technology Preview):

1. Open the ticket in one tab and let the bot check finish (about 15 s). A 403
   there is a refusal: tell the user, and retry only if they ask.
2. The user logs in with **GitHub Login** in that same window, the one marked
   "This window is controlled by claude-code". Never handle the credentials. Ask
   them not to press **Stop** there, and don't close the tab.
3. Before typing, check `list_tabs` and that `#metanav` says "logged in as". A
   login in a lost tab doesn't carry over to a new one; `screenshot-window`
   shows which windows really exist.
4. Reload the ticket, then set `#comment` to the note's current body and
   dispatch `input` and `change`. No cursor is needed. Change nothing else in
   `#propertyform`; its `action` stays `leave`.
5. Click `input[name=submit]` once. **Never resubmit on doubt:** the page can
   look unchanged for a few seconds, and `#trac-edit-warning` is always in the
   page, hidden. Fetch the ticket again and look for the new comment in
   `#changelog`.
6. Record `https://trac.macports.org/ticket/<n>#comment:<c>` where the work is
   tracked, delete the note, and leave the tab open unless told otherwise.

#### Commit Message Format (Official MacPorts Guidelines)

Reference: https://trac.macports.org/wiki/CommitMessages

**Subject line** (50-55 characters, max 60):
- List modified ports first, followed by colon
- Be specific - avoid vague subjects like "Update to latest version"
- Include version numbers when updating
- Use glob notation for multiple related ports (e.g., "py3*-numpy:", "clang-3.[6-9]:")

Examples:
```
portname: update to 3.0.3
autoconf, libtool: fix build on arm64
py3*-numpy: add maintainer handle
```

**Blank line** - Required between subject and body

**Body** (wrap at 72 characters):
- Say what the commit itself cannot - provide context
- What was previous behavior, why incorrect, how this changes it
- Don't just translate the diff into English
- Use full URLs for Trac tickets: https://trac.macports.org/ticket/12345
- For GitHub PRs: full URL or #n syntax
- Do NOT mention checksums updates (always required, redundant)

**Keywords** (for Trac integration):
- "References", "Addresses", "See": adds comment to ticket
- "Closes", "Fixes": closes ticket and adds comment

Example:
```
portname: update to 3.0.3

* update to version 3.0.3
* add maintainer's github handle
* remove obsolete patches

Closes: https://trac.macports.org/ticket/12345
```

**What to avoid:**
- ❌ Revision numbers (SVN r1234, git SHA)
- ❌ "Update checksums" (always required)
- ❌ Overly detailed implementation explanations
- ❌ Describing what the software does

#### PR Description Format

**ALWAYS use the official MacPorts PR template** as the starting point.

📋 **Template:** See [pr-template.md](references/pr-template.md) for the complete official template.

**Key requirements:**
- Use the template structure (Description, Type(s), Tested on, Verification)
- Fill in system info using the provided shell command
- Check all applicable verification items
- **Omit the entire Type(s) section if none apply** - update/submission are auto-detected from title, only include Type(s) if bugfix/enhancement/security fix applies
- Keep description concise and focused
- Do NOT repeat commit message verbatim
- Do NOT mention checksums (redundant)
- Do NOT describe software functionality

**Workflow:**
1. Run lint check: `port lint --nitpick category/portname`
2. Fix all warnings and errors
3. Fetch upstream and create branch from `upstream/master` (not fork master, which may lag):
   ```bash
   git fetch upstream master
   git checkout -b category/portname-update-X.Y.Z upstream/master
   ```
4. Copy/modify files from blakeports to macports-ports
5. Stage changes: `git add category/portname/`
6. Draft commit message (following guidelines above)
7. **SHOW commit message to user — STOP and wait for explicit approval before proceeding**
8. Commit after approval: `git commit -m "message"`
9. Rebase onto latest upstream/master before pushing (catches any commits that landed since branch creation):
   ```bash
   git fetch upstream master
   git rebase upstream/master
   ```
10. Push to fork: `git push -u origin branch-name`
11. Extract "Tested on" system info from CI runner logs (see pr-template.md) — do NOT use local machine info
12. Draft PR description using the official template with CI-sourced system info, as `open/<project> <description>.md` in the vault (see [Where drafts live](#where-drafts-live-orac-vault))
13. **SHOW PR description to user — STOP and wait for explicit approval before proceeding**; post the note's current body
14. Create PR only after approval: `gh pr create --repo macports/macports-ports`
15. If reviewer feedback requires changes: follow [Handling Review Feedback](#handling-review-feedback) below — fix in blakeports, CI green, amend + force push with the commit message and PR text untouched, reply with a diff, then resolve
16. If PR doesn't receive attention within a few days, email macports-dev@lists.macports.org

#### Handling Review Feedback

**Classify the reviewer first:**
- **Committer** — MacPorts project member with merge rights (e.g. reneeotten). Their `CHANGES_REQUESTED` blocks the PR: fix every thread (or give a technical reason they accept), then re-request their review after the force push: `gh pr edit <n> --repo macports/macports-ports --add-reviewer <user>`.
- **Read-only** — contributor without commit rights. Advisory, no merge/approval authority, nothing to re-request. Still judge on the merits — they are often right, especially on legacy/PowerPC — but verify the claim against the real source before adopting (best practice 32). Decline with a one-line technical reason when it doesn't hold up.

**Prioritize committer feedback.** Address committer threads first and treat them as blocking; read-only threads come after and are advisory.

**Identifying a committer** — check the list below first; if the reviewer isn't on it, run the recipe. Only committers can merge, so **`mergedBy` is the reliable signal**:

```bash
# everyone who has merged a recent PR = committers (last ~600 merged PRs ≈ a month)
gh pr list --repo macports/macports-ports --state merged --limit 600 \
  --json mergedBy --jq '[.[].mergedBy.login]|unique[]'
```

Weaker signals — a positive is informative, a negative proves nothing:
- `author_association == MEMBER` (REST: `gh api repos/macports/macports-ports/pulls/<n>/reviews` or `.../pulls`) marks *public* org members only. Private members read as `CONTRIBUTOR` (reneeotten does, and she merges most PRs). Not exposed by `gh pr list --json`.
- `gh api orgs/macports/public_members` — public members only.
- The [MacPortsDevelopers](https://trac.macports.org/wiki/MacPortsDevelopers) Trac wiki page is the official commit-access list, but stale (unmaintained for years; lacks reneeotten) and behind an Anubis bot check, so it needs a real browser.
- `collaborators/<user>/permission` needs push access (403). Not usable.

If someone is on neither list and hasn't merged, treat them as read-only, and ask the user if it matters.

**Known committers** (verified 2026-09-30 from `mergedBy` over 600 merged PRs, Sept 2026; refresh the list when it looks stale). Ordered by merge count — most active first:

| Committer | Merges | Notes |
|---|---|---|
| herbygillot | 314 | |
| reneeotten | 164 | private org member (reads as `CONTRIBUTOR`); frequent reviewer on Portfile conventions |
| breun | 64 | |
| mascguy | 22 | |
| i0ntempest | 9 | |
| judaew | 5 | |
| neverpanic | 5 | |
| mohd-akram | 4 | |
| Schamschula, eborisch, markemer, raimue | 2 each | raimue: portmgr (Trac list) |
| adfernandes, danielluke, easye, l2dy, ryandesign | 1 each | ryandesign: portmgr (Trac list) |
| jmroot | 0 in sample | portmgr per Trac list (official commit-access list, not from `mergedBy`) |

**Observed read-only** (active reviewers who have not been seen merging as of 2026-09-30): barracuda156, commitmaniac. Their suggestions are often technically good, especially for legacy/PowerPC — evaluate on merit.

**Reply format** — terse and technically dense. No thanks, no restating the comment, no hedging.
- The diff of what changed goes in the comment: a fenced `diff` block with only the relevant hunk, copied from the actual `git diff` of the pushed change.
- Then at most 1–2 lines: the reason (only if non-obvious) and a tested-on line.
- **Never mention blakeports or its CI in anything posted to macports-ports** — no links to blakeports workflow runs, repo, or commits, and no phrases like "CI green". This applies to review replies, top-level comments, PR descriptions and commit messages. To show it was verified, just say you tested the port and **list the OS versions individually, no ranges**: `Tested on macOS 27, macOS 26, OS X 10.11, 10.10, 10.9, 10.8, 10.7, 10.6.` (only the versions that actually passed).

````
```diff
-    configure.cflags-append -Wno-error=incompatible-pointer-types
+    if {${os.platform} eq "darwin" && ${os.major} <= 12} {
+        configure.cppflags-append -D_MACPORTS_LEGACY_COMPATIBLE_SCANDIR=1
+    }
```
Old-SDK `scandir` signature; legacy-support macro. Tested on macOS 27, macOS 26, OS X 10.11, 10.10, 10.9, 10.8, 10.7, 10.6.
````

**Latest comment first, and a committer's request is the exception to "don't touch the commit".** At the start of any PR work, read the newest comments (`gh pr view <n> --repo macports/macports-ports --json comments,reviews`) and act on the last one addressed to us. When a committer asks for a squash or a reworded commit message, do it: `git fetch upstream master && git rebase upstream/master`, `git reset --soft upstream/master`, one commit with a concise message (subject ≤ 55 chars, short body saying why, Trac URL if any; no blakeports mentions, no GitHub PR links), then `git push --force-with-lease`. Leave the PR title and description alone. The commit-message approval rule still applies: show the message and wait. Review rounds that add fixup commits (like the `Update Portfile` GitHub-UI edits) always end in this squash once a committer approves. Reply with one line ("squashed") and no re-run of the diff; the content didn't change.

**Order of operations — never reorder:**
1. Fix in blakeports and commit there.
2. Run CI on every platform the change touches (modern + legacy when relevant). Wait for all green.
3. Amend the single upstream commit and force push: `git commit --amend --no-edit`, then `git push --force-with-lease`. **Do not edit the commit message, PR title, or PR description in response to review** — new information goes in a comment. The PR stays one commit.
4. Show the draft reply comment(s) to the user and STOP for approval.
5. Post the reply on the thread: `gh api repos/macports/macports-ports/pulls/<n>/comments/<comment_id>/replies -f body="..."`.
6. Only then resolve the thread: `gh api graphql -f query='mutation($id:ID!){resolveReviewThread(input:{threadId:$id}){thread{isResolved}}}' -f id=<threadId>` (thread ids via `reviewThreads` in a GraphQL PR query).

A thread is resolved only after the fix has passed CI **and** the diff reply is posted. Don't resolve a thread whose suggestion you declined — reply with the reason and leave it for the reviewer. (PR #34827: threads were resolved before the change was verified, and reneeotten had to ask why.)

**For new ports:**
- Set ticket type to "submission" (if using Trac)
- Attach Portfile and any required patchfiles

**For port updates/enhancements:**
- Set ticket type to "enhancement" (misc), "defect" (bug fix), or "update" (version update)
- Cc the maintainer (get via `port info --maintainer portname`)
- Do NOT Cc openmaintainer@macports.org or nomaintainer@macports.org (not real addresses)

**Note**: Feature branches can be force-pushed after amendments. Master branch commits are immutable.

### 6. Debugging Build Failures

When builds fail:

```bash
# View build log
cat $(port logfile <portname>)

# Search for errors
grep -i error $(port logfile <portname>)

# Inspect work directory
cd $(port work <portname>)

# Test individual phases
sudo port configure <portname>
sudo port build <portname>
```

See [debugging.md](references/debugging.md) for comprehensive debugging techniques.

### 7. Creating Patches

**CRITICAL: MacPorts applies patches with `patch -p0`.** This means paths in the diff must be bare — no `a/`/`b/` prefixes. Using `git diff` without `--no-prefix` produces `a/foo.go`/`b/foo.go` paths that `-p0` cannot resolve, causing "No file to patch" failures.

#### From a git branch (upstream PR candidates)

Always use `--no-prefix` when generating patches from git branches:

```bash
git diff --no-prefix origin/master..upstream-pr/<branch> -- [files...] > files/patch-name.diff
```

Verify the patch header looks like this (no `a/`/`b/`):
```
diff --git pkg/foo/bar.go pkg/foo/bar.go
--- pkg/foo/bar.go
+++ pkg/foo/bar.go
```

**Never edit patch files directly** — always make the fix on the branch in the fork, then regenerate:
```bash
# 1. Fix on the branch
git -C /path/to/repo checkout upstream-pr/<branch>
# ... make changes, commit ...

# 2. Regenerate patch
git -C /path/to/repo diff --no-prefix origin/master..upstream-pr/<branch> -- [files] \
  > sysutils/<port>/files/patch-name.diff

# 3. Bump the patch revision variable in the Portfile (e.g. set b1_rev 2)
```

#### From plain file edits

For simple single-file patches not tracked in a branch:
```bash
diff -u original.txt modified.txt > files/patch-name.diff
```

`diff -u` does not add `a/`/`b/` prefixes, so it is `-p0` compatible by default.

`git format-patch --no-prefix -<n>` (or `git diff --no-prefix HEAD`) is the equivalent
when the fix is already committed on a branch.

#### If a patch must stay `-p1`

MacPorts defaults to `patch -p0`. Prefer regenerating with `--no-prefix`, but when
carrying a patch **verbatim** from an upstream PR that uses `a/`…`b/` paths:

```tcl
patch.pre_args-replace  -p0 -p1
```

#### Verifying patches after a version bump

```bash
sudo port clean <portname>
sudo port -v patch <portname>            # applies patchfiles against the new source
```

If a hunk no longer applies, fix it on the fork branch and regenerate — never hand-edit
the `.diff`. For large distfiles, skip `port clean`, manually revert the partially
applied hunks, then re-run `port patch`.

#### Adding to Portfile

```tcl
patchfiles          patch-name.diff
```

**A patch that only some systems need goes in a conditional.** Committers ask
for this even when the patch is harmless elsewhere (reneeotten on brotli
#38028: "Please patch only when/where needed in a conditional"). Test for the
actual cause, not a stand-in for it:

```tcl
# compiler lacks something: gcc-4.2, apple-gcc-4.2 and llvm-gcc-4.2
# (patches: upower by ryandesign, xxhash; flags: zlib by jmroot)
if {[string match *gcc-4.* ${configure.compiler}]} {
    patchfiles-append patch-name.diff
}

# the OS or its SDK lacks something; the most common form by far, and the one
# jmroot uses for patches (python31x, glfw, libjxl)
if {${os.platform} eq "darwin" && ${os.major} < 10} {
    patchfiles-append patch-name.diff
}
```

- Put it after any `compiler.*` lines and PortGroups that affect the compiler
  choice.
- Test a system that gets the patch and one that doesn't, and check in the
  logs that each did what you expected.
- Leave a patch unconditional only when every system needs it, or when it is
  the fix the port's own project uses.

**MacPorts approach**: Use system libraries in place, avoid bundling.

## Port Command Usage

### Essential Commands

**Installation:**
```bash
sudo port install -sv <portname>         # Verbose install (recommended)
sudo port install -d <portname>          # Debug mode
```

**Cleanup:**
```bash
sudo port uninstall <portname>           # Remove port
sudo port clean --dist <portname>        # Clear downloads (important!)
sudo port clean --all <portname>         # Clean everything (work dir + downloads)
```

**Clean rebuild after source changes (preferred):**
```bash
sudo port uninstall stash && sudo port clean --all stash && sudo port install stash
```
`port clean --all` must come after uninstall to clear the cached work directory so the next install re-fetches and rebuilds from scratch.

**Rebuild only the port, skip dependency processing:**
```bash
sudo port -n upgrade --force <portname>
```
The `-n` flag skips all dependency processing. Use this when dependencies are already up to date and you only want to rebuild the target port itself.

**Avoid:** `sudo port upgrade --force <portname>` without `-n` — this forces a rebuild of the port AND its outdated dependencies, which can trigger a large cascade of rebuilds.

**Quality Checks:**
```bash
port lint --nitpick <portname>           # Strict compliance (use before PR)
port checksum <portname>                 # Verify checksums
```

**Information:**
```bash
port info <portname>                     # Port information
port deps <portname>                     # Show dependencies
port variants <portname>                 # Available variants
port work <portname>                     # Work directory path
port dir <portname>                      # Portfile directory path
port logfile <portname>                  # Build log path
```

**Development:**
```bash
portindex                                # Regenerate port index (after edits)
port test <portname>                     # Run test suite
```

**Full reference:** See [port-commands.md](references/port-commands.md) for comprehensive command documentation.

## Portfile Structure

**IMPORTANT: When creating or modifying Portfiles, consult the official Port Phases reference:**

📚 **https://guide.macports.org/chunked/reference.phases.html**

This comprehensive reference covers all available keywords for each phase:
- **Fetch Phase** - master_sites, distfiles, fetch.type (git/svn/etc)
- **Checksum Phase** - checksums format (rmd160, sha256, size)
- **Extract Phase** - compression formats (use_zip, use_xz, etc)
- **Patch Phase** - patchfiles, patch.args, patch.dir
- **Configure Phase** - configure.args, compiler flags (configure.cflags-append), environment variables
- **Build Phase** - build.cmd, build.args, use_parallel_build
- **Test Phase** - test.run, test.target, test.env
- **Destroot Phase** - destroot.args, destroot.destdir, destroot.keepdirs

**Use this reference to:**
- Choose appropriate configure options and compiler flags
- Set build/configure environment variables correctly
- Handle non-standard build systems (CMake, SCons, etc)
- Debug phase-specific failures
- Understand keyword modifiers (-append, -delete, -replace)

### Minimal Portfile

```tcl
# -*- coding: utf-8; mode: tcl; tab-width: 4; indent-tabs-mode: nil; c-basic-offset: 4 -*- vim:fenc=utf-8:ft=tcl:et:sw=4:ts=4:sts=4

PortSystem          1.0
PortGroup           github 1.0

github.setup        owner repo 1.2.3
revision            0

categories          category
maintainers         {@username provider} openmaintainer
license             MIT

description         Short description

long_description    {*}${description}. Extended details.

checksums           rmd160  HASH \
                    sha256  HASH \
                    size    SIZE

depends_lib-append  port:dependency
```

### Key Sections

**Dependencies:**
- `depends_build` - Build-time only (compilers, build tools)
- `depends_lib` - Runtime libraries (linked)
- `depends_run` - Runtime only (not linked)

**Configuration:**
```tcl
configure.args      --prefix=${prefix} \
                    --enable-feature
```

**Variants:**
```tcl
variant feature description {
    configure.args-append --with-feature
    depends_lib-append port:feature-lib
}
```

**Full syntax reference:** See [portfile-syntax.md](references/portfile-syntax.md) for complete Portfile documentation.

## Build Phase Debugging

### Phase Order

1. `fetch` - Download source
2. `checksum` - Verify integrity  
3. `extract` - Unpack archive
4. `patch` - Apply patches
5. `configure` - Run configure script
6. `build` - Compile source
7. `test` - Run tests (optional)
8. `destroot` - Stage installation
9. `install` - Install to system

### Test Individual Phases

```bash
sudo port configure <portname>           # Test configure only
sudo port build <portname>               # Test build only
sudo port destroot <portname>            # Test destroot only
```

### Inspect Work Directory

```bash
cd $(port work <portname>)               # Navigate to work directory
cd $(port work <portname>)/<portname>-<version>  # Source directory
cat config.log                           # Configure output
```

## Common Issues and Solutions

### Checksum Mismatch
```bash
sudo port clean --dist <portname>        # Clear cached download
sudo port checksum <portname>            # Get correct checksums
```

### Missing Dependencies
```
error: 'some_header.h' file not found
```

**Solution:** Find providing port and add to `depends_lib`:
```bash
port provides /path/to/header.h
```

### Build Errors
```bash
cat $(port logfile <portname>)           # Read full log
grep -B 5 -A 10 error $(port logfile <portname>)  # Error context
```

### Lint Warnings

Fix before submitting:
```bash
port lint --nitpick <portname>
```

Common issues:
- Line length >80 characters
- Missing long_description
- Inconsistent indentation

## Quick Reference

### Standard Test Workflow
```bash
portindex && \
port lint --nitpick <portname> && \
sudo port clean --dist <portname> && \
sudo port uninstall <portname> && \
sudo port install -sv <portname>
```

### Clean Rebuild After Source Changes
```bash
sudo port uninstall <portname> && sudo port clean --all <portname> && sudo port install <portname>
```

### Rebuild Only This Port (dependencies already installed)
```bash
sudo port -n upgrade --force <portname>
```

### Checksum Update Workflow
```bash
# 1. Update version in Portfile (keep old checksums)
sudo port bump <portname>                # Rewrites checksums + resets revision
sudo port checksum <portname>            # Verify
```

### Debug Build Failure
```bash
sudo port install -sv <portname>         # Verbose install
cat $(port logfile <portname>) | less    # Read log
cd $(port work <portname>)               # Inspect source
```

## Resources

### Scripts (scripts/ in repo root)

All scripts live in the `scripts/` directory in the repository root.

**scripts/test-port.sh** - Automate standard port testing workflow  
**scripts/update-checksums.sh** - Guide checksum update process  
**scripts/check-updates.sh** - Check ports for available updates; only reports ports where @trodemaster is an upstream maintainer

Execute without reading into context for efficiency.

### References (references/)

**port-commands.md** - Comprehensive `port` CLI reference with all commands, options, and workflows. Load when working with port commands or needing command syntax.

**debugging.md** - Build failure debugging techniques including log analysis, common error patterns, a catalog of common upstream build fixes (-Werror, missing includes, DESTDIR, racy builds), finding undeclared dependencies (trace mode, otool -L), work directory inspection, and environment troubleshooting. Load when diagnosing build failures.

**portfile-syntax.md** - Complete Portfile syntax reference covering structure, PortGroups (github/cmake/python/meson/legacysupport/obsolete/stub/makefile/conflicts_build/select), dependencies, variants, platform checks (compiler.cxx_standard, known_fail), distfile handling (stealth updates, multiple distfiles, dist_subdir), Tcl techniques, and style guide. Load when writing or modifying Portfiles.

**pr-template.md** - Official MacPorts PR template. **ALWAYS use as the starting point** when creating pull requests. Includes verification checklist and system info helper command.

### Assets (assets/)

**Portfile.template** - Standard Portfile template for new ports

## Best Practices

1. **Always run `portindex`** after modifying Portfiles
2. **Use `port lint --nitpick`** before submitting - must pass with 0 errors and 0 warnings
3. **Clean distribution files** (`--dist`) when updating versions
4. **Keep old checksums** during version updates and run `sudo port bump <portname>` to regenerate them
5. **Test with verbose output** (`-sv` flag) for debugging
6. **Inspect build logs** (`port logfile`) when builds fail
7. **Check work directory** for build artifacts and logs
8. **Test individual phases** to isolate failures
9. **Use 4 spaces** for indentation in Portfiles (no tabs)
10. **Align continuation lines** for readability
11. **ALWAYS stop and show commit messages and PR descriptions for explicit user approval** — never commit or create a PR without approval
12. **Follow official commit message format** - see https://trac.macports.org/wiki/CommitMessages
13. **Subject line: 50-55 characters, max 60** - list ports first with colon
14. **Body: wrap at 72 characters** - provide context, not implementation details
15. **Use full URLs** for Trac tickets and GitHub PRs in commit messages
16. **Don't mention checksums updates** - always required, redundant
17. **Don't mention revision numbers** (SVN r1234, git SHA) in commits
18. **MacPorts PRs must contain exactly ONE commit** - squash or amend if needed
19. **Feature branches can be force-pushed** - use `--force-with-lease` after amends. When responding to review, amend with `--no-edit` and leave the PR title/description alone (see [Handling Review Feedback](#handling-review-feedback))
20. **Use system libraries in place** - avoid bundling frameworks in MacPorts builds
21. **`platform darwin` version blocks**: sort highest `os.major` threshold first (affects most systems), down to lowest; merge multiple blocks with the same threshold into one
22. **Never update the upstream macports-ports PR before CI passes** — always fix in blakeports, run CI, verify green, then amend upstream
23. **Always branch from `upstream/master`**, not from fork master — fork master can lag behind, causing conflicts when upstream merges a concurrent change to the same port before your PR lands
24. **Revisions: local blakeports iteration and MacPorts submissions follow different rules.**
    - **In blakeports / local dev MacPorts:** do NOT bump `revision` for minor Portfile
      changes while the upstream distfile is unchanged. Clean and rebuild to pick up
      the change: `sudo port uninstall <port> && sudo port clean --all <port> && sudo port install <port>`.
    - **In a macports-ports submission:** bump `revision` when a change alters the
      *installed binary* without a version change — adding or removing a dependency,
      changing configure args, adding a patch, or an ABI-incompatible dependency bump.
    - A build *fix* that only makes a broken port compile is **not** a revbump — no
      user has a working install at the old revision to protect.
    - Reset `revision` to 0 whenever `version` or `epoch` increases.
25. **Use path-style dependencies (`path:file:portname`) for `pkgconfig` and `glib2`** — `path:bin/pkg-config:pkgconfig` and `path:lib/pkgconfig/glib-2.0.pc:glib2`, not `port:pkgconfig`/`port:glib2`. This is the dominant convention across macports-ports and what reviewers (e.g. reneeotten) flag in review. See [portfile-syntax.md](references/portfile-syntax.md#dependencies) for the mechanism and rationale.
26. **Don't manually declare `depends_build` for autoconf/automake/libtool when `use_autoreconf`/`use_autoconf`/`use_automake` is set** — MacPorts base (`portconfigure.tcl`) adds those deps automatically. Manually listing them is redundant and gets flagged in review.
27. **Prefer CI (`gh workflow run "Build <Portname>"`) over local `sudo port install`
    for verifying a version bump or Portfile change.** Local builds tie up this
    machine and don't match the runner matrix; push and let CI build across all
    configured platforms. Only build locally when actively debugging a CI failure
    that needs interactive reproduction.
28. **Prefer `compiler.blacklist-append {clang < N}` over hardcoding `configure.compiler`**
    to a specific toolchain (e.g. `macports-clang-11`) when the real requirement is
    "system clang below version X lacks feature Y." The blacklist lets MacPorts' own
    fallback chain pick a working replacement instead of pinning one exact compiler —
    the idiomatic pattern across macports-ports and what reviewers flag in review
    (e.g. netatalk PR #34827, replacing a 10.7-10.9 `os.major` version check + pinned
    `macports-clang-11` with `compiler.blacklist-append {clang < 700}`).
29. **Keep Portfile comments terse** — state the fact and the reason in one line, not
    a multi-line paragraph. A reviewer or future editor can find the full story in the
    commit message or PR discussion; the inline comment only needs to answer "why is
    this line here."
30. **blakeports' `Build <Portname>` workflow has one `workflow_dispatch` boolean input
    per platform** — `run_macos26`, `run_macos27`, `run_macos15`, `run_leopard_ppc`,
    `run_leopard`, `run_snowleopard`, `run_lion`, `run_mountainlion`, `run_mavericks`,
    `run_yosemite`, `run_elcapitan` — there is no single `run_legacy` flag. Pass `-f` for
    each platform you want to include, e.g.:
    ```bash
    gh workflow run "Build netatalk" \
      -f run_leopard_ppc=true -f run_leopard=true -f run_snowleopard=true \
      -f run_lion=true -f run_mountainlion=true -f run_mavericks=true
    ```
31. **`-Wno-error=incompatible-pointer-types`, not the `-function-` variant** — the
    `-function-` form is clang-only and breaks on gcc and on old clang that predates
    the diagnostic name (unknown-flag error, not just an ignored warning). The
    non-`-function-` form is older, portable across clang/gcc, and needs no
    compiler/platform guard. Precedent: `graphics/feh/Portfile` hits the identical
    `scandir`-comparator error and fixes it this way, unconditionally.
    **But for the `scandir`/`alphasort` comparator error specifically, prefer fixing the
    signature over silencing it:** with `PortGroup legacysupport 1.1`, add
    `configure.cppflags-append -D_MACPORTS_LEGACY_COMPATIBLE_SCANDIR=1` for
    `os.major <= 12` (SDKs before 10.9 have the old signature). The macro is documented
    in macports-legacy-support's `dirent.h`; precedent `gnome/gnome-desktop-gtk4`
    (trac #71261) and netatalk. Verified green on 10.6–10.11 + macOS 26/27.
32. **Don't trust a third-party fork's Portfile "fix" without checking it does
    something** — a suggested fix borrowed from a community fork (e.g.
    macos-powerpc/powerpc-ports) may define a macro or flag that the upstream
    source doesn't actually reference. Grep the real upstream source for the
    macro/guard before adopting; a plausible-looking define can be a no-op. Also
    check glob patterns: `*gcc.4.*` (seen in a suggestion) never matches `gcc-4.2`;
    use `*gcc-4.*`.
33. **Review feedback follows [Handling Review Feedback](#handling-review-feedback)** —
    classify the reviewer (committer vs read-only), reply with a terse diff, and resolve
    a thread only after the fix passed CI and the reply is posted. Never mention
    blakeports or its CI runs in posted text — say "Tested on" and list the OS versions. Never edit the commit
    message or PR description in response to review; amend with `--no-edit`, force push,
    keep one commit.

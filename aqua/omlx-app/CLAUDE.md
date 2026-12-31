# omlx-app port — notes for agents

This port is how Blake runs [oMLX](https://github.com/jundot/omlx) (MLX LLM server + SwiftUI
menu bar app) on his Macs, personal and work. It is **not meant for upstream MacPorts**: it
tracks jundot/omlx `main`, carries local patches, and needs network during the build.

## What the port installs

| Path | What |
|---|---|
| `/Applications/MacPorts/oMLX.app` | Menu bar app built from source with xcodebuild, **no bundled Python**. Starts/stops/restarts the server as its child. Ad-hoc signed. |
| `${prefix}/share/omlx-app/server/` | The **patched server source** from the same commit (`omlx/`, `apps/omlx-web/`, `pyproject.toml`, `setup.py`). `omlx/_version.py` is stamped with the port version. |
| `${prefix}/bin/omlx-setup` | Per-user setup/maintenance script. **Its own port**, `sysutils/omlx-setup` (source `sysutils/omlx-setup/files/omlx-setup.in`, Python 3.13 stdlib); omlx-app `depends_run` on it. |
| `${prefix}/bin/omlx-app` | Launcher that sets `OMLX_PYTHON_OVERRIDE` (rarely needed). |

The server itself runs from a **per-user venv**, `~/.local/share/omlx/venv`. That path is
fixed: `patch-macports-venv.diff` makes the app look there. The port can't create it (MacPorts
runs as root, the venv is the user's, and pip needs the network), so **after every install or
upgrade each user runs `omlx-setup`**. Why not a root-owned venv under `${prefix}`: oMLX
installs things into its runtime at run time (e.g. the Transformers engine's PyTorch), and
per-user secrets/settings live in the home directory anyway.

### Why omlx-setup is a separate port

Every omlx-app build is a new ad-hoc signature, so it costs a keychain prompt at the console of
every Mac (see "Keychain prompt after every build"). Script fixes shouldn't cost that, so since
omlx-app revision 2 the script lives in `sysutils/omlx-setup`:

- **Changing the script:** edit `sysutils/omlx-setup/files/omlx-setup.in`, bump that port's
  `version` (1.0 → 1.1 ...), `port lint`, commit. Hosts: `sudo port upgrade omlx-setup`. No app
  rebuild, no keychain prompt.
- omlx-setup has no version coupling to oMLX: `check` reads the expected oMLX version from the
  stamped `${prefix}/share/omlx-app/server/omlx/_version.py` that omlx-app installs.
- omlx-setup brings `python313`, `py313-pip` and `rsync`; omlx-app depends only on omlx-setup.
- The file moved between ports. omlx-setup's `pre-activate` deactivates an omlx-app older than
  `0.8.5.202612051141_2` (the last one that owned `bin/omlx-setup`) so activation doesn't
  conflict; the upgrade then installs the new omlx-app. Drop that block once every Mac is past it.

## Versioning (main tracking)

- A commit pin looks like `github.setup jundot omlx <full sha>` + `version <X.Y.Z>.<YYYYMMDDHHMM>`,
  where `X.Y.Z` is `omlx/_version.py` at that commit and the timestamp is the commit's UTC
  committer time, e.g. `0.8.5.202612051141`.
- A release-tag pin is `github.setup jundot omlx X.Y.Z v` with no `version` line.
- upstream bumps `_version.py` at release time, so every main commit after release X is
  `X.<time>`, which sorts **above X and below X+1**. Moving between commit and tag pins in either
  direction never needs an epoch, as long as you don't pin an older commit than the current one.
- **Release candidates break that for tag pins.** Main between rc1 and the release is
  `0.8.6rc1.<time>` (first pinned 2026-12-08). MacPorts `vercmp` puts that above `0.8.5.*` and
  below `0.8.6.<time>` (fine), but **above the plain tag `0.8.6`**. After an rc pin, move to
  the next main commit (`0.8.6.<time>`), not to the `v0.8.6` tag, or that tag pin needs an
  `epoch` bump.
- **Development versions** (`0.8.10.dev1.<time>`, first pinned 2026-12-29) sort below `0.8.10`
  and `0.8.10.<time>`. pip and the app see `0.8.10.dev1+<time>`, because PEP 440 allows only a
  `+local` part after `.devN`.
- `revision` resets to 0 on every bump. Bump `revision` only for a port-side change
  (patch, script, Portfile logic) on the same pin, because other machines need it.
- The same version string is the app's `CFBundleShortVersionString` (`MARKETING_VERSION`)
  and the server's `omlx.__version__`; `omlx-setup check` compares both with the version
  stamped into the server source omlx-app installs.

## Updating the pin (maintainer, on a dev Mac with this repo)

On far-star, follow [Upgrading far-star while Hindsight depends on it](#upgrading-far-star-while-hindsight-depends-on-it)
instead of the plain steps here.

```bash
cd ~/Developer/blakeports/aqua/omlx-app
./omlx-bump                 # newest main; or ./omlx-bump <sha> / ./omlx-bump v0.8.6
git diff                    # review: setup line, version, checksums
sudo port clean --all omlx-app && sudo port -v upgrade omlx-app   # build + activate (~5 min)
omlx-setup                  # install the server into your venv, restart oMLX.app, check
# test a model (see "Smoke test"), then commit + push:
git add Portfile && git commit -m "omlx-app: update to <version>"
```

`omlx-bump` resolves the ref, downloads the tarball, **dry-runs every `files/patch-*.diff`**,
and only then rewrites `github.setup`/`version`/`revision`/`checksums`, runs `port lint` and
lists the upstream commits since the old pin. If a patch does not apply it changes nothing.
It uses curl for GitHub (urllib's chunked reads were truncated behind a proxy). Set
`GITHUB_TOKEN`/`GH_TOKEN` if you hit the unauthenticated API rate limit.

Read the commit list before building: look for changes to `apps/omlx-mac/Sources/Server/`
(`PythonRuntime.swift`), `Sources/Updater/`, `Sources/Config/AppConfig.swift`,
`Sources/Menubar/MenubarController.swift` (all patched), `omlx/settings.py` (patched),
`pyproject.toml` dependency pins, and `omlx/_torch_stub.py` (xgrammar pins).

### Refreshing a patch

Patches are `-p0` (paths like `omlx/settings.py`, no `a/` `b/`).

```bash
d=$(mktemp -d); cd $d
curl -fsSL https://github.com/jundot/omlx/archive/<sha>.tar.gz | tar xz && cd omlx-*
git init -q && git add -A && git commit -qm base
patch -p0 < ~/Developer/blakeports/aqua/omlx-app/files/patch-<name>.diff   # fix rejects by hand
git diff --no-prefix | sed '/^diff --git/d;/^index /d' > ~/Developer/blakeports/aqua/omlx-app/files/patch-<name>.diff
```

Keep each patch to one concern. What they do and why:

- `patch-macports-venv.diff` (app): find `~/.local/share/omlx/venv/bin/python3` on
  Finder/Dock/login-item launches (no env there), put `/opt/local/bin` on the server's PATH,
  disable the in-app updater (it would install the release DMG with its own Python over this
  build), read the server secrets from the login keychain (service `app.omlx.server`,
  accounts `api-key`, `secret-key`) and pass them as `OMLX_API_KEY`/`OMLX_SECRET_KEY`, never
  write the key back to `settings.json`, and keep the key out of the dashboard URL.
- `patch-server-env-secrets.diff` (server, `omlx/settings.py`): read `OMLX_SECRET_KEY`, and
  in `save()` write back whatever `settings.json` held instead of env-supplied secrets. Stock
  oMLX persists env secrets on any settings save, which is how a plaintext key ended up in
  `~/.omlx/settings.json` on far-star in Nov 2026 (server installed from a plain git tag).

Both are local only. Upstream candidates: `OMLX_SECRET_KEY` + not persisting env secrets, and
native keychain support in the app. If upstream adopts them, drop the patch here.

## Installing / updating on a machine

```bash
cd ~/Developer/blakeports && git pull
sudo port -v upgrade omlx-app omlx-setup   # first time: sudo port -v install omlx-app
omlx-setup                          # as the user; repeat for each user who runs oMLX
```

- The blakeports source must be in `/opt/local/etc/macports/sources.conf` (it is on Blake's
  Macs; `port file omlx-app` should print this repo's Portfile).
- New machine: also `omlx-setup keychain-init` (creates the two keychain items; reuses any
  key already in `settings.json` so existing clients keep working), then `omlx-setup restart --start`.
- **Keychain prompt after every build.** The app is ad-hoc signed, so each build is a new code
  identity and its first keychain read raises a prompt **on that Mac's screen**. Until someone
  clicks "Always Allow" (once per item), the app does not start the server and
  `omlx-setup` times out waiting for `/health` (it prints a hint while waiting).
  Over ssh, plan for someone at the console/VNC, or leave the app stopped and start it later.
- **The API key can't be read over ssh.** `security find-generic-password ... -w` in an ssh
  session fails with exit 36 ("User interaction is not allowed"): ssh sessions can't use the
  GUI login keychain. So `claude-local` and curl tests against `/v1/*` only work from a Terminal
  in the Mac's GUI session. `omlx-setup` works over ssh (it only checks the items exist), and
  `/health` needs no key. Reading the key through the GUI session (`sudo launchctl asuser`)
  was refused by Claude Code's permission check; don't use it unless Blake explicitly allows it.
- **Native kernels.** Since omlx-setup 1.1 the install sets `OMLX_WITH_CUSTOM_KERNEL=1`, which
  compiles oMLX's Metal kernels (needs Xcode's Metal compiler; without it, it warns and carries on).
  Earlier versions never built them. The server then logs that running several models at once can
  hang the GPU (jundot/omlx #4224). `omlx-setup check` reports whether they load.
- `omlx-setup` restarts the app only if it was running (`--start` to start it anyway,
  `--no-restart` to skip). Restarting needs a GUI login session (`open`).
- `omlx-setup check` exits 1 when something needs fixing; WARN lines are informational
  (editable checkout, app not running, keychain items missing on a machine that keeps the key
  in settings.json).
- macOS 15+ (`darwin >= 24`), arm64 only. blakeports CI (`.github/workflows/build-omlx-app.yml`)
  builds it on the macOS 27 runner only.

### Upgrading far-star while Hindsight depends on it

Since 2026-12-29 Hindsight (memory for the Claude Code sessions on far-star, umac and darkstar) gets its
embeddings, reranking and memory-saving LLM from far-star's oMLX. While oMLX is down, nothing is recalled on
any of them, and we don't know if memories saved in that time are retried or lost. Setup:
machine-cfg `far-star/hindsight.md`.

**Hold (2026-12-30):** stay on `0.8.10.dev1.202612291616` until the stable 0.8.10, unless a bug forces it.
0.8.10.dev2 is a development release and changes the embedding code (`omlx/api/embedding_utils.py`,
`omlx/engine/embedding.py`, `omlx/models/embedding.py`) and `omlx/settings.py` (patched).

This order is a plan, not yet run. Pick a time when someone is at far-star's screen (the keychain prompt
blocks the server until "Always Allow") and the Claude Code sessions on all three machines are idle.
Use a Terminal on far-star's desktop, so the API key can be read.

1. `./omlx-bump v0.8.10`, review the diff and the commit list, run `portindex`.
2. Build without touching the running app (`port install` has no no-activate option):
   `sudo port -v destroot omlx-app`
3. Export Hindsight: `launchctl kickstart gui/$UID/tv.jibb.hindsight-backup`, then check that a new file
   is in `~/.local/share/hindsight/backups`.
4. Save embeddings from the old build: `embed > ~/embed-old.json` (below).
5. `sudo port -v upgrade omlx-app`, then `omlx-setup`, and approve the keychain prompts on the screen.
6. `embed > ~/embed-new.json` and compare. Each similarity should be about 1.0 (above 0.999). If not, new
   memories won't match the stored ones: roll back, or re-embed everything.
7. `omlx-setup check`, `curl http://127.0.0.1:8888/health`, then one recall
   (`hindsight find blakeports "question"`) and one save. If Hindsight doesn't recover, restart it:
   `launchctl kickstart -k gui/$UID/tv.jibb.hindsight`.

Roll back: `sudo port activate omlx-app @0.8.10.dev1.202612291616_0`, then `omlx-setup`. Expect the keychain
prompt again. Keep that version installed until the new one has proved itself.

```bash
embed() {
  printf 'Authorization: Bearer %s\n' "$(security find-generic-password -s app.omlx.server -a api-key -w)" |
  curl -sf -H @- -H 'Content-Type: application/json' localhost:8000/v1/embeddings -d '{
    "model": "mlx-community--bge-m3-mlx-fp16", "encoding_format": "float",
    "input": ["The libcbor update is on hold.", "far-star runs the macOS 26 and 27 VMs.", "sudo port upgrade omlx-app"]}'
}
# compare: cosine similarity per sentence
python3.13 -I - ~/embed-old.json ~/embed-new.json <<'EOF'
import json, math, sys
old, new = ([d["embedding"] for d in json.load(open(f))["data"]] for f in sys.argv[1:])
assert len(old) == len(new) == 3
for a, b in zip(old, new):
    assert len(a) == len(b)
    print(sum(x * y for x, y in zip(a, b)) / (math.hypot(*a) * math.hypot(*b)))
EOF
```

### Hacking on oMLX itself

`omlx-setup --source ~/Developer/omlx` installs an editable checkout into the venv instead of
the port's copy (`check` then WARNs that the server isn't the port's). Run plain `omlx-setup`
to go back. Remember the checkout needs `patch-server-env-secrets.diff` applied too, or the
server will write the keychain secrets into `settings.json`.

## Settings, secrets, models

- Settings live in `~/.omlx/` (or `$OMLX_BASE_PATH`, or the path in
  `~/Library/Application Support/oMLX/base-path`): `settings.json` (global; `auth.api_key` and
  `auth.secret_key` must stay **empty**), `model_settings.json` (per model).
- **The running server owns those files** and rewrites them on save. Edit them only while the
  app is stopped; `omlx-setup restart` and `omlx-setup model-settings import` do the
  stop/edit/start dance. `omlx-setup` also blanks plaintext secrets in `settings.json` while the
  server is stopped, but only when the keychain has both items (never deletes the only copy).
- Server log: `~/Library/Application Support/oMLX/logs/server.log`.
- `xgrammar` + `apache-tvm-ffi` are installed `--no-deps` at the versions pinned in
  `omlx/_torch_stub.py` (`_TARGET_XGRAMMAR_VERSIONS`/`_TARGET_TVM_FFI_VERSIONS`), the way the
  release DMG does; oMLX's torch stub stands in for torch. Without them, models whose remote
  tokenizer code imports xgrammar (Qwen4) fail to load.
- Models live in `model.model_dirs` from `settings.json` (far-star: `~/.cache/huggingface/hub`;
  umac: `~/.omlx/models`). oMLX discovers both plain model folders and HF-cache entries
  (`models--Org--Name/snapshots/<hash>/`) at the top level of any model dir.
- Copy a model to another Mac with `omlx-setup sync-model <ssh-alias> <org/name>`: MacPorts
  rsync, resumable, into the remote's first model dir as `models--Org--Name`, then a check for
  dangling links, then it imports that model's model settings there and restarts oMLX.
  Both ends need this port. Use Blake's ssh aliases (see the `ssh` skill). Layout gotcha that
  shaped the rsync flags: with huggingface_hub 2.x (`hf` CLI), `snapshots/<hash>/<file>` →
  `../../blobs/<hash>`, and **that** blob is itself a symlink into a cache-wide store,
  `hub/blobs/<xx>/<hash>`, so the model folder alone holds <1 MB of real data. A plain
  `rsync -a` of the folder copies dangling links; `scp -r` follows every link and doubles the
  size. `sync-model` uses `--copy-unsafe-links` with a trailing slash on the source (the model
  folder must be the transfer root or rsync treats `../../blobs/..` as inside it). The same
  layout makes `du -shL` on a model folder count the data twice; `hf cache ls` shows the real size.
- Models that ship Python (tokenizer/chat encoder) need `trust_remote_code: true` in their
  model settings. Read the `.py` files in the snapshot before turning it on.

## Smoke test

Run it from a Terminal in the Mac's GUI session (see the ssh/keychain note above).

```bash
K=$(security find-generic-password -s app.omlx.server -a api-key -w)
printf 'Authorization: Bearer %s\n' "$K" | curl -s -H @- localhost:8000/v1/models
printf 'Authorization: Bearer %s\n' "$K" | curl -s -H @- -H 'Content-Type: application/json' \
  localhost:8000/v1/chat/completions \
  -d '{"model":"<id>","messages":[{"role":"user","content":"Say hi"}],"max_tokens":50}'
```

The response's `usage` has `generation_tokens_per_second` and `model_load_duration`.
Host-specific model notes (which models, sizes, speeds) live in machine-cfg, e.g.
`machine-cfg/far-star/omlx.md`, not here.

## To-dos (as of 2026-12-06)

State: far-star and umac both run `omlx-app @0.8.5.202612051141_0` (main `8b153658c0`) with
`omlx-setup` from that build (inside omlx-app). Neither has the split ports yet. oMLX is
**stopped on far-star** on purpose (Blake needs the memory for VMs; leave it stopped) and
running on umac. Host details: `machine-cfg/umac/omlx.md`, `machine-cfg/far-star/omlx.md`.

- [ ] **Roll out the split** (omlx-app revision 2 + omlx-setup 1.0) and confirm the
  `pre-activate` handover works: `git pull`, `sudo port -v upgrade omlx-app omlx-setup`, then
  `port installed omlx-app omlx-setup` (both active, `bin/omlx-setup` owned by omlx-setup per
  `port provides /opt/local/bin/omlx-setup`), `omlx-setup check`. Only a local destroot of
  omlx-setup was tested. omlx-app rev 2 is a new build, so approve the keychain prompt at each
  Mac's console. Do umac first (far-star's oMLX is stopped anyway). If activation still
  conflicts, deactivate omlx-app by hand (`sudo port deactivate omlx-app`), then upgrade.
- [ ] **Qwen4 smoke test on umac.** Model synced, settings imported, server healthy, but the
  test needs the API key, so run it from umac's GUI Terminal. Command and expectations:
  `machine-cfg/umac/omlx.md`.
- [ ] **Add `omlx-setup smoke-test [MODEL]`** (models list + one or two chat requests, prints
  tok/s, load time, finish reason; must run in the GUI session). Only an omlx-setup version bump
  now, no app rebuild.
- [ ] **Try Qwen4 with Claude Code on umac** (`OMLX_CLAUDE_MODEL=mlx-community--Qwen4-35B-A3B-oQ6e-mtp
  claude-local`); if it beats Qwen3-Coder-Next-4bit, change umac's default in
  `machine-cfg/scripts/claude-local`.
- [ ] **CI:** `.github/workflows/build-omlx-app.yml` triggers on `aqua/omlx-app/**` only. Add
  `sysutils/omlx-setup/**` to its paths (omlx-app depends on it), or give omlx-setup its own
  lightweight lint/destroot job.
- [ ] **After every Mac is on omlx-app ≥ `0.8.5.202612051141_2`,** drop omlx-setup's
  `pre-activate` block.
- [ ] **Upstream candidates** (jundot/omlx): `OMLX_SECRET_KEY` + not persisting env secrets
  (`patch-server-env-secrets.diff`); native keychain support in the app (would shrink
  `patch-macports-venv.diff`).
- [ ] **Work Macs:** first install there. Needs the blakeports source in `sources.conf`, then
  `sudo port -v install omlx-app`, `omlx-setup keychain-init`, `omlx-setup --start`, keychain
  prompt at the console. Check the model dir (`omlx-setup model-dir`) before `sync-model`.

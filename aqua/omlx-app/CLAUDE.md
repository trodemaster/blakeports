# omlx-app port — notes for agents

This port is how Blake runs [oMLX](https://github.com/jundot/omlx) (MLX LLM server + SwiftUI
menu bar app) on his Macs, personal and work. It is **not meant for upstream MacPorts**: it
tracks jundot/omlx `main`, carries local patches, and needs network during the build.

## What the port installs

| Path | What |
|---|---|
| `/Applications/MacPorts/oMLX.app` | Menu bar app built from source with xcodebuild, **no bundled Python**. Starts/stops/restarts the server as its child. Ad-hoc signed. |
| `${prefix}/share/omlx-app/server/` | The **patched server source** from the same commit (`omlx/`, `apps/omlx-web/`, `pyproject.toml`, `setup.py`). `omlx/_version.py` is stamped with the port version. |
| `${prefix}/bin/omlx-setup` | Per-user setup/maintenance script (`files/omlx-setup.in`, Python 3.13 stdlib). |
| `${prefix}/bin/omlx-app` | Launcher that sets `OMLX_PYTHON_OVERRIDE` (rarely needed). |

The server itself runs from a **per-user venv**, `~/.local/share/omlx/venv`. That path is
fixed: `patch-macports-venv.diff` makes the app look there. The port can't create it (MacPorts
runs as root, the venv is the user's, and pip needs the network), so **after every install or
upgrade each user runs `omlx-setup`**. Why not a root-owned venv under `${prefix}`: oMLX
installs things into its runtime at run time (e.g. the Transformers engine's PyTorch), and
per-user secrets/settings live in the home directory anyway.

## Versioning (main tracking)

- A commit pin looks like `github.setup jundot omlx <full sha>` + `version <X.Y.Z>.<YYYYMMDDHHMM>`,
  where `X.Y.Z` is `omlx/_version.py` at that commit and the timestamp is the commit's UTC
  committer time, e.g. `0.8.5.202612051141`.
- A release-tag pin is `github.setup jundot omlx X.Y.Z v` with no `version` line.
- upstream bumps `_version.py` at release time, so every main commit after release X is
  `X.<time>`, which sorts **above X and below X+1**. Moving between commit and tag pins in either
  direction never needs an epoch, as long as you don't pin an older commit than the current one.
- `revision` resets to 0 on every bump. Bump `revision` only for a port-side change
  (patch, script, Portfile logic) on the same pin, because other machines need it.
- The same version string is the app's `CFBundleShortVersionString` (`MARKETING_VERSION`)
  and the server's `omlx.__version__`; `omlx-setup check` compares both with the port.

## Updating the pin (maintainer, on a dev Mac with this repo)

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
sudo port -v upgrade omlx-app      # first time: sudo port -v install omlx-app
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
- `omlx-setup` restarts the app only if it was running (`--start` to start it anyway,
  `--no-restart` to skip). Restarting needs a GUI login session (`open`).
- `omlx-setup check` exits 1 when something needs fixing; WARN lines are informational
  (editable checkout, app not running, keychain items missing on a machine that keeps the key
  in settings.json).
- macOS 15+ (`darwin >= 24`), arm64 only. blakeports CI (`.github/workflows/build-omlx-app.yml`)
  builds it on the macOS 27 runner only.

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

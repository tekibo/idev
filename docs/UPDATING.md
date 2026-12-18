# Pulling updates from upstream

This tree is omarchy-apple-dev plus our overlay: the contained installer,
the Expo/React Native arm, the `idev` surface and the pruned framework arms.
Upstream updates are a maintainer port, not an automatic sync.

Pin: `joshuaswarren/omarchy-apple-dev` `main` at
`7ca15300e5e27f6b60cf9b811f9899731edac7b2` (2026-12-15).
Update this line whenever the pin moves.

`idev update` updates *our* tree from `main`. It knows nothing about
upstream; this document is the upstream procedure.

## What we change on top of upstream

Keep this list current. It is the overlay a new upstream commit must merge
with.

1. **Contained installer** - `install-toolchain.sh` stages 1-2 are rewritten:
   system packages are probed (`IDEV_HOME` root), missing ones are listed and
   only `IDEV_CONTAIN`-selected ones are installed contained from
   `contained-packages.tsv`. Swift and Python are pinned self-contained
   installs. `IDEV_HOME` (default `~/.local/share/idev`) is the one root.
2. **Contained execution** - `ship.sh`, `device-run.sh`, `ship-mac.sh`,
   `sdk-free/*`, `flutter/*`, `kmp/*`, `rust/*`, `shells/*`, `tools/*`,
   `linux-bin/*` and `cocoapods/install.sh` default their data paths to
   `$IDEV_HOME` instead of `$HOME`, keeping the legacy layout only when it is
   unset. `$HOME/.config/xtool` and `$HOME/.pymobiledevice3` remain the auth
   exception.
3. **Our files (never from upstream)** - `idev`, `install.sh`, `next.sh`,
   `doctor.sh`, `uninstall.sh`, `update.sh`, `VERSION`, `skills/idev/`,
   `react-native/` (the Expo arm) and this document.
4. **Pruned arms** - `flutter/`, `kmp/`, `dotnet/`, `rust/`,
   `shells/{godot,unity,nativescript,samples}/` and `tests/` are removed.
   Only the Apple toolchain, Xcode tooling and the Expo arm are supported.
5. `README.md` carries a short note about the branch.

## Procedure

Work on a branch, never directly on a dirty tree. Use repo-scoped temp
(`.internal/tmp/`), never `/tmp`, and delete it when done.

1. **Record the old pin** - the `Pin:` line above.
2. **Fetch the new upstream commit** into a scratch checkout:

   ```bash
   mkdir -p .internal/tmp
   git clone --quiet --filter=blob:none --no-checkout \
     https://github.com/joshuaswarren/omarchy-apple-dev .internal/tmp/upstream
   cd .internal/tmp/upstream
   git fetch --quiet origin <NEW_COMMIT>
   ```

3. **Read the delta** before touching anything:

   ```bash
   git diff --name-status <OLD_COMMIT>..<NEW_COMMIT>
   git log --oneline <OLD_COMMIT>..<NEW_COMMIT>
   ```

4. **Apply it file by file.** For every changed path:
   - a pruned arm (overlay 4): skip it;
   - one of our files (overlay 3): skip it;
   - otherwise: take upstream's diff for that file (`git diff OLD..NEW --
     path`) and apply it to our copy, keeping our containment adaptations
     (overlay 1-2). Never copy a file over ours wholesale unless it has no
     idev adaptation.
   - new upstream files: copy them in, then run the containment check below.
   - deleted upstream files: delete them unless they are ours.
5. **Re-apply the prune** if upstream added files under a pruned arm.
6. **Containment check** on anything new or changed:

   ```bash
   git grep -n -E '\$HOME/|Path\.home\(\)|expanduser' -- '*.sh' '*.py' 'linux-bin/*'
   ```

   A data path must default to `$IDEV_HOME` when it is set, exactly like
   `cocoapods/install.sh` does; intentional `$HOME` uses are auth and host
   integration only.
7. **Package pins**: if upstream's package list changed, update
   `contained-packages.tsv` (arch, name, version, URL, SHA-256, bins) from
   the Alpine index and the runtime pins.
8. **Verify** (no install into the real root is required):

   ```bash
   for f in $(git ls-files '*.sh'); do bash -n "$f" || exit 1; done
   PYTHONPYCACHEPREFIX=.internal/tmp/pyc python3 -m py_compile $(git ls-files '*.py')
   ./idev help
   ./next.sh
   ./doctor.sh
   # one build, build-only, no launch:
   idev build ~/Projects/apps/Healthbox/apps/ios --simulator
   ```

9. **Update the pin line** at the top of this document, then commit the port
   with the old and new commits in the message.
10. **Delete the scratch checkout** `.internal/tmp/upstream`.

## Rollback

The old tree is preserved on the `idev-first` (old main, 0.1.0 lineage) and
`idev-old` (the 1.0 Go tree) branches. If a port goes wrong, reset the branch
to the last good commit; nothing under `$IDEV_HOME` is rewritten until you run
`./install.sh`.

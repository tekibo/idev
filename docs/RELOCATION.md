# Relocating the private root

`$IDEV_HOME` is one directory. Move it to external storage, update
`IDEV_HOME`, and run `idev repair`; the toolchain, SDK and auth state travel
with it.

## Move and repair

```bash
idev auth status --json                 # before
mv /mnt/old/idev /mnt/new/idev
export IDEV_HOME=/mnt/new/idev
idev repair
idev auth status --json                 # same account, team and expiry
idev doctor
```

`idev repair` is idempotent. The wrappers resolve the root from their own
location; no wrapper keeps the old root. The venv's absolute shebangs are
rewritten to the new root. idev never runs a privileged command.

## What repair re-registers

| Item | Location | On move |
|---|---|---|
| xtool shim | `$IDEV_HOME/bin/xtool` | derives the root from its own path |
| Swift links | `$IDEV_HOME/bin/swift`, `swiftc`, `sourcekit-lsp` | relative links |
| Python links | `$IDEV_HOME/bin/python`, `python3` | relative links |
| pymobiledevice3 link | `$IDEV_HOME/bin/pymobiledevice3` | relative link |
| pymobiledevice3 venv | `$IDEV_HOME/pymobile3-venv` | `pyvenv.cfg`, interpreter link and script shebangs rewritten |
| CocoaPods wrapper | `$IDEV_HOME/bin/pod` | already self-relative; rewritten |
| native runtime wrappers | `$IDEV_HOME/runtime/bin` | already self-relative; re-linked |
| agent links | `~/.claude/skills/idev`, `~/.agents/skills/idev` | re-pointed to the new root |
| Darwin SDK registration | `$IDEV_HOME/.config/swiftpm/swift-sdks/darwin.artifactbundle` | remapped and made relative |
| iPad viewer wrapper, desktop entry, user unit | `$IDEV_HOME/bin/ipad-screen`, `~/.local/share/applications`, `~/.config/systemd/user` | regenerated when installed |
| auth links | `~/.config/xtool`, `~/.pymobiledevice3`, `$IDEV_HOME/.local/share/pymobiledevice3` | re-pointed; token and pairing bytes untouched |

The SDK bundle itself lives under `$IDEV_HOME/.config/swiftpm/swift-sdks`; its
internal symlinks are relative, so moving the directory moves the registered
SDK. If the registration is a symlink into the old root, repair remaps it to the
matching path under the new root.

## Fail closed

An explicitly set `IDEV_HOME` must exist:

```text
$ IDEV_HOME=/mnt/idev idev repair
idev repair: private root is missing: mount the idev volume at /mnt/idev
```

`idev doctor` exits non-zero with the same path in its report. idev does not
create an empty root on an unmounted volume and does not let xtool see an empty
auth directory.

## Bind-mount fallback

A tool that hardcodes the old absolute path cannot be repaired by rewriting a
link. When repair sees a stale old root, it prints the host-admin fallback:

```text
bind fallback for stale paths (host admin; idev never elevates):
  mkdir -p '/old/path/idev'
  mount --bind '/new/path/idev' '/old/path/idev'
```

`idev` prints the plan and never executes it, and it never runs `sudo`. The
mount needs root and is a host-admin action. The automated verification covers
the relative-wrapper and symlink path; the kernel mount itself is marked
**host-verified only** and must not be reported as automated. Unmount it before
moving the root again.

## Auth preservation

Repair calls the same auth gate as setup and update: it checks the recorded
hashes and rewrites only the links. It never runs `xtool auth login`, logout, or
a token rotation; `idev auth status` remains the read-only account check. The
migration backup under `$IDEV_HOME/state/auth-backup` stays until
`idev auth confirm`.

The transient gate hashes the fixture token and pairing records, moves the
root, runs repair, and asserts both hashes and the account fields are unchanged.
It also covers the missing-root and bind-plan branches. See
[`docs/DOCTOR.md`](DOCTOR.md#auth-gate).

## Verification status

| Check | Status |
|---|---|
| Relative wrappers and registration after `mv` | automated |
| Auth hashes and account fields after `mv` | automated |
| Missing explicit root fails with the path | automated |
| `--purge-auth` confirmation and default preservation | automated |
| Real kernel bind mount at the old path | host-verified only |

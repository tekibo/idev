# Setup, runtime and maintenance

## Install the CLI

```bash
curl -fsSL https://github.com/tekibo/idev/releases/latest/download/install.sh | sh
```

The installer verifies the release SHA-256 and writes `~/.local/bin/idev`.
`IDEV_INSTALL_DIR` changes the destination.

## Read the state first

```bash
idev next
idev next --json
idev doctor
idev doctor --json
idev doctor --private        # force the private-toolchain report
```

`idev next` checks source pins, the host floor, the private runtime, the
Darwin SDK, Darwin tools/OAM, flows and the project, then prints the one missing
step. It never changes anything. `idev doctor --json` is the full report; each
check has `id`, `class`, `status`, `detail`, `hint`, `fixable_by`, `critical`,
and `version` when the tool reports one.

## Host floor

```bash
idev system plan
idev system plan --json
```

The host floor is Linux, glibc, `/bin/sh` with coreutils, and USB access.
`idev system` only reports; it never prints a package command and never runs
`sudo`. A missing item is a host problem, not an idev install step.

## Host-first selection

`idev setup` probes host git, Python, Node, Ruby, Rust, .NET, Java, clang,
OpenSSL, the helpers and the device tools before installing anything. An
adequate host tool is linked into the stable private path and no duplicate
private copy is downloaded; the private installers are the fallback. Swift is
the pinned private cross-compiler and is never host-selected.

`idev doctor` prints each `host.<tool>` path/version and the selected
`provider.<component>` (`host` or `private`). Use `idev setup --private` or the
global `idev --private` to force full private isolation. Host use is read-only:
no package manager, no rustup target or .NET workload mutation.

`idev lsp` uses a compatible host `swift`/`sourcekit-lsp` when setup selected
one; otherwise it runs `$IDEV_HOME/bin/sourcekit-lsp`. The LSP
initialize/workspace-root replay is unchanged.

## Private runtime

`$IDEV_HOME/runtime` is the private fallback for git, OpenSSL,
libimobiledevice, usbmuxd and the helpers (`zip`, `unzip`, `rsync`, `make`,
`file`, `jq`). Python, Node and Ruby are separate private fallbacks; Node is the
official nodejs.org tarball verified against `SHASUMS256.txt`.

```bash
idev setup --runtime
idev runtime status
idev runtime status --json
idev runtime usbmuxd          # foreground private daemon
```

`idev devices` uses xtool when installed, otherwise the private `idev*`
clients, and the host usbmuxd socket. When no daemon is running it fails closed
with the socket path. `idev runtime usbmuxd` never starts automatically and
refuses to compete with a host daemon.

## Private toolchain and setup flags

`$IDEV_HOME` defaults to `~/.local/share/idev`.

```bash
idev setup --base
```

Installs the shared payloads: native runtime, apple-tools, Swift, Node,
prebuilt xtool, portable Python, pymobiledevice3, rcodesign and ipsw. Use the
narrower steps when repairing:

| Flag | Installs |
|---|---|
| `--runtime` | Host git/OpenSSL/libimobiledevice/helpers when adequate, else the private runtime |
| `--swift` | Private Swift toolchain and the glibc development sysroot |
| `--node` | Host Node when adequate, else private Node |
| `--python` | Host Python when adequate (may create the venv), else portable Python |
| `--pymobile` | The pymobiledevice3 venv on the selected Python |
| `--cocoapods` | Host Ruby with dev headers when adequate, else portable Ruby; gems stay private |
| `--xtool` | Prebuilt xtool (`--source` for a maintainer build) |
| `--multi-platform` | The x86sim xtool for tvOS/watchOS/visionOS (maintainer) |
| `--apple-tools` | Darwin tools and OAM |
| `--payloads` | The release payloads |
| `--rcodesign` | rcodesign |
| `--ipsw` | ipsw |
| `--swift-build` | Swift Build |
| `--xcode` | The generic Xcode arm and its SDK view |
| `--xcode-tools` | Carthage, XcodeGen and Tuist |
| `--dotnet` | Host .NET with the iOS workload when adequate, else the private SDK |
| `--rust` | Host Rust with iOS targets when adequate, else the private rustup toolchain |
| `--games` | Godot editor and iOS template plus the Unity export driver |
| `--shells` | Shell payload and pinned Capacitor/Cordova CLIs |

`--force` reinstalls, `--private` forces isolation, `--install-self` installs the
manager, and `--dry-run` prints the plan. `idev setup --base --dry-run --json`
emits the base plan.

## Flows

A flow selects an optional framework arm:

```bash
idev setup --flow reactnative          # Expo + React Native
idev setup --flow reactnative --no-expo # bare React Native
idev setup --flow flutter
idev setup --flow kmp
idev setup --flow dotnet
idev setup --flow rust
idev setup --flow nativescript
idev setup --flow games
idev setup --flow shells
```

The selection is saved in `$IDEV_HOME/config/flows.json`.

## Darwin SDK and Xcode.xip

The user downloads `Xcode.xip` from Apple; idev never does.

```bash
idev xcode list
idev xcode import /path/to/Xcode.xip
idev xcode select <name>
idev xcode remove <name>
idev sdk install /path/to/Xcode.xip
idev sdk status --json
```

`idev setup --apple-tools` builds `actool` and OAM into the SDK. For the
multi-platform SDK:

```bash
idev setup --multi-platform
idev sdk build /path/to/Xcode.xip /tmp/darwin-sdk --install
```

`idev sdk build` accepts `Xcode.xip` or an extracted `Xcode.app` directory. On
an `Xcode.app` input it first removes macOS AppleDouble `._*` files, which would
otherwise be mistaken for SDKs; copy the tree with `COPYFILE_DISABLE=1` to avoid
them. It downloads the pinned toolset and OAM archives, asserts the SDK stamp
and the nine platforms, and refuses a wrong stamp or a slim SDK before
installing.

## External storage and repair

`$IDEV_HOME` is relocatable. Move it, then run:

```bash
idev repair
idev repair --json
idev doctor
```

`repair` re-registers the SDK and rewrites the private wrappers, agent links,
pymobiledevice3 venv and auth links. If a tool still needs the old hardcoded
path, repair prints the host-admin bind-mount commands; idev never runs them.
idev fails closed with the expected path when an explicit `$IDEV_HOME` is
absent.

## Auth state

xtool owns the Apple ID token at `~/.config/xtool/data/XTLAuthToken`. Setup
exposes it and the pymobiledevice3 pairing records through a symlink or bind
mount into `$IDEV_HOME/state/xtool` and `$IDEV_HOME/state/pymobiledevice3`.
It copies, verifies with `idev auth status --json`, swaps, verifies again, and
rolls back on any difference. The backup stays until `idev auth confirm`.
idev never logs in, logs out, rotates or rewrites the token.

## Source pins and config

```bash
idev config migrate --dry-run
idev config migrate
idev config migrate --yes
idev config refresh
```

`idev config migrate` merges `sources.json` against the last applied defaults.
Conflicting editable fields are confirmed; a changed required pin is reported
with its current and required values. Non-interactive use without `--yes`
stops instead of guessing. Every write creates a timestamped backup.
`idev config refresh` resets the user copy to the embedded defaults.

## Updates

```bash
idev update check
idev update check --json
idev update apply apple-tools
idev update apply --all
idev update clean --dry-run
idev update clean
```

Updates cover the manager plus every base, payload and framework component.
`idev update check` is the source of truth. `idev update apply --all` updates
every outdated component, reconciles the manager from the release artifact,
then refreshes an installed agent skill. `idev update apply idev` updates only
the CLI and prints a restart reminder.

`idev update clean` removes update downloads, build caches and stale files. It
asks before deleting and keeps the SDK, auth, current config and state, xips and
installed payloads. Use `--dry-run` to inspect and `--yes` for non-interactive
runs. The manifest is at
`https://github.com/tekibo/idev/releases/latest/download/manifest.json`.

The manager update verifies the archive SHA-256 and atomically replaces the
running binary. An unsupported required pin is shown as `unsupported`.

## Agent skill

```bash
idev agents status
idev agents install
idev agents uninstall
```

`install` writes the skill under `$IDEV_HOME/skills/idev`, links it into the
agent skill directories, and adds the instruction section. `status` reports a
stale skill after an idev update; `install` refreshes it.

## Uninstall

```bash
idev uninstall --dry-run
idev uninstall
```

The report lists managed paths, the host-floor state and user configs. The CLI
asks for the exact phrase `remove idev`. `--keep <id>` keeps components;
`--purge-auth` also removes Apple auth and pairing state and asks for
`remove idev and auth` instead. Run `idev agents uninstall` first to remove the
agent instruction section.

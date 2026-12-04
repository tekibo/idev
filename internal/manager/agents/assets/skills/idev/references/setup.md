# Setup and updates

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
```

`idev next` checks source pins, the host floor, the private runtime, the
Darwin SDK, Darwin tools/OAM, flows, and the project. It never changes anything.

`idev doctor --json` is the full report. Each check has `id`, `class`,
`status`, `detail`, `hint`, `fixable_by`, `critical`, and `version` when the
tool reports one. The private Node check shows `node --version`.

## Host floor

```bash
idev system plan
```

`idev system plan` reports the host floor: Linux, glibc, `/bin/sh` with
coreutils, and USB access. It does not print a package command and it never runs
`sudo`. A missing item is a host problem, not an idev install step.

## Host-first selection

`idev setup` probes host git, Python, Node, Ruby, Rust, .NET, Java, clang,
OpenSSL, the helpers and the device tools before it installs anything. Swift
is the pinned private cross-compiler, not a host-selected component. An adequate host tool is linked into the stable private
path and no duplicate private copy is downloaded; the private installers are
the fallback. `idev doctor` prints each `host.<tool>` path/version and the
selected `provider.<component>`. Use `idev setup --private` or the global
`idev --private` to force full private isolation. Host use is read-only: no
package manager, no rustup target or .NET workload mutation.

`idev lsp` runs the private `$IDEV_HOME/bin/sourcekit-lsp` that matches the
pinned Swift toolchain. The LSP initialize/workspace-root replay is unchanged.

## Private runtime

`$IDEV_HOME/runtime` is the private fallback for git, OpenSSL,
libimobiledevice, usbmuxd and the helpers (`zip`, `unzip`, `rsync`, `make`,
`file`, `jq`). Nothing comes from the system and no compiler is used. Python,
Node and Ruby are separate private fallbacks; Node is the official nodejs.org
tarball, verified against `SHASUMS256.txt`, at `$IDEV_HOME/node`.

```bash
idev setup --runtime
idev runtime status
idev runtime status --json
```

`idev devices` uses xtool when it is installed, otherwise the private `idev*`
clients, and the host usbmuxd socket.
When no daemon is running it fails closed with the socket path. Run
`idev runtime usbmuxd` in another terminal to use the private daemon; it never
starts automatically and refuses to compete with a host daemon.

## Private toolchain

`$IDEV_HOME` defaults to `~/.local/share/idev`.

```bash
idev setup --base
```

Installs the shared payloads and components: the native runtime, apple-tools,
Swift, Node, prebuilt xtool, the portable Python, pymobiledevice3, rcodesign,
and ipsw. Use the narrower
steps when repairing:

```bash
idev setup --runtime --dry-run
idev setup --runtime
idev setup --swift --dry-run
idev setup --swift
idev setup --node
idev setup --xtool
idev setup --xtool --source   # maintainer source build
idev setup --apple-tools
idev setup --python
idev setup --pymobile
idev setup --cocoapods
idev setup --payloads
idev setup --rcodesign
idev setup --ipsw
idev setup --swift-build
```

Each step is independent. `--dry-run` prints the command without running it.
`idev setup --swift` also installs the pinned glibc development sysroot at
`$IDEV_HOME/lib/glibc` for host C/C++ links and native gem extensions.

## External storage

`$IDEV_HOME` is relocatable. Move it, then run:

```bash
idev repair
idev doctor
```

`repair` re-registers the SDK and rewrites the private wrappers, the agent
links, the pymobiledevice3 venv and the auth links. `idev repair --json` lists
every checked item. If a tool still needs the old hardcoded path, repair prints
the host-admin bind-mount commands; idev never runs them. The auth state uses
the same shim. idev fails closed with the expected path when an explicit
`$IDEV_HOME` is absent.

## Auth state

xtool owns the Apple ID token at `~/.config/xtool/data/XTLAuthToken`. Setup
exposes it and the pymobiledevice3 pairing records through a symlink or bind
mount into `$IDEV_HOME/state/xtool` and
`$IDEV_HOME/state/pymobiledevice3`. It copies, verifies
`idev auth status --json`, swaps, verifies again, and rolls back on any
difference. The backup stays until `idev auth confirm`. idev never logs in, logs
out, rotates or rewrites the token during setup, update, repair or relocation.
If the state target is missing, idev fails closed with the expected path.

## Darwin SDK and Xcode.xip

The user downloads `Xcode.xip` from Apple. idev never does.

```bash
idev xcode list
idev xcode import /path/to/Xcode.xip
idev sdk install /path/to/Xcode.xip
idev sdk status --json
```

The Darwin SDK and Darwin tools are private. SwiftUI support comes from this
step. `idev setup --apple-tools` builds `actool` and OAM into the SDK.

## Flows

A flow selects the optional framework arm:

```bash
idev setup --flow reactnative          # Expo + React Native
idev setup --flow reactnative --no-expo # bare React Native
idev setup --flow flutter
idev setup --flow kmp
idev setup --flow dotnet
idev setup --flow rust                    # Rust toolchain and iOS targets
idev setup --flow games                   # Godot editor/template + game export drivers
idev setup --xcode                       # generic Xcode and CocoaPods
idev setup --xcode-tools                 # Carthage, XcodeGen, Tuist
```

The xcode arm owns its own SDK view under `$IDEV_HOME/xcode/sdk-view`; the
shared Darwin SDK is never mutated. Drive it with `idev xcodebuild` and
`idev xcbuild`; `idev build` routes an `.xcodeproj`/`.xcworkspace` there.
`idev xcarchive` builds an archive when given a project or workspace, and
`idev xcframework` wraps prebuilt slices. A CocoaPods workspace builds after
`idev pod install`:

```bash
idev xcodebuild -project App.xcodeproj -scheme App -archivePath dist/App.xcarchive archive
idev xcodebuild -exportArchive -archivePath dist/App.xcarchive -exportPath dist/export
idev xcarchive -workspace App.xcworkspace -scheme App -o dist/App.xcarchive
idev xcframework -framework ios/App.framework -framework ios-sim/App.framework -output dist/App.xcframework
idev pod install
idev xcodebuild -workspace App.xcworkspace -scheme App build
```

RN and Expo projects are refused by the arm.

`expo` and `reactnative` share the React Native/Expo arm. `--no-expo` keeps bare
React Native and disables Expo. The selection is saved in
`$IDEV_HOME/config/flows.json`.

## Source pins and migration

```bash
idev config migrate --dry-run
idev config migrate
idev config migrate --yes
idev config refresh
```

`idev config migrate` merges `sources.json` against the last applied defaults.
Conflicting editable fields are confirmed; a changed required pin is reported
with its current and required values. Non-interactive use without `--yes` stops
instead of guessing. Every write creates a timestamped backup.

`idev config refresh` resets the user copy to the embedded defaults.

## Updates

```bash
idev update check
idev update check --json
idev update apply apple-tools
idev update apply pymobiledevice3
idev update apply --all
idev update clean --dry-run
idev update clean
```

Updates cover the manager plus every base, payload, and framework component.
`idev update check` is the source of truth. `idev update apply --all` updates
every outdated component and reconciles the manager from the release artifact,
then refreshes an installed agent skill. `idev update apply idev` updates only
the CLI and prints a restart reminder.

`idev update clean` shows the update downloads and build caches, asks before
removing them, and keeps the SDK, auth, current config and state, xips, and
installed payloads. Use `--dry-run` to inspect and `--yes` for non-interactive runs. The
manifest and assets are GitHub Release files:

```text
https://github.com/tekibo/idev/releases/latest/download/manifest.json
```

The manager update downloads the archive, verifies its SHA-256, and atomically
replaces the running binary. An unsupported required pin is shown as `unsupported`.

## Uninstall

```bash
idev uninstall --dry-run
idev uninstall
```

The report lists managed paths, the host-floor state, and user configs. The CLI
asks for the exact phrase `remove idev`. Run `idev agents uninstall` first to
remove the agent instruction section. Auth state is kept unless `--purge-auth`
is used; that mode asks for `remove idev and auth` instead.

`idev uninstall` is the kill switch; it removes only idev-managed paths and
lists the user configs it will not remove. Preview it with
`idev uninstall --dry-run`.

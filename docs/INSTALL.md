# Install and setup

`idev` installs a self-contained iOS toolchain on Linux. Everything lives under
`$IDEV_HOME`; no system packages and no `sudo`.

> `1.0.0` is the self-contained base release. It installs the private runtime,
> the prebuilt xtool archives for `x86_64` and `aarch64`, and the project arms
> from a pinned release manifest.

## Install the CLI

```bash
curl -fsSL https://github.com/tekibo/idev/releases/latest/download/install.sh | sh
```

The installer verifies the release SHA-256 and writes `~/.local/bin/idev`.
`IDEV_INSTALL_DIR` changes the destination.

The bootstrap script needs `curl` or `wget`; that downloader is the only host
tool outside the floor. A host with neither can download
`idev-linux-<arch>.tar.gz` and `SHA256SUMS` with its own tool, verify the sum
and extract `idev`; the release and clean-host gates use that archive path.

```bash
idev next
```

`idev next` is read-only. It prints the setup steps and the one command to run
next. `idev next --json` is the machine-readable form.

## Host floor

The host supplies Linux, glibc, `/bin/sh` with coreutils, and USB access for a
connected device. idev does not install or replace any of them.

```bash
idev system plan
```

`idev system plan` reports the host floor. It does not print a package command
and it never runs `sudo`. `idev setup` checks the same floor before it writes
anything and stops with the missing item.

## Private toolchain

`$IDEV_HOME` defaults to `~/.local/share/idev`.

```bash
idev setup --base
```

This installs the shared toolchain and the private runtime:

- apple-tools
- the native runtime: git, OpenSSL, libimobiledevice, usbmuxd and the helpers
- Swift
- xtool
- a portable Python and the pymobiledevice3 venv made by it
- rcodesign
- ipsw
- Node and Ruby

The native runtime installs first. It is a prebuilt musl tree pinned by URL and
SHA-256 in `sources.lock`; it needs no compiler, system headers or host
libraries.

Repair one component at a time:

```bash
idev setup --runtime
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
idev setup --xcode
idev setup --rust
```

`--dry-run` prints the plan without installing. `idev setup --xtool --dry-run`
prints the exact prebuilt archive, version and SHA-256. `scripts/build-release`
fails before writing a manifest when either architecture archive is missing.

## Release gate

Maintainers assemble and validate a release locally:

```bash
scripts/build-release dist            # both xtool arches + every payload
scripts/build-release --assemble dist # after the CI xtool matrix
scripts/check-manifest dist
IDEV_CLEAN_HOST_SDK=/path/to/darwin.artifactbundle \
  scripts/check-clean-host dist
```

`check-clean-host` serves `dist/` over a local HTTP manifest and installs into
a fresh root inside a minimal Debian container. It has no sudo, package manager
or system runtime, then checks the auth fixture hashes, `idev doctor`,
`idev update check` and `idev update apply --all`. The Swift compat archive is
part of the release, so `swift --version` works without host libraries. A full
C link (Swift build, native gems) still needs the host's glibc development
headers and crt objects; on a minimal image the reactnative flow is recorded as
`blocked` with that exact reason instead of being faked. If no container runner
is available the script exits `3` with `blocked: no container runner`, so the
row is recorded rather than skipped silently. The Darwin SDK is a user-supplied
`Xcode.xip` build and is never redistributed; without it the SDK-dependent
build rows stay `build-only`.

`--pymobile` installs the
private Python first when it is absent, then creates the venv under
`$IDEV_HOME/pymobile3-venv` with no system `python3`, `pip`, `venv` or package
manager. The wheel set is hash-locked per architecture and installed with
`pip install --require-hashes --no-deps`; an unlisted wheel fails closed. An
existing `$HOME/pymobile3-venv` symlink into the private root is honoured
read-only, but setup never creates or modifies it.

`idev setup --cocoapods` installs the shared CocoaPods layer:
Homebrew portable Ruby 3.4.6, CocoaPods 1.16.2 and the gems pinned in
`gems.lock` under `$IDEV_HOME/cocoapods`, plus the Linux hooks, shims, one Node
preload and the `$IDEV_HOME/bin/pod` wrapper. It never calls a system `ruby`,
`gem` or `bundle`; native gems use the private clang and the private native
runtime's `make`. When an Expo project needs the autolinking patch, `pod` runs
it with the private `$IDEV_HOME/python/bin/python3` and stops with that path if
the interpreter is absent. It never falls back to a system `python3`.

## Auth state

The first run moves the existing xtool token and pymobiledevice3 pairing records
into `$IDEV_HOME/state` and keeps their hardcoded paths through a symlink or
bind mount:

```bash
idev auth status --json   # before
idev auth migrate         # copy -> verify -> swap -> verify, rollback on drift
idev auth status --json   # same account, team and expiry
idev auth confirm         # remove the backup when satisfied
idev auth migrate --adopt # re-record the account after an intentional xtool login
```

The token stays at `~/.config/xtool/data/XTLAuthToken` for xtool and the
pairing records stay at `~/.pymobiledevice3` for pymobiledevice3. The
authoritative copies are `$IDEV_HOME/state/xtool` and
`$IDEV_HOME/state/pymobiledevice3`; the backup stays under
`$IDEV_HOME/state/auth-backup` until you confirm. idev never runs `xtool auth`
login or logout during setup, update or repair. If `$IDEV_HOME` is not mounted,
idev fails closed with the expected path instead of showing a fresh login.

On a filesystem without symlinks, `idev auth migrate --bind` verifies the
private copy and prints the host mount commands. The bind mount is a host-admin
step; idev never runs `sudo`.

## Self-contained runtime

The runtime installs under `$IDEV_HOME`. Nothing comes from the system:

- Python for pymobiledevice3 and the helper scripts
- Node for React Native, Expo and the JavaScript shells: the official
  nodejs.org tarball for `x86_64` or `aarch64`, verified against the official
  `SHASUMS256.txt` and installed at `$IDEV_HOME/node`
- Ruby for the CocoaPods layer
- git, OpenSSL, libimobiledevice, usbmuxd and the helpers

The native runtime lives in `$IDEV_HOME/runtime`:

```bash
idev setup --runtime
idev runtime status
idev runtime status --json
```

`idev runtime status` reports each component with its installed version.
`idev devices` uses xtool when it is installed, otherwise the private `idev*`
clients, and the host `usbmuxd` socket.
When no daemon is running, it fails closed with the socket path rather than
starting a second daemon. To run the private daemon in the foreground:

```bash
idev runtime usbmuxd
```

This is unprivileged and never daemonises; run it in another terminal. It
refuses to start when the host daemon already owns `/var/run/usbmuxd`.

## Xcode and the Darwin SDK

Download `Xcode.xip` from Apple, then import it and install the SDK:

```bash
idev xcode list
idev xcode import /path/to/Xcode.xip
idev sdk install /path/to/Xcode.xip
idev sdk status --json
```

The Darwin SDK and Darwin tools are private. SwiftUI support comes from this
step. `idev setup --apple-tools` builds `actool` and OAM into the SDK.

## Flows

```bash
idev setup --flow reactnative          # Expo + React Native
idev setup --flow reactnative --no-expo # bare React Native
idev setup --flow flutter
idev setup --flow kmp
idev setup --flow dotnet
idev setup --flow rust
```

The xcode arm installs on demand:

```bash
idev setup --xcode          # sweetpad, xcodebuild, xcbuild, build-project
idev setup --xcode-tools
```

`idev setup --xcode` installs sweetpad 0.1.29 (pinned by URL and SHA-256) and
the arm payload under `$IDEV_HOME/xcode`, then builds `$IDEV_HOME/xcode/sdk-view`
from the registered Darwin SDK. The view is the arm's own: the shared SDK the
RN arm overlays is read-only, and `version.plist`, `SDKSettings.plist` and the
per-platform `ibtool` are materialized inside the view. Hosts without a Darwin
SDK still install the arm; `idev xcodebuild` then fails closed with the view
path until `idev sdk status` shows a registered SDK.

```bash
idev xcodebuild -list
idev xcodebuild -project App.xcodeproj -scheme App build
idev xcodebuild -workspace App.xcworkspace -scheme App -showBuildSettings
idev xcodebuild -version
idev xcodebuild -showsdks
idev xcbuild -project App.xcodeproj -scheme App build
```

`idev build` routes an `.xcodeproj` or `.xcworkspace` to `idev xcodebuild`.

The xcode arm is separate from the protected RN arm. `idev xcodebuild` refuses
RN and Expo projects; use `idev expo` or `idev rn`, which never route through
the generic `xcodebuild`/`xcbuild`/sweetpad path.

The selection is saved in `$IDEV_HOME/config/flows.json`. SwiftUI uses the base
toolchain and needs no flow.

## Rust

```bash
idev setup --flow rust     # payload and toolchain
idev rust setup            # toolchain only, or after a payload update
idev rust setup --check    # toolchain, targets and the C link check
idev rust build --simulator
idev rust build --device
```

`idev rust setup` downloads the pinned `rustup-init` for `x86_64` or `aarch64`,
verifies its SHA-256, and installs rustup, rustc and the two iOS targets under
`$IDEV_HOME/rust`. No system rustup, cargo or rustc is used; `RUSTUP_HOME` and
`CARGO_HOME` stay private. A simulator or device build also needs the Darwin SDK
from `Xcode.xip`, so a host without it reports the expected SDK path and stops
before cargo runs.

## External storage

`$IDEV_HOME` is relocatable. Move it, then run:

```bash
idev repair
idev doctor
```

The repair rewrites the relative wrapper links, the xtool shim, the Swift,
Python and pymobiledevice3 bin links, the CocoaPods wrapper, the agent links,
the SwiftPM Darwin SDK registration and the auth links. It also repairs the
pymobiledevice3 venv (`pyvenv.cfg`, interpreter link and console-script
shebangs). The command is idempotent and never logs in or out.

`idev repair --json` reports every wrapper and registration it checked. When a
tool still embeds an old absolute path, it prints the host-admin fallback:

```text
bind fallback for stale paths (host admin; idev never elevates):
  mkdir -p '/old/path/idev'
  mount --bind '/new/path/idev' '/old/path/idev'
```

The mount needs root, so idev prints it and never runs it or `sudo`. The
automated gate covers the relative-wrapper and symlink path; a real kernel bind
mount is host-verified only. See [`docs/RELOCATION.md`](RELOCATION.md) for the
full procedure.

If `$IDEV_HOME` is explicitly set and the directory is absent, commands fail
closed with the expected path instead of creating an empty root or showing a
fresh login:

```text
idev repair: private root is missing: mount the idev volume at /mnt/idev
```

The auth state uses the same shim. A move keeps the token and pairing records
byte-identical; only the links are rewritten.

## iPad viewer

```bash
idev setup --apple-tools
idev ipad-screen install
idev ipad-screen start --udid <udid>
```

Tailscale runs in userspace mode from `$IDEV_HOME`; no system daemon and no
`sudo`. The iPad needs USB trust and Developer Mode. TUN-based tunneld and RSD
paths are not part of the default; use them only with an explicit privileged
setup.

## Agent skill

```bash
idev agents install
idev agents status
```

The embedded skill is written under `$IDEV_HOME/skills/idev` and linked into
`~/.claude/skills` and `~/.agents/skills`. It covers install, update, cleanup,
setup, `next`, `doctor`, project flows, devices, shipping, the iPad viewer, and
uninstall.

## Updates

```bash
idev update check
idev update apply --all
idev update apply idev
idev update clean --dry-run
idev update clean
```

The manifest and assets are GitHub Release files:

```text
https://github.com/tekibo/idev/releases/latest/download/manifest.json
```

`apply` verifies the release SHA-256. `apply --all` updates outdated components,
reconciles the manager binary, and refreshes an installed agent skill. Restart
`idev` afterwards. Auth state is never touched.

`update clean` removes update downloads and build caches after showing the total
and asking for confirmation. `--dry-run` shows the plan; `--yes` skips the
prompt. The SDK, auth, config, state, xips, and installed payloads stay.

## Configuration

```bash
idev config migrate --dry-run
idev config migrate
idev config refresh
```

`migrate` merges `sources.json` with the latest defaults and confirms conflicting
editable fields. Each write creates a timestamped backup. `refresh` resets the
user copy to the embedded defaults.

## Verification

```bash
idev doctor
idev doctor --json
idev devices --json
```

## Uninstall

```bash
idev uninstall --dry-run
idev uninstall
```

See [UNINSTALL.md](UNINSTALL.md).

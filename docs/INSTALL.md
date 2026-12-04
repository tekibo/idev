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
- Swift and the pinned glibc development sysroot
- xtool
- a portable Python and the pymobiledevice3 venv made by it
- rcodesign
- ipsw
- Node and Ruby

Setup is host-first. It probes git, Python, Node, Ruby, Rust, .NET, Java,
clang, OpenSSL, the helpers and the device tools; an adequate host tool is
linked into the stable private path and no duplicate downloader runs. Swift is
the pinned private cross-compiler, so `idev lsp` uses the matching private
SourceKit-LSP. `idev doctor` lists each `host.<tool>` path/version and the
selected `provider.<component>`. The private installers remain the fallback
when the host tool is absent or below the component minimum. `idev setup
--private` (or a global `idev --private`) forces full private isolation, which
is the pre-host-first behavior. Host use is read-only: setup never runs a
package manager, adds a rustup target or installs a .NET workload on the host.

The native runtime installs first when any of its tools is missing. It is a
prebuilt musl tree pinned by URL and SHA-256 in `sources.lock`; it needs no
compiler, system headers or host libraries.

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
idev setup --games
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
`idev update check` and `idev update apply --all`. The Swift compat archive and
the pinned `glibc-dev` sysroot are part of the release, so `swift --version`,
C/C++ host links and native gem extensions (`bigdecimal`, `nkf`) work without
host development packages. SwiftPM's manifest compiler still probes the
conventional `/usr/include` for `SwiftGlibc`; on a minimal image the
`swift-build` flow is recorded as `blocked` with that exact reason instead of
being faked. The documented fallback is to bind the release sysroot over the
conventional path (`mount --bind $IDEV_HOME/lib/glibc/usr/include /usr/include`),
which the release never performs itself. If no container runner is available
the script exits `3` with `blocked: no container runner`, so the row is recorded
rather than skipped silently. The Darwin SDK is a user-supplied `Xcode.xip`
build and is never redistributed; without it the SDK-dependent build rows stay
`build-only`.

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

### tvOS, watchOS and visionOS

The base SDK is iOS and macOS only. The multi-platform phase installs the
x86sim xtool beside the base pin and rebuilds the SDK from the same `Xcode.xip`:

```bash
idev setup --multi-platform
idev sdk build /path/to/Xcode.xip /tmp/darwin-sdk --install
idev sdk status --json          # stamp and all nine platforms
idev doctor                     # private.multi_platform
```

`idev sdk build` downloads the pinned Darwin toolset and OAM runtime archives,
asserts `epoch=6,darwinTools=1.2.0-x86sim.1,oam=1.4.1` and the tvOS, watchOS,
visionOS and simulator platforms, and refuses a wrong stamp or a slim SDK
before installing. Build a platform with `--triple`:

```bash
idev xtool dev build -c release --triple arm64-apple-tvos
idev xtool dev build -c release --triple arm64_32-apple-watchos
idev xtool dev build -c release --triple arm64-apple-xros
idev xtool dev build -c release --triple arm64-apple-tvos-simulator
```

Signing needs the account token; `idev auth status` only reads it. Install and
launch use the userspace RemotePairing tunnel by default:

```bash
idev tvos pair
idev tvos status --json
idev tvos install --bundle App.app --bundle-id com.example.app --udid <remote-id>
idev tvos launch --bundle-id com.example.app --udid <remote-id>
```

No TUN device, root or daemon is involved; `--tunnel UDID@HOST:PORT` uses an
existing tunneld. A privileged tunneld is an explicit manual exception and
idev never starts it. See [TVOS.md](TVOS.md). watchOS and visionOS are build
and sign only.

## Flows

```bash
idev setup --flow reactnative          # Expo + React Native
idev setup --flow reactnative --no-expo # bare React Native
idev setup --flow flutter
idev setup --flow kmp
idev setup --flow dotnet
idev setup --flow rust
idev setup --flow nativescript     # NativeScript payload, CocoaPods layer, xcode arm
idev setup --flow games           # Godot editor + iOS template, Unity export driver
idev setup --flow shells          # Capacitor, Ionic, Cordova
```

The `games` flow installs the game-shell payload and the pinned Godot 4.7.2
Linux editor with its iOS export template (about 1.3 GB downloaded once; only
`templates/ios.zip` is kept). `idev godot setup` reruns just that step. Unity
is external: the flow installs the export driver only, and `idev unity setup`
prints the editor prerequisite instead of installing anything.

The Flutter flow installs the arm and the shared CocoaPods layer. The Flutter
SDK itself is external: install it and put `flutter` on `PATH` (or set
`FLUTTER`), then run `idev flutter setup` to build the Linux-hosted iOS
`gen_snapshot`. Pod-only plugins also need `idev setup --xcode`.

The xcode arm installs on demand:

```bash
idev setup --xcode          # sweetpad, xcodebuild, xcbuild, build-project
idev setup --xcode-tools    # Carthage, XcodeGen and Tuist
```

`idev setup --xcode-tools` extracts the payload under
`$IDEV_HOME/xcode-tools` and builds the pinned source commits with the private
Swift toolchain: Carthage 0.40.0 and its Linux patches, XcodeGen 2.49.0, and
Tuist's ProjectDescription 4.218.5. Private git resolves and checks out the
pinned commits. The commands are `idev carthage`, `idev xcodegen` and
`idev tuist`; each generated project then builds with `idev xcodebuild`.

```bash
idev carthage bootstrap --use-xcframeworks --platform iOS
idev xcodegen generate
idev tuist generate
```

`idev next` offers `idev setup --xcode-tools` when the project has a Cartfile,
`project.yml`, `Project.swift` or `Tuist/`.

`idev setup --xcode` installs sweetpad 0.1.29 (pinned by URL and SHA-256) and
the arm payload under `$IDEV_HOME/xcode`, then builds `$IDEV_HOME/xcode/sdk-view`
from the registered Darwin SDK. The view is the arm's own: the shared SDK the
RN arm overlays is read-only, and `version.plist`, `SDKSettings.plist` and the
per-platform `ibtool` are materialized inside the view. Hosts without a Darwin
SDK still install the arm; `idev xcodebuild` then fails closed with the view
path until `idev sdk status` shows a registered SDK.

The same payload carries the packaging tools: `archive`, `-exportArchive` and
`-create-xcframework` through sweetpad and the arm's `tools/xcframework.py`.
`idev doctor --private` reports them as `private.xcode_packaging`.

```bash
idev xcodebuild -list
idev xcodebuild -project App.xcodeproj -scheme App build
idev xcodebuild -workspace App.xcworkspace -scheme App -showBuildSettings
idev xcodebuild -project App.xcodeproj -scheme App -archivePath dist/App.xcarchive archive
idev xcodebuild -exportArchive -archivePath dist/App.xcarchive -exportPath dist/export
idev xcarchive -workspace App.xcworkspace -scheme App -o dist/App.xcarchive
idev xcframework -framework ios/App.framework -framework ios-sim/App.framework -output dist/App.xcframework
idev xcodebuild -version
idev xcodebuild -showsdks
idev xcbuild -project App.xcodeproj -scheme App build
```

`idev xcarchive` keeps the #12 packager for a built `.app` and dSYMs (xtool and
RN delivery); with `-project`/`-workspace`, `-archivePath` or an Xcode project
in the current directory it builds the archive through the arm instead. The
archive has Xcode's layout: `Products/Applications/<App>.app`, `dSYMs/` and the
root `Info.plist` with `ArchiveVersion`, `CreationDate`, `Name`, `SchemeName` and
`ApplicationProperties`. `idev xcframework` wraps prebuilt slices with the
matching `Info.plist` (`AvailableLibraries`, `LibraryIdentifier`,
`SupportedPlatform`, `SupportedArchitectures`, `XCFrameworkFormatVersion`).
`-exportArchive` runs through sweetpad's export; a signed IPA/package needs an
Apple identity and provisioning profile, while an unsigned archive still builds
and ad-hoc signs.

A CocoaPods workspace builds after the shared layer's real `pod install`:

```bash
idev setup --cocoapods
idev pod install
idev xcodebuild -workspace App.xcworkspace -scheme App build
```

The workspace scheme, the app target's Pods xcconfig and the `Pods` targets all
resolve through the same private CocoaPods layer; the arm does not use the RN
arm's pod hooks.

`idev build` routes an `.xcodeproj` or `.xcworkspace` to `idev xcodebuild`.

The xcode arm is separate from the protected RN arm. `idev xcodebuild` refuses
RN and Expo projects; use `idev expo` or `idev rn`, which never route through
the generic `xcodebuild`/`xcbuild`/sweetpad path.

The selection is saved in `$IDEV_HOME/config/flows.json`. SwiftUI uses the base
toolchain and needs no flow.

## NativeScript

```bash
idev setup --flow nativescript
idev nativescript setup --generator
idev nativescript prepare
idev nativescript build --simulator
idev nativescript build --device -c Release
idev nativescript doctor --json
```

`idev nativescript prepare` runs the pinned NativeScript CLI through private
Node and the CocoaPods layer, writes `platforms/ios`, builds the Linux
metadata generator from the `NativeScript/ios` source pin, and applies the
project fixes. `idev nativescript build` prepares, then compiles with the
xcode arm (Swift Build), resolving the runtime's `NativeScript` binary product
from the project's `NativeScript/ios-spm` Swift package.

The metadata generator build needs clang's C++ tooling headers,
`libclang-cpp`, LLVM and libxml2 headers. The private Swift 6.4.2 toolchain
ships `libclang.so` and the clang builtin headers but not the C++ tooling
development files. Set `NATIVESCRIPT_LLVM_ROOT` or place an LLVM tree at
`$IDEV_HOME/shells/nativescript/llvm` to keep the build private; otherwise an
explicit host `clang++` with those files is required. The script names the
missing pieces and never invokes a package manager. `idev nativescript doctor`
reports the generator and its `provenance.txt` compiler.

## Kotlin Multiplatform

Kotlin Multiplatform keeps its runtime, LLVM/libffi and caches under
`$IDEV_HOME/cache/kmp`. A JDK on `PATH` and the project's Gradle wrapper are the
only external prerequisites; idev does not install them and `idev doctor`
reports the JDK it finds. Build and ship the app with
`idev kmp build-app --device` (or `idev build` in the xtool app).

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

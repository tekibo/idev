# Components

`idev` keeps its whole runtime under `$IDEV_HOME`. It does not install system
packages and never runs `sudo`.

## Host floor

The host supplies the kernel, glibc, `/bin/sh` with coreutils, and USB access
for a connected device. `idev system plan` reports what it finds; it is a
diagnostic, not an installer.

## Self-contained runtime

| Component | Purpose |
|---|---|
| `Swift` | Official swift.org toolchain and SourceKit-LSP |
| `Python` | Private interpreter for pymobiledevice3 and the helper scripts |
| `Node` | Official Node runtime, pinned per architecture, for React Native, Expo and the JavaScript shells |
| `Ruby` | Homebrew portable Ruby for the CocoaPods layer |
| `git` | Private git for xtool and Swift packages |
| `OpenSSL` | Private `openssl` and TLS libraries for git and helper scripts |
| `libimobiledevice` | Private `idevice*` clients and libraries for device transport |
| `usbmuxd` | Private usbmuxd binary; the host daemon owns USB and idev never starts one automatically |
| `prebuilt helpers` | `zip`, `unzip`, `rsync`, `make`, `file`, `jq` and the shims the scripts call |
| `Darwin SDK` | Private SDK from `Xcode.xip`; no system Xcode |

The native runtime is a prebuilt musl tree assembled from pinned Alpine
packages. `idev setup --runtime` verifies every package by URL and SHA-256,
extracts it under `$IDEV_HOME/runtime/rootfs`, and writes self-relative wrappers
in `$IDEV_HOME/runtime/bin`. No compiler, package manager, system header, or
host library is used.

`idev setup --xtool` installs the prebuilt xtool archive from the idev release.
The archive must carry the Swift runtime libraries it links; `xtool --version`
must report the `sources.lock` pin. Until the release publishes
`xtool-linux-amd64.tar.gz` and `xtool-linux-arm64.tar.gz`, the manifest records
the component as blocked and setup fails closed with that reason. The source
build remains available to maintainers as `idev setup --xtool --source`; it is
provenance, not the default install path.

Maintainers produce the prebuilt archives with
`scripts/build-xtool-prebuilt <dist> amd64|arm64` on the matching architecture.
The script builds the pinned source with the maintainer Swift toolchain, copies
the Swift runtime libraries next to `xtool`, and writes a single-top-level-dir
archive that the installer can verify.

The native runtime packages keep their upstream licenses and are downloaded
directly from Alpine: git `GPL-2.0-only`, OpenSSL `Apache-2.0`, libimobiledevice
`LGPL-2.1-or-later`, usbmuxd `GPL-2.0-or-later`, zip Info-ZIP, rsync
`GPL-3.0-or-later`, make `GPL-3.0-or-later`, file `BSD-2-Clause`, jq `MIT`.

SwiftPM HTTPS fetches use the private git and OpenSSL. SSH remotes still use the
host `ssh` client; SSH is not part of the host floor and is not installed by
idev.

## Arms

Each arm has its own root, engine and environment. They share apple-tools,
xtool, pymobiledevice3, rcodesign and ipsw. The RN arm is protected:
`idev xcodebuild` refuses RN and Expo projects, and the xcode arm never mutates
the SDK view the RN arm overlays.

The xcode arm installs sweetpad 0.1.29 and its Swift Build runtime from the
pinned release archive, then materializes an SDK view under
`$IDEV_HOME/xcode/sdk-view`. The view symlinks the shared Darwin SDK for content
and materializes only the files the arm must own: `version.plist`, the binary
`SDKSettings.plist` for each SDK, the per-platform `ibtool` fallback, the Swift
bridging headers, and `Developer/usr/bin/{xcodebuild,xcode-select}`. The shared
SDK is never written. `idev setup --xcode` installs the arm; `idev xcodebuild`
and `idev xcbuild` run it. `idev build` routes `.xcodeproj`/`.xcworkspace`
projects to it.

| Arm | Purpose |
|---|---|
| `RN` | idev-owned React Native and Expo engine: PIF, `expo-build-bin`, Expo CLI adapter |
| `xcode` | Generic Xcode and CocoaPods builds: sweetpad on Swift Build, `idev xcodebuild`, `idev xcbuild`, `build-project`, and its own SDK view |
| `xcode-tools` | Carthage, XcodeGen and Tuist |
| `Flutter` | Flutter setup, build, and ship |
| `KMP` | Kotlin Multiplatform framework and app build |
| `dotnet` | .NET for iOS |
| `rust` | Rust iOS apps |
| `games` | Godot editor and iOS export template (on demand) plus the Unity export driver; the Unity editor stays external |
| `shells` | Capacitor, Ionic, Cordova, NativeScript, Godot, Unity |

The Rust arm installs the private rustup bootstrap pinned by URL and SHA-256 for
`x86_64` and `aarch64` in `sources.lock`. `idev rust setup` adds
`aarch64-apple-ios-sim` and `aarch64-apple-ios` under `$IDEV_HOME/rust`; cargo
and rustc never come from the host. Builds use the private Swift clang and the
Darwin SDK's `ld64.lld`.

## Build routing

`idev build` detects the project kind and runs the arm that owns it:

| Detected kind | Signals | Arm |
|---|---|---|
| `xtool-swiftui` | `xtool.yml` | `idev swift build` |
| `expo` | `package.json` with `expo` | `idev expo run:ios` |
| `react-native` | `package.json` with `react-native` | `idev rn build-ios` |
| `flutter` | `pubspec.yaml` | `idev flutter build <dir>` |
| `kmp` | Gradle settings plus a Kotlin Multiplatform module | `idev kmp <dir>` |
| `xcode` | `.xcodeproj` or `.xcworkspace` | `idev xcodebuild build` |
| `dotnet` | `.csproj` with a `net*-ios` target framework | `idev dotnet build` |
| `rust` | `Cargo.toml` (or `src-tauri/Cargo.toml`) with a package name | `idev rust build <dir>` |
| `godot` | `project.godot` | `idev godot build <dir>` |
| `unity` | `ProjectSettings/ProjectVersion.txt` | `idev unity build <dir>` |

An Xcode project builds with the generic xcode arm. Unknown projects fail with
a one-line reason. `idev build --json` reports the kind, arm, and command
without building. React Native and Expo projects never route to the xcode arm;
`idev xcodebuild` refuses them.

## .NET arm

`idev setup --flow dotnet` installs the `payloads/dotnet` scripts under
`$IDEV_HOME/dotnet/payload` and the private SDK under `$IDEV_HOME/dotnet`.
`idev dotnet setup` installs only the component, for hosts that already have
the payload. The SDK, iOS workload, startup hook and Xcode.app stand-in live in
`$IDEV_HOME/dotnet`; the manager link is `$IDEV_HOME/bin/dotnet`. NuGet
packages are cached in `$IDEV_HOME/cache/nuget`.

The SDK is the exact `10.0.404` tarball pinned per architecture. The default
workload is `27.2.10000`, matching iOS 27.2; a different Darwin SDK version
resolves its matching stable manifest from NuGet and verifies NuGet's SHA-512.
`idev dotnet build [--simulator|--device]` delegates to the payload
`build.sh`, which uses NativeAOT through the private SDK. The hook and the
`xcrun` clang mapping use the private Swift clang, never a system compiler.
`idev dotnet doctor` reports the SDK, workload, hook and stand-in.

## Game shells

`idev setup --flow games` (or `idev setup --games`) installs the game-shell
payload under `$IDEV_HOME/games/payload` and the Godot editor at
`$IDEV_HOME/games/godot/<version>`. The Godot editor and the iOS export
template are Godot's own Linux release files, pinned by URL and SHA-256 in
`sources.lock`; `idev godot setup` installs or repairs them on demand. Only
`templates/ios.zip` is extracted from the 1.2 GB template archive, and the
download is removed after extraction. `idev godot export` runs the editor
headless and writes the Xcode project; `idev godot build` then builds it as an
unsigned arm64 device app with `idev xcodebuild` (the Godot 4.7.2 simulator
slice is x86_64 only).

Unity is external and is never downloaded, installed, or licensed by idev.
`idev unity export` drives `UNITY_EDITOR`, or
`~/Unity/Hub/Editor/<version>/Editor/Unity`, in batchmode with the payload's
`IdevBuild.cs`; `fix-project.py` links the editor's Linux IL2CPP and adds the
`libtool` stand-in plus `llvm-nm`. `idev unity doctor` reports the editor and
its iOS Build Support; `idev unity setup` refuses and prints the external
prerequisites.

## Shared components

| Component | Purpose |
|---|---|
| `apple-tools` | SwiftUI, shipping, device-run (LLDB shadow, console, crash symbolication), Darwin tools, SDK-free, simview, machoload, iPad viewer |
| `asc` | App Store Connect identity, capability grants, offline validation and upload |
| `host-manifests` | SwiftPM host-manifest rewrite for direct and transitive dependencies |
| `xtool` | Signing, provisioning, and device install |
| `pymobiledevice3` | Device transport and the iPad viewer, in a venv made by the private Python |
| `rcodesign` | Code signing helper |
| `ipsw` | IPSW downloads and inspection |
| `CocoaPods` | Portable Ruby, pinned gems, `linux.rb`, shims, one Node preload, the private-Python Expo patch and the `pod` wrapper |
| `Agent skill` | Embedded `idev` skill in `$IDEV_HOME/skills/idev` |

## App Store Connect signing

`idev asc identity` enables on the app's bundle ID the capabilities its
`ASC_ENTITLEMENTS_PATH` requests: `PUSH_NOTIFICATIONS`, `APPLE_ID_AUTH` and
`ASSOCIATED_DOMAINS`. It recreates the profile when a grant is new, then signs
with the granted push environment. The local TEST identity grants the same
capabilities, so `idev asc test-identity` and `idev asc validate` exercise
push, Sign in with Apple and Associated Domains offline. A real App Store
identity still needs an Apple account; no ASC call is made by the offline
checks.

## SwiftPM host manifests

`idev host-manifests <package>` answers host tests in `Package.swift` as on a
Mac. A direct dependency is declared by path in place of its URL; a
dependency of a dependency is copied into `.host-manifests/<name>` and
declared by a path override in the root manifest, keeping its binary URLs and
checksums. Refusals roll the package back unchanged.

## Paths

The paths below are relative to `$IDEV_HOME`, which is relocatable. The xtool
shim resolves the root from its own path; Swift, Python, pymobiledevice3 and
native runtime links are relative; the CocoaPods wrapper is self-relative. The
Darwin SDK registration and venv are repaired after a move. Run `idev repair`;
a bind mount is the fallback for a tool with a hardcoded path. See
[`RELOCATION.md`](RELOCATION.md).

- Swift: `$IDEV_HOME/toolchains/swift-6.4.2`
- native runtime: `$IDEV_HOME/runtime` (`rootfs/`, `bin/`, `git-core/`, `runtime.json`)
- Node: `$IDEV_HOME/node`; `node`, `npm` and `npx` live in `$IDEV_HOME/node/bin`
- Python: `$IDEV_HOME/python` (pinned python-build-standalone)
- xtool: `$IDEV_HOME/lib/xtool/<sha>`
- apple-tools: `$IDEV_HOME/apple-tools`
- RN arm: `$IDEV_HOME/react-native`
- xcode arm: `$IDEV_HOME/xcode` (`arm/`, `bin/`, `sweetpad-<version>/`, `current`, `sdk-view/`, `sdk-view.json`)
- xcode-tools: `$IDEV_HOME/xcode-tools`
- Flutter, KMP, dotnet, shells: `$IDEV_HOME/<arm>`
- Rust: `$IDEV_HOME/rust` (`rustup/`, `cargo/`), with `rustup`, `cargo` and `rustc` wrappers in `$IDEV_HOME/bin`
- Game shells: `$IDEV_HOME/games` (`payload/godot`, `payload/unity`, `godot/<version>/`); the Unity editor stays outside the root
- pymobiledevice3: `$IDEV_HOME/pymobile3-venv`
- CocoaPods: `$IDEV_HOME/cocoapods` (`ruby/`, `gems/`, `hooks/`, `shims/`), with the wrapper at `$IDEV_HOME/bin/pod`

The pymobiledevice3 venv is authoritative under the private root. An existing
`$HOME/pymobile3-venv` symlink that resolves into `$IDEV_HOME/pymobile3-venv`
is honoured read-only for older scripts; setup, update and uninstall never
create, rewrite or remove it.
- Agent skill: `$IDEV_HOME/skills/idev`
- Xcode.xip: `$IDEV_HOME/xcode`

## Auth state

xtool owns the Apple ID token at `~/.config/xtool/data/XTLAuthToken`. The
self-contained layout keeps the authoritative copy at `$IDEV_HOME/state/xtool`
and exposes it through `~/.config/xtool`. The pymobiledevice3 pairing records
live at `$IDEV_HOME/state/pymobiledevice3` and are exposed through
`~/.pymobiledevice3` and `$IDEV_HOME/.local/share/pymobiledevice3`. `idev`
never logs in, logs out, rotates or rewrites the token during setup, update,
repair or relocation; it runs `status` only. The first setup or
`idev auth migrate` copies, verifies `idev auth status --json`, swaps, verifies
again, and rolls back on any difference. The backup stays under
`$IDEV_HOME/state/auth-backup` until `idev auth confirm`. If the state target is
missing, idev fails closed with the expected path.

A filesystem without symlinks uses the bind-mount shim. `idev auth migrate
--bind` copies and verifies the state, then prints the host commands; the mount
itself is a host-admin step, never `sudo` from idev. That branch is
host-verified only because the mount needs root.

## Updates

```bash
idev update check
idev update apply --all
idev update apply idev
idev update clean
```

`idev update check` lists every component. `idev update apply <component>`
installs one; `--all` updates outdated components and reconciles the manager.
`idev update clean` removes leftover downloads and build caches. Auth state is
never touched.

## User-supplied

- `Xcode.xip`: downloaded from Apple.
- Apple ID and team: you sign in through xtool.
- Device trust and Developer Mode.
- Tailscale in userspace mode for the iPad viewer; no system daemon or `sudo`.

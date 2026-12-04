# Components

`idev` keeps its whole runtime under `$IDEV_HOME`. It does not install system
packages and never runs `sudo`.

## Host floor

The host supplies the kernel, glibc, `/bin/sh` with coreutils, and USB access
for a connected device. `idev system plan` reports what it finds; it is a
diagnostic, not an installer.

## Host-first selection

`idev setup` probes the host before it installs a component. When an adequate
host tool is present, setup does not download a duplicate private copy:
git, python3, node, ruby, rustc/cargo, dotnet, java, clang, Swift/SourceKit-LSP,
openssl, make, zip, rsync, jq, file, ideviceinfo, usbmuxd, Flutter, Godot and
Unity are all eligible. `idev doctor` reports each `host.<tool>` path/version
and the selected `provider.<component>` (`host` or `private`).

The selected provider is persisted in `$IDEV_HOME/config/providers.json`.
Host-selected binaries are linked into the stable private paths (`node/bin`,
`python/bin`, `cocoapods/ruby/bin`, `rust/cargo/bin`, `dotnet/sdk`), while the
private module, gem and venv trees stay under `$IDEV_HOME`. Host use is
read-only: no package manager, no rustup target or .NET workload mutation, and
no writes outside `$IDEV_HOME`. `idev setup --private` or the global
`idev --private` forces the fully isolated private plan, and an absent or
below-minimum host tool falls back to the pinned private component.

`idev lsp` follows the Swift provider. A compatible host
`swift`/`sourcekit-lsp` is used when setup selected it; otherwise the private
`$IDEV_HOME/bin/sourcekit-lsp` runs. The initialize/workspace-root replay is
unchanged, so editors see the same protocol in both modes.

## Self-contained runtime

| Component | Purpose |
|---|---|
| `Swift` | Official swift.org toolchain, its bundled non-glibc runtime libraries, and SourceKit-LSP |
| `glibc development sysroot` | Pinned Debian `libc6-dev`, `libgcc-14-dev`, `libstdc++-14-dev`, `libsqlite3-dev` and `linux-libc-dev` headers, crt objects and link stubs for host builds |
| `Python` | Host interpreter or private portable fallback; the pymobiledevice3 venv is always private |
| `Node` | Host Node or official nodejs.org fallback, pinned per architecture, for React Native, Expo and the JavaScript shells |
| `Ruby` | Host Ruby with development headers or Homebrew portable Ruby fallback for the CocoaPods layer |
| `git` | Host git or private fallback for xtool and Swift packages |
| `OpenSSL` | Host OpenSSL or private fallback for git and helper scripts |
| `libimobiledevice` | Host clients or private fallback for device transport |
| `usbmuxd` | Host daemon; the private binary is an opt-in fallback and idev never starts one automatically |
| `prebuilt helpers` | `zip`, `unzip`, `rsync`, `make`, `file`, `jq` and the shims the scripts call |
| `Darwin SDK` | Private SDK from `Xcode.xip`; no system Xcode |

The native runtime is a prebuilt musl tree assembled from pinned Alpine
packages. `idev setup --runtime` verifies every package by URL and SHA-256,
extracts it under `$IDEV_HOME/runtime/rootfs`, and writes self-relative wrappers
in `$IDEV_HOME/runtime/bin`. No compiler, package manager, system header, or
host library is used.

The Swift tarball is the official swift.org archive plus a
`swift-compat-<arch>.tar.gz` release component that carries the non-glibc
libraries the toolchain links: ncurses, sqlite3, libcurl, libxml2 and their
transport libraries. `idev setup --swift` installs the compat set into
`$IDEV_HOME/lib/compat`, which is already first on the Swift
`LD_LIBRARY_PATH`. `swift --version` and `swift build` therefore run on a host
with only glibc and coreutils.

The same install fetches `glibc-dev-<arch>.tar.gz`, a pinned Debian
development sysroot with the glibc headers, crt objects and linker stubs, GCC
start files, C++ headers and the sqlite3 header. It extracts to
`$IDEV_HOME/lib/glibc`; `CPATH` and `LIBRARY_PATH` point there for host C/C++
compiles, and `$IDEV_HOME/bin` gets `cc`, `c++` and an `ld` wrapper that
resolves the sysroot's start files before the private `lld`. Native gem
extensions (`bigdecimal`, `nkf`) now build on the clean-host image. SwiftPM's
manifest compiler still probes the conventional `/usr/include` for
`SwiftGlibc`; the verification matrix records that row as `blocked` with the
bind-mount fallback documented in `docs/INSTALL.md`.

`idev setup --xtool` installs the prebuilt xtool archive from the idev release.
The archive carries the Swift runtime and every non-glibc shared library the
binary links, so `xtool --version` reports the `sources.lock` pin on a host with
no compiler or Swift headers. The release publishes `xtool-linux-amd64.tar.gz`
and `xtool-linux-arm64.tar.gz` and records both in `manifest.json` with URL and
SHA-256. The source build remains available to maintainers as
`idev setup --xtool --source`; it is provenance, not the default install path.

Maintainers produce the prebuilt archives with
`scripts/build-xtool-prebuilt <dist> amd64|arm64` on the matching architecture
(or with the cross Swift SDK described in the script). `scripts/build-release`
calls it for both architectures in the release matrix and
`scripts/build-release --assemble` consumes the two CI artifacts. A release is
not valid until both archives are present; `scripts/write-manifest` fails rather
than recording a blocked xtool.

The multi-platform phase adds a separate `x86sim/xtool` build at
`$IDEV_HOME/lib/xtool-mp/<sha>`; `idev setup --multi-platform` builds it from
the pinned source and leaves the base xtool and its shim untouched. `idev sdk
build` uses that binary with the pinned Darwin toolset and OAM runtime archives
to build the SDK from the user's `Xcode.xip`, checks the
`epoch=6,darwinTools=1.2.0-x86sim.1,oam=1.4.1` stamp and the nine platforms,
and only then installs the bundle. `idev xtool` selects this binary for a
non-iOS `--triple` and whenever the registered SDK has the multi-platform
stamp; `idev xtool-mp` forces it for sign and install, while the base pin stays
available on hosts that never install the multi-platform SDK. The toolset
archives carry no license files; `payloads/apple-tools/licenses/` ships the
LLVM, darwin-tools and AssetKit notices. The SDK and `Xcode.xip` are never
redistributed.

The native runtime packages keep their upstream licenses and are downloaded
directly from Alpine: git `GPL-2.0-only`, OpenSSL `Apache-2.0`, libimobiledevice
`LGPL-2.1-or-later`, usbmuxd `GPL-2.0-or-later`, zip Info-ZIP, rsync
`GPL-3.0-or-later`, make `GPL-3.0-or-later`, file `BSD-2-Clause`, jq `MIT`.
The `glibc-dev` sysroot keeps the Debian package notices (glibc
`LGPL-2.1-or-later`, GCC `GPL-3.0-or-later` with the runtime exception,
libstdc++ `GPL-3.0-or-later` with the runtime exception, sqlite3 public
domain); idev extracts the package payloads unchanged.

The release manifest carries the same runtime pins under `runtime.base`,
`runtime.arch` and `runtime.components`. `idev update` treats the runtime as one
component, so a local manifest and the embedded lock install the same tree.

The pymobiledevice3 venv is installed from a hash-locked wheel set, per host
architecture (`requirements-amd64.lock`, `requirements-arm64.lock`), with
`pip install --require-hashes --no-deps`. The lock pins every transitive wheel
for Python 3.12; an unlisted or modified wheel fails closed.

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
projects to it. The same payload ships the packaging tools: `archive`,
`-exportArchive` and `-create-xcframework` go through sweetpad, and
`idev xcframework` uses `tools/xcframework.py`; `idev xcarchive` builds an
archive through the arm when its arguments name a project or workspace. A
CocoaPods workspace built by the shared layer's `pod install` uses this arm.

The `xcode-tools` component is separate under `$IDEV_HOME/xcode-tools`. It
builds Carthage 0.40.0 (with its Linux patches), XcodeGen 2.49.0 and Tuist's
ProjectDescription 4.218.5 from the source commits pinned in `sources.lock`,
using the private Swift toolchain and private git. `idev setup --xcode-tools`
installs the payload and wrappers in `$IDEV_HOME/xcode-tools/bin`; `idev
carthage`, `idev xcodegen` and `idev tuist` call them. Carthage resolves a
Cartfile and builds dependencies with the xcode arm; XcodeGen writes a
`project.yml`; Tuist compiles `Project.swift` against ProjectDescription and
writes the project with XcodeGen. All three then build with `idev xcodebuild`.
A dependency that only publishes a prebuilt binary still needs the network; the
verification matrix records that row separately.

| Arm | Purpose |
|---|---|
| `RN` | idev-owned React Native and Expo engine: PIF, `expo-build-bin`, Expo CLI adapter |
| `xcode` | Generic Xcode and CocoaPods builds: sweetpad on Swift Build, `idev xcodebuild`, `idev xcbuild`, `build-project`, archive/exportArchive and `idev xcframework`, and its own SDK view |
| `xcode-tools` | Carthage, XcodeGen and Tuist |
| `Flutter` | Flutter setup, build, and ship |
| `KMP` | Kotlin Multiplatform framework and app build, with dependency Compose resources |
| `dotnet` | .NET for iOS |
| `rust` | Rust iOS apps |
| `NativeScript` | NativeScript 9: `ns` prepare, the Linux metadata generator, and project fixes on the xcode arm |
| `games` | Godot editor and iOS export template (on demand) plus the Unity export driver; the Unity editor stays external |
| `shells` | Capacitor, Ionic, Cordova |

The shell arm runs the pinned Capacitor and Cordova CLIs on the private Node
runtime. `idev setup --flow shells` installs `payloads/shells` under
`$IDEV_HOME/shells` and runs `npm ci` into the private npm prefix; the payload
lock pins every CLI package by version, registry URL and integrity hash.
`idev capacitor add|sync|build`, `idev ionic add|sync|build` and
`idev cordova add|prepare|build` resolve the project's own CLI under
`node_modules` first, otherwise the private prefix. A missing project CLI
triggers the private `npm ci`; no system Node, npm or npx is used. The shell's
CLI writes `ios/App` (Capacitor) or `platforms/ios` (Cordova), then
`idev build` runs the xcode arm on the generated project. Ionic is a Capacitor
app and uses the same engine; `idev ionic` only adds the Ionic marker check.
Capacitor apps on CocoaPods need the shared CocoaPods layer.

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
| `nativescript` | `package.json` with `@nativescript/core` plus the CLI or `nativescript.config.*` | `idev nativescript build` |
| `flutter` | `pubspec.yaml` | `idev flutter build <dir>` |
| `kmp` | Gradle settings plus a Kotlin Multiplatform module, or an xtool app whose `xtool.env` sets `KMP_GRADLE_ROOT` | `idev kmp <dir>`, `idev kmp build-app` |
| `xcode` | `.xcodeproj` or `.xcworkspace` | `idev xcodebuild build` |
| `dotnet` | `.csproj` with a `net*-ios` target framework | `idev dotnet build` |
| `rust` | `Cargo.toml` (or `src-tauri/Cargo.toml`) with a package name | `idev rust build <dir>` |
| `godot` | `project.godot` | `idev godot build <dir>` |
| `unity` | `ProjectSettings/ProjectVersion.txt` | `idev unity build <dir>` |
| `capacitor` | `package.json` with `@capacitor/ios`, or `@capacitor/core` plus a Capacitor config | `idev capacitor build` |
| `cordova` | `package.json` with `cordova-ios` and `config.xml` | `idev cordova build` |

An Xcode project builds with the generic xcode arm. Unknown projects fail with
a one-line reason. `idev build --json` reports the kind, arm, and command
without building. React Native and Expo projects never route to the xcode arm;
`idev xcodebuild` refuses them.

## Flutter arm

`idev setup --flow flutter` installs the payload under `$IDEV_HOME/flutter` and
the shared CocoaPods layer. `idev flutter setup` builds the Linux-hosted iOS
`gen_snapshot` from the Dart revision of the Flutter SDK on `PATH`; idev does
not bundle Flutter. `idev flutter build` produces an unsigned arm64 device
`Runner.ipa`, packaging the Runner target's Copy Bundle Resources phase, app
extensions, and pod-only plugins. Pod-only plugins build through
`$IDEV_HOME/bin/pod` and the xcode arm's `tools/xcbuild.py` (or the arm's
`xcodebuild` when neither `ninja` nor `samu` is on `PATH`); they never use the
RN arm or a system `pod`. `idev flutter ship` signs and ships the built app.
The arm is device-only: simulator builds are refused.

The post-link rewrite turns a strong load of a named framework into
`LC_LOAD_WEAK_DYLIB` and downgrades its chained-fixups symbol imports, so a
framework newer than the deployment target does not abort dyld at launch.
`idev doctor` reports the payload, the external SDK when present, and the
CocoaPods/xcode dependencies as `private.flutter`.

## Xcode arm packaging

| Command | Output |
|---|---|
| `idev xcodebuild -project App.xcodeproj -scheme App -archivePath dist/App.xcarchive archive` / `idev xcarchive -workspace App.xcworkspace -scheme App -o dist/App.xcarchive` | Xcode-layout archive: `Products/Applications`, `dSYMs`, root `Info.plist` |
| `idev xcodebuild -exportArchive -archivePath A -exportPath D` | sweetpad export; signed output needs an Apple identity/profile |
| `idev xcframework -framework F -output OUT.xcframework` | Xcode-layout `Info.plist`, per-platform slices, headers and dSYMs |

## Kotlin Multiplatform

`idev setup --flow kmp` installs the arm under `$IDEV_HOME/kmp`.
`idev kmp <gradle root>` links the iOS framework from the klibs Gradle builds
on Linux; `idev kmp build-app --device` links it when a Gradle source or a
Compose resource is newer, copies the xcframework into `Frameworks/`, builds
the xtool app through `apple-tools/ship.sh`, and copies the Compose resources
into `compose-resources/` at the root of the `.app`. `idev build` routes a KMP
xtool app to that command and never through the generic xtool build; the RN and
Expo arms keep their own routes.

The Gradle init script uses `<target>AggregateResources` (with
`kotlin-multiplatform-resources/aggregated-resources/<target>`) so the Compose
resources of dependency modules are bundled, falling back to the project's own
`assemble<Target>MainResources` for a plugin without it.

Kotlin/Native, its iOS runtime, LLVM and libffi are downloaded by the arm into
`$IDEV_HOME/cache/kmp` with the private Python; `KONAN_DATA_DIR` stays under the
private root. The JDK on `PATH` and the project's Gradle wrapper are the only
external prerequisites. idev does not install a JDK or Gradle, and `idev
doctor` reports the JDK it finds or the missing prerequisite. `--simulator`
builds the `.app` and installs it only into a booted simulator; with no booted
simulator the artifact is kept and the row is build-only (ship exits 3).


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

## NativeScript arm

`idev setup --flow nativescript` installs the `payloads/shells/nativescript`
scripts under `$IDEV_HOME/shells/nativescript`, the CocoaPods layer (its
`xcodeproj` gem is what the CLI merges xcconfigs with) and the xcode arm.
`idev nativescript prepare` runs the CLI through the `ns` wrapper with private
Node, builds the platform metadata generator into
`$IDEV_HOME/shells/nativescript/metadata-generator-<commit>/bin`, and applies
`fix-project.py`. `idev nativescript build` prepares and compiles the generated
project with the xcode arm.

The metadata generator is built from the pinned `NativeScript/ios` source. It
needs clang's C++ tooling headers, `libclang-cpp`, LLVM and libxml2 headers.
The private Swift 6.4.2 toolchain has `libclang.so` and the clang builtin
headers but not the C++ tooling development files. Set `NATIVESCRIPT_LLVM_ROOT`
or install an LLVM tree at `$IDEV_HOME/shells/nativescript/llvm` to keep it
private; otherwise an explicit host `clang++` with those development files is
the documented external prerequisite. `provenance.txt` records the compiler
used, and `idev nativescript doctor` reports whether the generator is ready.

The app's runtime is the `NativeScript` binary product of the project's
`NativeScript/ios-spm` Swift package version; SwiftPM resolves it during the
build. `ns prepare` writes `platforms/ios`; no system Ruby, Node or Python is
used.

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
| `pymobiledevice3` | Device transport, the Apple TV userspace RemotePairing tunnel, and the iPad viewer, in a venv made by the private Python |
| `rcodesign` | Code signing helper |
| `ipsw` | IPSW downloads and inspection |
| `CocoaPods` | Portable Ruby, pinned gems, `linux.rb`, shims, one Node preload, the private-Python Expo patch and the `pod` wrapper |
| `Agent skill` | Embedded `idev` skill in `$IDEV_HOME/skills/idev` |

## Apple TV tunnel

`idev tvos` builds on the same private pymobiledevice3 venv. The default
transport is the in-process userspace RemotePairing tunnel
(`--remotepairing`): no TUN device, no root and no daemon, so install and
launch each open and close the tunnel around the pymobiledevice3 command they
run.
`--tunnel UDID@HOST:PORT` connects to a tunneld that already exists elsewhere
and bridges device connections through its WebSocket, still without root on
this host. `idev tvos status` and `idev doctor` probe the venv, the
`IDEV_TUNNELD` endpoint (default `127.0.0.1:49151`) and a bonjour browse for
RemotePairing devices; neither starts a tunnel.

The payload carries
`tools/systemd/pymobiledevice3-tunneld.service.in` for the privileged
kernel-TUN exception, but it is a template only. idev never installs, enables,
starts or stops that unit. The pairing record lives with the other auth state
and is never committed or printed. Wireless iOS 26 installs are out of scope.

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
- xcode-tools: `$IDEV_HOME/xcode-tools` (`payload/`, `bin/`, `carthage/`, `xcodegen/`, `tuist/`)
- Flutter, KMP, dotnet, shells: `$IDEV_HOME/<arm>`
- NativeScript: `$IDEV_HOME/shells/nativescript` (`metadata-generator-<commit>/`, `derived-data/`)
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

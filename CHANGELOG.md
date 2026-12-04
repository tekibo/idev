# Changelog

## 1.0.0 — 2026-12-05

- Host-first runtime: `idev setup` probes git, python3, node, ruby,
  rustc/cargo, dotnet, java, clang, openssl, make/zip/rsync/jq/file,
  ideviceinfo/usbmuxd and the external Flutter, Godot and Unity editors. An
  adequate host tool is linked into the stable private path and the private
  installer is skipped; the pinned private component is the fallback.
  `idev doctor` reports `host.<tool>` paths/versions and
  `provider.<component>` (`host` or `private`). `idev setup --private` and the
  global `--private` force the old fully isolated plan. Host use is read-only.
  `idev lsp` uses the private SourceKit-LSP matching the pinned Swift; the LSP
  initialize/root replay protocol is unchanged.
- macOS build surface retained: `idev ship-mac` and macOS targets in the xcode
  arm build, sign and (with credentials) notarize on Linux. macOS
  runtime-only features are out of scope: the Apple simulator runtime and
  `idev simctl-remote` are refused/removed, and `idev ship --simulator`
  builds the simulator app and stops build-only.
- Release: `scripts/build-release` builds `dist/` with both `idev` binaries,
  every payload, both prebuilt xtool archives and `manifest.json`. The release
  workflow builds xtool on a real Swift toolchain per architecture
  (`ubuntu-latest` and `ubuntu-24.04-arm`), then assembles and validates the
  manifest. No tag or GitHub release is published without authorization.
- Prebuilt xtool: `scripts/build-xtool-prebuilt` builds the `sources.lock` pin
  with the pinned Swift toolchain and bundles the Swift runtime plus every
  other non-glibc shared library it links. The archives run on a minimal host
  with no Swift headers, compiler or transport libraries. Both `amd64` and
  `arm64` are produced; the arm64 artifact was built with a cross Swift SDK
  and executed under qemu.
- Release manifest: `manifest.json` publishes `xtool-amd64`/`xtool-arm64` with
  URL and SHA-256 instead of a `blocked` entry, and carries the self-contained
  runtime pins (`runtime.base`, `runtime.arch`, `runtime.components`) next to
  the payload and toolchain components.
- Clean-host gate: `scripts/check-clean-host` installs the release from a local
  HTTP manifest in a minimal Debian container with no sudo, package manager or
  system runtime, then checks auth hashes, `doctor`, `update check` and
  `update apply`. The container/chroot capability is recorded as `blocked`
  with the exact reason when no runner exists.
- Updates: `update check` reports every manifest component including `xcode`,
  and `update apply --all` reconciles the components the root already owns
  before it updates the manager. The runtime version comes from the manifest
  when present.
- pymobiledevice3: the venv installs from a hash-locked, per-architecture set
  of wheels (`requirements-amd64.lock`, `requirements-arm64.lock`) with
  `pip install --require-hashes --no-deps`; transitive wheels are pinned.
- Swift runtime: `swift-compat-<arch>.tar.gz` carries ncurses, sqlite3,
  libcurl, libxml2 and the transport libraries the official Swift toolchain
  links. `idev setup --swift` installs them into `$IDEV_HOME/lib/compat`, so
  `swift --version` works on a host with only glibc and coreutils. A second
  release component, `glibc-dev-<arch>.tar.gz`, carries the pinned Debian glibc
  headers, crt objects and link stubs plus the GCC/C++ and sqlite3 development
  files under `$IDEV_HOME/lib/glibc`; `CPATH`, `LIBRARY_PATH`, `cc`, `c++` and
  the private `ld` wrapper use it, so native gem extensions build on the
  clean-host image. SwiftPM's manifest compiler still probes `/usr/include` for
  `SwiftGlibc`; the `swift-build` clean-host row is recorded as `blocked` with
  that reason and the bind-mount fallback.
- Version: the self-contained base is `1.0.0`.

- Game shells: `idev setup --flow games` installs the Godot export driver and
  the pinned Godot 4.7.2 Linux editor plus its iOS export template under
  `$IDEV_HOME/games` (per-arch URL, SHA-256 and the release SHA-512 in
  `sources.lock`). `idev godot export` writes the iOS Xcode project headless;
  `idev godot build` then builds it unsigned for arm64 devices with
  `idev xcodebuild`. Unity is external: `idev unity export` drives
  `UNITY_EDITOR` in batchmode, applies the Linux IL2CPP/libtool fixes, and
  `idev unity setup` refuses with the external prerequisite. Doctor reports
  both editors; `idev build` routes `project.godot` and Unity projects.
- Multi-platform: the x86sim pin set is recorded in
  `apple_dev.multi_platform` (`xtool 0a2b5d0`, SDK stamp
  `epoch=6,darwinTools=1.2.0-x86sim.1,oam=1.4.1`, Darwin toolset
  `v1.2.0-x86sim.1` at `b15c86a`, AssetKit `ef657de`, OAM runtime `1.4.1`).
  `idev setup --multi-platform` builds the fork xtool beside the base pin;
  `idev sdk build <Xcode.xip> <outdir> --install` downloads the pinned toolset
  and OAM archives, builds the SDK, and refuses a wrong stamp or a missing
  platform before installing. tvOS, watchOS and visionOS device and simulator
  triples build through `idev xtool dev build --triple`; `TRIPLE` reaches the
  ship path and `compile-app-icon.sh` handles `.brandassets` for tvOS. Watch
  apps carry `WKWatchOnly` or the companion keys; arm64_32 links with the
  toolset's chained-fixup `ld64.lld`. The base xtool pin and the RN arm are
  unchanged. watchOS and visionOS stay build and sign only.
- Apple TV install: `idev tvos pair|install|launch|status` installs and
  launches a signed tvOS app over pymobiledevice3's in-process userspace
  RemotePairing tunnel (`--remotepairing`): no TUN device, no root and no
  daemon. `--tunnel UDID@HOST:PORT` uses an existing tunneld, and
  `idev doctor` reports `private.tvos_tunnel` and `private.tvos_device` with
  the expected private paths. The privileged kernel tunneld stays a manual
  exception (payload template only); idev never starts it. A real Apple TV
  install is blocked on hardware and pairing; the fixture proof covers the
  exact command construction. Wireless iOS 26 installs remain out of scope.
- Shell arm: `idev setup --flow shells` installs the locked Capacitor 8.6.3
  and Cordova 13.0.0 CLIs into the private npm prefix at `$IDEV_HOME/shells`.
  `idev capacitor`, `idev ionic` and `idev cordova` run the shell CLI on the
  private Node runtime, write `ios/App` or `platforms/ios`, and build the
  generated project with the xcode arm. `idev build` routes Capacitor, Ionic
  and Cordova projects; `idev doctor` reports the CLIs.
- React Native delivery: `idev rn build-ios --xcarchive [PATH]` packages the
  built `.app` and `*.dSYM` through the apple-tools helper, and `--simulator`
  drives the RN engine's `iphonesimulator` destination. An RN project's
  `idev ship` routes through the same RN path; `idev xcodebuild` refuses RN and
  Expo projects before any build starts. `idev rn build-ios --help` renders the
  focused idev help instead of forwarding to the RN CLI.
- Host floor: `idev system plan` reports Linux, glibc, `/bin/sh` with
  coreutils, and USB access. The package-plan and package-apply flow is
  removed; `idev setup` writes only under `$IDEV_HOME` and stops before writing
  when a floor item is missing.
- Self-contained runtime: every dependency lives under `$IDEV_HOME`; no system
  packages and no `sudo`. The host floor is Linux, glibc, `/bin/sh` with
  coreutils, and USB access.
- Portable runtime: Swift, Python, Node, Ruby, git, OpenSSL, libimobiledevice,
  usbmuxd and the prebuilt helpers. CocoaPods runs on Homebrew portable Ruby
  3.4.6 with a pinned `gems.lock`.
- Native runtime: `idev setup --runtime` installs a prebuilt musl tree from
  pinned Alpine packages under `$IDEV_HOME/runtime`, with private `git`,
  `openssl`, `idevice*`, `usbmuxd`, `zip`, `unzip`, `rsync`, `make`, `file` and
  `jq`. `idev runtime status` reports each component; `idev devices` uses the
  private clients and the host usbmuxd socket. The private usbmuxd is opt-in
  (`idev runtime usbmuxd`) and never starts automatically.
- Prebuilt xtool: `idev setup --xtool` installs the release archive for the
  host architecture and checks `xtool --version` against the pin. The archive is
  blocked in the release manifest until `xtool-linux-{amd64,arm64}.tar.gz` are
  published; the source build remains as `idev setup --xtool --source`.
- Private Node: the official Node 26.14.0 tarball for `x86_64`/`aarch64`
  installs at `$IDEV_HOME/node` and is verified against the pinned official
  `SHASUMS256.txt`. `idev expo`, `idev rn`, Metro and npm scripts use
  `$IDEV_HOME/node/bin/node`; `idev setup --node` and `idev doctor` expose the
  component and its version.
- Private Python: portable CPython 3.12.16 from python-build-standalone installs
  at `$IDEV_HOME/python` and creates the pymobiledevice3 11.58.0 venv. Device
  tools and shared helpers use that venv; `idev setup --python` and
  `idev doctor` expose the component and both versions.
- .NET arm: `idev setup --flow dotnet` installs the ported `dotnet/` payload,
  the exact .NET SDK 10.0.404 tarball pinned per architecture, and the iOS
  workload `27.2.10000` (or the matching NuGet manifest for another Darwin SDK)
  under `$IDEV_HOME/dotnet`. `idev dotnet setup|build|doctor`, `idev build`
  routing for `net*-ios` projects, the NativeAOT build path, and the private
  clang/Python/rcodesign shims are exposed; no system .NET SDK is used.
- Rust arm: `idev rust setup` installs the pinned rustup 1.29.3 bootstrap and
  Rust 1.100.0 with `aarch64-apple-ios` and `aarch64-apple-ios-sim` under
  `$IDEV_HOME/rust`; `idev rust build` produces the `.app` layout with the
  private Python and Swift clang, and `idev build` routes a `Cargo.toml`
  project to it. No system rustup, cargo or rustc is used.
- NativeScript arm: `idev setup --flow nativescript` installs the shell payload,
  the CocoaPods layer (with the `xcodeproj` gem) and the xcode arm;
  `idev nativescript prepare` writes `platforms/ios`, builds the Linux metadata
  generator from the pinned `NativeScript/ios` source and applies the project
  fixes, and `idev nativescript build` compiles it with the xcode arm. The
  metadata generator needs a clang/LLVM development tree and libxml2 headers;
  the private Swift toolchain is tried first, then `NATIVESCRIPT_LLVM_ROOT` or
  `$IDEV_HOME/shells/nativescript/llvm`, then an explicit host `clang++`.
  `idev build` routes a NativeScript `package.json` project to it.
- CocoaPods layer: `idev setup --cocoapods` installs portable Ruby 3.4.6,
  CocoaPods 1.16.2 and the pinned gem set under `$IDEV_HOME/cocoapods`, with
  upstream's `linux.rb`, shims and one Node preload. The Expo autolinking patch
  runs on the private Python and fails with its path when that is absent. No
  system Ruby, `gem`, Bundler or `python3` is used, and `idev doctor` reports
  both versions.
- Xcode arm core: `idev setup --xcode` installs sweetpad 0.1.29 on Swift
  Build, `idev xcodebuild`, `idev xcbuild` and `build-project` under
  `$IDEV_HOME/xcode`, plus the arm's own `sdk-view`. The shared Darwin SDK the
  RN arm overlays is read-only; `version.plist`, binary `SDKSettings.plist` and
  the per-platform `ibtool` are materialized per view. `idev build` routes
  `.xcodeproj` and `.xcworkspace` projects to the arm; RN and Expo are refused.
  `idev doctor` reports the arm, its sweetpad pin and the view source.
- Flutter arm: `idev setup --flow flutter` installs the ported payload and the
  shared CocoaPods layer. `idev flutter setup|build|ship` run on the private
  runtime, Python and CocoaPods; the SDK itself is external and the arm refuses
  with its path when it is absent. Pod-only plugins build through
  `$IDEV_HOME/bin/pod` and the xcode arm, the Runner's Copy Bundle Resources
  phase and app extensions are packaged, and the post-link weak rewrite
  downgrades both load commands and chained-fixups symbol imports. Device-only;
  simulator builds are refused.
- Xcode tools: `idev setup --xcode-tools` builds Carthage 0.40.0 (with its
  Linux patches), XcodeGen 2.49.0 and Tuist's ProjectDescription 4.218.5 from
  the pinned source commits with the private Swift toolchain and git. `idev
  carthage`, `idev xcodegen` and `idev tuist` generate projects that build with
  the xcode arm; `idev doctor` reports each version and `idev next` offers the
  install when a project has a Cartfile, `project.yml`, `Project.swift` or
  `Tuist/`.
- Xcode arm packaging: `idev xcodebuild ... archive` and
  `idev xcodebuild -exportArchive` run through sweetpad's Swift Build archive
  path, `idev xcarchive` builds a project or workspace through the arm while
  keeping the #12 `.app`/dSYM packager, and `idev xcframework` wraps prebuilt
  slices with Xcode's `Info.plist`, per-platform identifiers and dSYMs/headers.
  A CocoaPods workspace built after `idev pod install` uses the shared layer and
  builds its `Pods` targets; a signed export remains credential-gated.
- Device debugging: `idev device-run --lldb` builds a cached LLDB shadow with
  the SDK's Swift resource dir and sets `target.sdk-path`, so Swift `p`, `po`
  and `expression` work; `LLDB_PLAIN=1` keeps the plain toolchain. Console
  streaming and `--symbolicate` run over RSD, `idev ips-symbolicate` exposes
  crash reports as a command, and `idev tailnet-tunnel` exposes the
  RemotePairing helper. The USB default and userspace LLDB need no root;
  `--sudo` and the TUN tunnel are explicit privileged exceptions. RSD and
  tailnet limits are in `docs/DEVICE-RUN.md` and `docs/OVER-TAILNET.md`.
- App Store Connect: `idev asc identity` enables the push, Sign in with Apple
  and Associated Domains capabilities the app requests and recreates the
  profile; the TEST identity grants the same set, so offline validation passes.
  `idev asc stamp-sdk` writes the SDK version into device Mach-O files.
- SwiftPM host manifests: a transitive host-gated package is copied and
  declared by path override, so the package builds as on a Mac.
- Shipping: `idev ship` supports `--upload`, `--device [TEAMID]`,
  `--simulator`, `--xcarchive [PATH]` and `TRIPLE`. `idev xcarchive` writes a
  standard archive with Products, dSYMs and Info.plist. The device path stamps
  the real SDK with `asc.py stamp-sdk`; a simulator build installs only into a
  booted simulator and is otherwise recorded as build-only with the reason.
  `idev ship-mac`, `idev simctl-remote` and the optional `idev tomacco` are
  exposed, and RN/Expo ship through their own engines, never the xtool path.
- Kotlin Multiplatform arm: `<target>AggregateResources` bundles the Compose
  resources of dependency modules, `idev kmp build-app` links the framework,
  ships the xtool app and copies the resources into the `.app`, and `idev build`
  routes a KMP xtool app to it instead of the generic xtool build. Caches and
  `KONAN_DATA_DIR` stay under `$IDEV_HOME/cache/kmp`; downloads use the private
  Python. A JDK on `PATH` and the project's Gradle wrapper are the only external
  prerequisites, reported by `idev doctor`.
- Separate arms: the RN arm keeps idev's PIF and Swift Build engine; the xcode
  arm adds sweetpad Swift Build, `xcodebuild`, `xcbuild`, `build-project`,
  `xcarchive`, `xcframework` and its own SDK view; `idev build` routes Xcode
  projects there; Carthage, XcodeGen and Tuist land in the xcode-tools arm;
  .NET, Rust and the shells get their own arms.
- Relocatable root: the xtool shim resolves `$IDEV_HOME` from its own path;
  Swift, Python, pymobiledevice3 and runtime links are relative; the SwiftPM
  SDK registration and pymobiledevice3 venv are repaired after a move.
  `idev repair` is idempotent, prints the host-admin bind-mount fallback for a
  stale old path without elevating, and fails closed with the expected path when
  an explicit `$IDEV_HOME` is absent. `idev uninstall --purge-auth` is the only
  path that removes auth state; the default preserves it.
- Apple auth state is preserved across setup, update, repair and relocation.
  The token and pairing records move into `$IDEV_HOME/state` behind a
  symlink/bind mount; idev never logs in, logs out or rotates them.
- New commands: `idev build`, `idev xcodebuild`, `idev xcarchive`,
  `idev xcframework`, `idev ship-mac`, `idev ips-symbolicate`,
  `idev simctl-remote`, `idev tailnet-tunnel`, `idev tomacco`.
- Public engineering docs: `CODING_STANDARDS.md`, `GLOSSARY.md`, `docs/adr/`,
  `docs/UPSTREAM.md` and `docs/EXPO-CLI.md`. `docs/internal/` is retired.
- Pins: apple-dev `32ec8dc`, xtool `7cc56c3` for the base, portability pins
  from the x86sim fork set for the multi-platform phase.

## 0.1.0

- First public release.
- `idev next` reports the setup state and the exact next command, with `--json`.
- `idev setup` installs the base toolchain and the optional React Native/Expo,
  Flutter, and KMP flows.
- `idev doctor` groups checks by class, prints `ok`/`WARN`/`FAIL`, and ends with
  the next command.
- `idev agents install|status|uninstall` manages the embedded skill for Claude
  Code and Codex.
- `idev update check` and `idev update apply` use GitHub Releases. `apply --all`
  updates every component, reconciles the manager artifact, and refreshes an
  installed agent skill.
- `idev update clean` shows update downloads and build caches, asks before
  removing them, and keeps the SDK, auth, config, state, xips, and payloads.
- `idev xcode` and `idev sdk` manage `Xcode.xip` and the private Darwin SDK.
- `idev devices`, `idev install-app`, `idev launch-app`, and
  `idev uninstall-app` cover the device loop.
- `idev ipad-screen` mirrors and controls a USB iPad over Tailscale. Tailscale
  is optional; `doctor` checks it only when the viewer is installed.
- `idev lsp` starts SourceKit-LSP in the LSP workspace root without the
  duplicate-toolchain `DEVELOPER_DIR`, fixing editor timeouts in monorepos.
- Pins: apple-dev `d0f4980`, xtool `7cc56c3`, pymobiledevice3 `11.58.0`.

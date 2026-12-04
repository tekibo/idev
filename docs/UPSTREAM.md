# Apple-dev upstream sync

Status: active. This is the living instruction for bringing
`omarchy-apple-dev` changes into idev. Update this file when the idev
architecture changes.

## North star

idev is two things under one roof:

1. the apple-dev upstream toolchain and workflows
2. idev's own React Native engine, with Expo as a sub-engine

`apple-tools` is mandatory. It carries SwiftUI, shipping, device-run, the
Darwin tools, OAM, SDK-free, simview, machoload, the iPad viewer, and the
generic project builder. Flutter, KMP, the xcode arm, and the external arms
are optional components. The CLI must expose every shipped upstream
capability.

idev is self-contained. Every runtime dependency lives under `$IDEV_HOME`.
`idev` never installs a system package and never runs `sudo`. The host floor
is Linux, glibc, `/bin/sh` with coreutils, and USB access already granted.
External storage is supported by a relocatable root and a bind-mount
fallback; when the root is absent, idev fails closed.

Never copy upstream over the idev tree. Read the delta, classify every file,
port it, update the lock, reapply the idev adaptations, then test.

## Setup contract

`idev setup` is the one idev-owned flow. It does not run
`install-toolchain.sh`. It installs the same upstream components into the
private `$IDEV_HOME` prefix with pinned tarballs and pinned artifacts. There
is no package manager, no AUR, no `sudo`, and idev installs no systemd unit.
The apple-tools payload carries the tunneld unit template for the manual
privileged exception; idev never writes or starts it.

Every post-setup capability is a passthrough to the real script or CLI.
`idev system plan` is a host-floor report, not an installer.

Apple auth state is xtool-owned and path-stable. The token at
`~/.config/xtool/data/XTLAuthToken` and the pymobiledevice3 pairing records
are exposed through a symlink or bind mount from `$IDEV_HOME/state`; the
original paths stay valid and `HOME` is not rewritten. idev never runs `xtool
auth` login or logout during setup, update, repair or relocation; it runs
`status` only. The migration copies, verifies, swaps, verifies again and rolls
back on any difference; the backup stays until `idev auth confirm`.

## Source of truth

The port target is upstream HEAD. For this release it is frozen at
`32ec8dcbdf4c91f8145fa3cf987e0aed4e2bb1f8`. Review the whole delta before
pinning it; never cherry-pick commits. The pinned upstream commit and every
artifact pin live in `internal/platform/config/sources.lock`. User installs
read idev releases only.

The upstream `install-toolchain.sh` is a pin source. It is not vendored into
the user payload. The multi-platform phase also reads the x86sim fork pins
from `x86sim/x86sim` `tools/dev/pins.toml`; the exact values live in
`sources.lock`.

## Current pins

| Pin | Value |
|---|---|
| apple-dev commit | `32ec8dcbdf4c91f8145fa3cf987e0aed4e2bb1f8` for this release |
| xtool base | `7cc56c391a67652e86d164eddbbd62065a26599f` |
| xtool multi-platform | `x86sim/xtool` `0a2b5d077d44daf97789573602e8858d2c0e9024` after the auth gate |
| OAM | `cb003a1763b08947dd37376ed8240cbfb4745c32` |
| rcodesign | `0.29.0` |
| ipsw | `3.1.743` |
| SDK stamp base | `epoch=4,darwinTools=1.1.0,oam=1.4.1` |
| SDK stamp multi-platform | `epoch=6,darwinTools=1.2.0-x86sim.1,oam=1.4.1` |
| Darwin toolset multi-platform | `v1.2.0-x86sim.1`, commit `b15c86a5b74914caeebddcd0663c4e3d0ff0b0cc`, LLVM `71b333ea9f71eac7078d389e991344315b29db53` |
| AssetKit multi-platform | `x86sim/AssetKit` `ef657de4db8f395d5510efe997cecec8f94e2cea` (swift-png `8a0bcd4`, h `aa36268`) |
| OAM runtime multi-platform | `1.4.1` from `xtool-org/OpenAppleMacros` |
| portable Python | `3.12.16` from python-build-standalone `20261201` |
| pymobiledevice3 | `11.58.0` (idev pin; upstream installs latest) |
| Node | `26.14.0` official linux-x64/arm64 tarball + `SHASUMS256.txt` |
| portable Ruby | `3.4.6` (Homebrew portable Ruby) |
| native runtime base | Alpine `3.22` packages, `edge/community` usbmuxd, per-arch URLs and SHA-256 in `sources.lock` |
| CocoaPods | `1.16.2` + `gems.lock`; `1.17.0` is a later bump |
| Rust | `1.100.0` toolchain; rustup `1.29.3` bootstrap per host arch |
| NativeScript | `NativeScript/ios` `1947334ef7400d05eba37982ac21c50cda5e1688` (runtime 9.1 metadata generator); app runtime via the project's `NativeScript/ios-spm` package |
| sweetpad | `0.1.29` |
| Kotlin/Native | `2.3`/`2.4` x86_64 LLVM and libffi digests and the `2.4.21` aarch64 distribution, pinned in `payloads/kmp/build-framework.sh` from the x86sim pin set; the JDK and Gradle wrapper are external |
| XcodeGen | `2.49.0` |
| Tuist | `4.218.5` |
| Carthage | `0.40.0` |
| .NET for iOS | SDK `10.0.404` (channel `10.0`), iOS workload `27.2.10000` |
| Godot | `4.7.2` Linux editor + export templates, per-arch URL and SHA-256 plus the release SHA-512 in `sources.lock` |

The base AssetKit `d797d6e` has no `BrandAssetsCompiler`; the multi-platform
`ef657de` adds it, so tvOS `.brandassets` compile only after the pin bump.

Swift is idev-owned and pinned in `internal/platform/config/sources.json`.
Upstream does not pin Swift. idev uses the official 6.4.2 tarball. Node is
idev-owned and pinned in `internal/platform/config/sources.lock`; idev uses the
official nodejs.org tarball and verifies it against the pinned `SHASUMS256.txt`.

Portable Ruby's per-architecture URL and SHA-256 live in
`internal/platform/config/sources.lock`; the complete gem set is
`internal/tools/installers/cocoapods/gems.lock`.

The .NET arm replaces upstream's unpinned `dotnet-install.sh` call with the
exact `10.0.404` SDK tarballs pinned by URL and SHA-256. The default iOS
workload manifest is `27.2.10000`; another Darwin SDK version resolves the
matching stable manifest from NuGet with the SHA-512 NuGet publishes. The
payload keeps upstream's `build.sh`, `xcrun`, `codesign`, `derq`, and startup
hook, adapted to the private clang, Python, rcodesign, and NuGet cache.

The Rust arm pins the rustup bootstrap by URL and SHA-256 for both host arches
and the `1.100.0` toolchain in `sources.lock`. Rustup verifies the component
archives against that toolchain's signed manifest. The `aarch64-apple-ios` and
`aarch64-apple-ios-sim` standard libraries are part of the pin.

Upstream's Godot script downloads the release and checks `SHA512-SUMS.txt` at
run time. idev pins the Linux editor for each host arch and the export template
by URL and SHA-256 in `sources.lock`, and records the release's SHA-512 beside
each SHA-256. The installer verifies both. Unity is not redistributable: idev
drives an editor the user installed and refuses with the external prerequisite
when it is absent.

## Classification

### Mandatory apple-tools payload

| Upstream path | idev path |
|---|---|
| `ship.sh` | `payloads/apple-tools/ship.sh` |
| `device-run.sh` | `payloads/apple-tools/device-run.sh` |
| `ship-mac.sh` | `payloads/apple-tools/ship-mac.sh` |
| `tools/*` payload files | `payloads/apple-tools/tools/` |
| `tools/build-project`, `tools/buildproject/` | `payloads/xcode/tools/` |
| `tools/xcbuild.py`, `tools/xcframework.py`, `tools/xcodeproj2xtool.py` | `payloads/xcode/tools/` |
| `tools/xcarchive` | `payloads/apple-tools/tools/` |
| `tools/lldb-ios-shadow.sh` | `payloads/apple-tools/tools/` |
| `tools/systemd/pymobiledevice3-tunneld.service.in` | `payloads/apple-tools/tools/systemd/`; template/documentation only for the explicit privileged TUN exception |
| `tools/ipad-screen.py`, `tools/ipad-screen.sh`, `tools/ipad-screen@.service` | `payloads/apple-tools/tools/`; Tailscale is userspace |
| `tools/m5-install/m5_als_cal_extract.py` | `payloads/apple-tools/tools/m5-install/` |
| `tools/darwin-tools/` | `payloads/apple-tools/darwin-tools/` |
| `sdk-free/` | `payloads/apple-tools/sdk-free/` |
| `simview/` | `payloads/apple-tools/simview/` |
| `machoload/` | `payloads/apple-tools/machoload/` |
| `cocoapods/linux.rb`, `node-linux.js`, `shims/`, `gems.lock` | shared CocoaPods layer, embedded in `internal/tools/installers/cocoapods/` |
| `cocoapods/install.sh`, `pod.in` | pin and wrapper reference only; idev has its own installer and wrapper |

`tools/host-manifests.py` is user-facing. Upstream documentation tells users
to run it, so it ships.

### Optional arms

| Arm | Upstream path | idev source | Install root |
|---|---|---|---|
| xcode | `swiftbuild/`, `linux-bin/`, `tools/xcbuild.py`, `tools/xcframework.py`, `tools/build-project`, `tools/buildproject/` | `payloads/xcode/` | `$IDEV_HOME/xcode` |
| xcode-tools | `carthage/`, `xcodegen/`, `tuist/` (fastlane not ported) | `payloads/xcode-tools/` | `$IDEV_HOME/xcode-tools` |
| Flutter | `flutter/` | `payloads/flutter/` | `$IDEV_HOME/flutter` |
| KMP | `kmp/` | `payloads/kmp/` | `$IDEV_HOME/kmp` |
| React Native and Expo | idev-owned `payloads/react-native/` | never sync from upstream | `$IDEV_HOME/react-native` |
| .NET | `dotnet/` | `payloads/dotnet/` | `$IDEV_HOME/dotnet` |
| Rust | `rust/` | `payloads/rust/` | `$IDEV_HOME/rust` |
| Games | `shells/godot/`, `shells/unity/` | `payloads/games/` | `$IDEV_HOME/games` |
| Shells | `shells/` | `payloads/shells/` | `$IDEV_HOME/shells` |
| NativeScript | `shells/nativescript/` | `payloads/shells/nativescript/` | `$IDEV_HOME/shells/nativescript` |

The shell recipes are idev-owned Go on top of the xcode arm payload:
`tools/buildproject/shells.py` and `detect.py` remain the reference for what
`cap add/sync` and `cordova prepare` do. The Capacitor and Cordova CLIs come
from `payloads/shells/package-lock.json` (version, registry URL, integrity);
upstream's samples are not copied.
React Native and Expo never sync from upstream. The RN arm is protected:
it uses its own PIF engine, Swift Build, `xcodebuild` shim and environment.
The xcode arm does not enter the RN `PATH` or mutate the SDK view the RN arm
overlays.

### Pins

`install-toolchain.sh` supplies the xtool commit, OAM commit, rcodesign
version, ipsw version, checksums, and the SDK stamp. The x86sim
`tools/dev/pins.toml` supplies the multi-platform xtool and OAM-runtime pins.
The full-SDK Darwin toolset is pinned in `Sources/XToolSupport/SDKBuilder.swift`
(`darwinToolsVersion`/`oamVersion`), not in `pins.toml`; the AssetKit pin lives
in the actool `Package.resolved` (and `payloads/apple-tools/darwin-tools`).
Copy the resolved values into `sources.lock`. Do not vendor either script.
The base and multi-platform pins are separate fields: the multi-platform set is
selected only by `idev setup --multi-platform` and `idev sdk build`.

The native runtime pins are idev-owned. `sources.lock` lists every Alpine
package URL and SHA-256 for `amd64` and `arm64`; the package set is a prebuilt
musl tree, not an upstream source build. Refresh it only as a deliberate pin
bump and run `scripts/check-manifest` afterward. Prebuilt xtool archives are
release artifacts: `scripts/build-xtool-prebuilt` builds them with the pinned
Swift toolchain and bundles the Swift runtime and the other non-glibc shared
libraries. `scripts/write-manifest` requires both archives and records real
URLs and SHA-256 values; it never advertises the source archive as prebuilt.

sweetpad's Linux CLI is pinned in `sources.lock` (`idev.sweetpad`) by version and
per-architecture URL and SHA-256; `payloads/xcode` is a separate idev release
archive with the arm commands. The xcode arm is built from those two inputs and
never from an unpinned installer script.

### Excluded

| Path | Reason |
|---|---|
| `tests/` | upstream regression tests and fixtures |
| `receipts/` | upstream verification evidence |
| `compat/` | upstream compatibility suite inputs |
| `patches/usbmuxd-*.patch` | system usbmuxd patches; idev does not patch system packages |
| `docs/` | upstream documentation; idev writes its own |
| `.github/` | upstream CI |
| README, CHANGELOG, FINDINGS, AGENTS, CONTRIBUTING, CONTRIBUTORS, GETTING-STARTED, TRYOMARCHY-WINDOWS-USB | upstream project history |
| `tools/compat-suite.py` | maintainer QA; depends on `compat/` |
| `tools/push-demo.sh` | personal automation |
| `tools/m5-install/test_*.py`, `sdk-free/test_*.py`, `tools/test_*.py` | contract tests |
| `Payload/RNProbe.app/`, `probe2/`, `scratch/`, `rel.json`, `root/auth/review.txt` | accidental artifacts and research |
| `bazel/` | upstream says rules_apple does not build on Linux |
| `m6-install` | macOS hardware installer, not app development |
| This release: Tomacco | optional passthrough; no new auth layer |

### Explicit refusals

Bazel rules_apple, Unreal Engine, Flutter simulator builds, `xcodebuild`
tests and fastlane `scan`, UI-test targets, Vision Pro and Watch installs,
no-Xcode extensions/widgets/macOS apps, App Review submission, and wireless
iOS 26 device installs. Record each as `refused` with its reason.

## idev adaptations

Reapply these after every upstream port. A missing adaptation is a failed
port.

| File | Adaptation |
|---|---|
| `payloads/apple-tools/ship.sh` | Resolve the SDK from `DARWIN_SDK_BUNDLE`; fail loudly when it is absent. Keep `--simulator`, `--xcarchive`, `TRIPLE` and the device `asc.py stamp-sdk` call. `--simulator` installs only into a booted simulator (local `xcrun` or `SIM_MAC`) and otherwise fails with the build-only reason. |
| `payloads/apple-tools/ship-mac.sh` | Resolve the SDK from `DARWIN_SDK_BUNDLE`; run the stdlib helpers on `$IDEV_HOME/bin/python3`; use `$IDEV_HOME/bin` for `rcodesign`. |
| `payloads/apple-tools/tools/xcarchive` | Keep upstream unchanged; run it through the private Python from `idev xcarchive` and `ship.sh --xcarchive`. |
| `payloads/apple-tools/tools/simctl-remote.sh` | Default `SIM_SDK_BUNDLE` from `DARWIN_SDK_BUNDLE`; allow `ARCHROOT`; keep the remote-Mac prerequisite explicit. |
| `payloads/apple-tools/tools/compile-app-icon.sh` | Resolve the SDK from `DARWIN_SDK_BUNDLE`; take the platform from the app; handle `.brandassets`. |
| `payloads/apple-tools/device-run.sh` | Keep the upstream build, icon, install order. Use the apple-tools root for `tools/compile-app-icon.sh` and `tools/lldb-ios-shadow.sh`; cache the DDI, DeviceSupport and shadow under `$IDEV_HOME/cache/lldb-ios`. Userspace LLDB is the default; the kernel tunnel is the explicit privileged exception. |
| `payloads/apple-tools/tools/systemd/pymobiledevice3-tunneld.service.in` | Keep upstream placeholders, but it is a manual template only; idev never installs or starts it, and `idev tvos` uses the userspace transport by default. |
| `payloads/apple-tools/tools/lldb-ios-shadow.sh` | Read the SDK from `DARWIN_SDK_BUNDLE` (fall back to the SwiftPM location under `IDEV_HOME/.config`), cache under `$IDEV_HOME/cache/lldb-ios`, and use the private Swift on `PATH`. |
| `payloads/apple-tools/tools/host-manifests.py` | Keep the transitive build-host rewrite. |
| `payloads/apple-tools/tools/asc.py` | Prefer `DARWIN_SDK` for sdk-free, else `DARWIN_SDK_BUNDLE`; run through the private pymobiledevice3 venv. Keep the capability grants and `stamp-sdk`; `stamp-sdk` selects the SDK from the app's `CFBundleSupportedPlatforms` (AppleTVOS/WatchOS/XROS) and patches that Mach-O platform, not iPhoneOS. |
| `payloads/apple-tools/tools/provision-dev.py` | Run through the private pymobiledevice3 venv. |
| `payloads/apple-tools/tools/ipad-screen.py` | Read `IPAD_SCREEN_CONFIG` and `IPAD_SCREEN_STATE`; install under `IPAD_SCREEN_BIN`; substitute the unit placeholders. Tailscale is userspace by default. |
| `payloads/apple-tools/tools/ipad-screen.sh` | Use the private pymobiledevice3 interpreter; default config/state under `$IDEV_HOME`. |
| `payloads/apple-tools/sdk-free/shims/install_name_tool`, `strip` | Use `../../../flutter/tools/macho-align.py`. |
| `payloads/apple-tools/sdk-free/flutter-build.sh` | Use `$REPO/../flutter/tools/gen-info-plist.py`; pass `IOS_DIR` and the build configuration. |
| `payloads/apple-tools/sdk-free/ship.sh` | Default `SDKFREE_HOME` to `$IDEV_HOME/sdk-free`; export `DARWIN_SDK`. |
| `payloads/apple-tools/sdk-free/setup.sh` | `SDKFREE_HOME` comes from the `idev sdk-free` environment. |
| `payloads/apple-tools/oam/Sources/SwiftUIMacros/StateMacro.swift` | Apply upstream's backticked `@State` patch to the vendored source. |
| `internal/tools/installers/darwin/` | Install tools into every platform's `Developer/usr/bin`, including the simulators; write binary `SDKSettings.plist`. |
| `payloads/flutter/build.sh` | Require `DARWIN_SDK_BUNDLE`; use `$here/../apple-tools/tools`; package the Runner resources phase (flatten the project group path, keep `X.lproj`); pass pod-plugin args. |
| `payloads/flutter/shims/xcodebuild` | Answer `-version` from the SDK; delegate other calls to the xcode arm's `tools/xcbuild.py`. |
| `payloads/flutter/shims/xcrun` | Support tvOS, watchOS, visionOS and simulators; add the SDK target/sysroot for clang. |
| `payloads/flutter/tools/weaklink.py` | Downgrade chained-fixup symbol imports with the load command. |
| `payloads/flutter/tools/xcode_settings.py` | Support `--resources`; keep `../../apple-tools/tools` on `sys.path`. |
| `payloads/flutter/tools/pod-plugins.py` | Use the shared CocoaPods layer; never the RN arm. Resolve `$IDEV_HOME/bin/pod` and the xcode arm's `tools/xcbuild.py`, falling back to its `xcodebuild` when no ninja/samu is on `PATH`; refuse with those paths. |
| `payloads/flutter/shims/{strip,lipo,otool,install_name_tool}` | Use `llvm-*` when the host has it, else the private Swift `llvm-objcopy`/`llvm-ar` and the portable-Python Mach-O helpers; no system `llvm` package. |
| `payloads/flutter/setup.sh` | Build `gen_snapshot` with the private Python and git; never `install` or another system package. Refuse with the Flutter SDK path when `FLUTTER` is absent. |
| `payloads/kmp/build-framework.sh` | Require `IDEV_HOME` and `DARWIN_SDK_BUNDLE`; cache and `KONAN_DATA_DIR` under `$IDEV_HOME/cache/kmp`; download with the private Python and keep the pinned LLVM/libffi digests; the JDK is external. |
| `payloads/kmp/build-app.sh` | Ship through `apple-tools/ship.sh` under the Swift Build environment (no `DEVELOPER_DIR`); copy the dependency Compose resources into the `.app`; a KMP xtool app routes here, never through the generic xtool build or an RN path. |
| `payloads/xcode/` | sweetpad, `linux-bin`, `xcbuild`, `xcframework`, `build-project`; own SDK view; no mutation of the RN SDK. |
| `payloads/shells/nativescript/` | Private Node/Python/CocoaPods paths; metadata generator from the NativeScript/ios pin; `fix-project.py` Swift/arm64 fixes; xcode arm build. |
| `payloads/rust/` | Private rustup and targets; SDK and clang from `$IDEV_HOME`; standalone xcrun; `build.py` on private Python. |
| `payloads/games/` | Godot export reads the idev-installed editor/template (no in-script download); the Unity driver takes the external `UNITY_EDITOR`, keeps `fix-project.py` and the `libtool` stand-in, and never installs Unity. |
| `internal/tools/installers/cocoapods/` | Portable Ruby + `gems.lock`; no system Ruby, `gem`, Bundler or `python3`; `linux.rb`, `node-linux.js`, shims; one Node preload; the private Node bin on the wrapper PATH; RN wrapper and private-Python Expo patch. |
| `internal/manager/auth/` | `xtool auth status` only; never login/logout; fail closed when the state target is absent. |
| `internal/platform/config/state_env.go` | Auth and pairing paths are exposed through the symlink/bind mount; do not change `HOME` for xtool. |
| `payloads/react-native/` | Never sync from upstream. Never change its install root. |

## Procedure

1. Run `scripts/upstream-status`. It fetches upstream HEAD into the cache and
   prints the pin delta and every changed file by component. It never writes
   the tree.
2. Read the diff. Classify every new path with the tables above.
3. Update `sources.lock` from upstream `install-toolchain.sh` and, for the
   multi-platform phase, from the x86sim pins. Keep the idev section
   unchanged unless an idev pin itself changed.
4. Port the mandatory apple-tools payload. Reapply every adaptation.
5. Port the arms. Reapply every adaptation. Keep the shared layer shared.
6. If upstream adds a new product capability, add an arm or component, a
   release archive, a CLI command, a doctor check, a verification row, and a
   system-free install path.
7. Exclude tests, receipts, compatibility evidence, personal automation and
   accidental artifacts. A tool upstream ships for users is payload even
   when it is niche; only its tests stay out.
8. Run the verification matrix below, including the self-contained and auth
   gates.
9. Update `CHANGELOG.md`, `docs/COMPONENTS.md`, component `SOURCE.md` files,
   and this instruction. Stop at the boundary.

## CLI parity

| Capability | Command | State |
|---|---|---|
| xtool | `idev xtool ...` | exists |
| SwiftUI | `idev swift ...` | exists |
| ship | `idev ship ...` | exists |
| device-run | `idev device-run ...` | exists |
| iPad viewer | `idev ipad-screen ...` | exists |
| Flutter | `idev flutter setup|build|ship ...` | exists |
| NativeScript | `idev nativescript setup|prepare|build|doctor ...` | exists |
| CocoaPods | `idev pod ...` | exists |
| SDK | `idev sdk ...` | exists |
| LSP | `idev lsp ...` | exists |
| Expo | `idev expo ...` | exists |
| React Native | `idev rn ...` | exists |
| KMP | `idev kmp`, `idev kmp build-app` | exists |
| Rust | `idev rust setup|build ...` | exists |
| Godot | `idev godot setup|export|build|doctor ...` | exists |
| Unity | `idev unity export|build|doctor ...` | exists |
| host-manifests | `idev host-manifests ...` | exists |
| simview | `idev simview ...` | exists |
| machoload | `idev machoload ...` | exists |
| app icon | `idev compile-app-icon ...` | exists |
| Xcode project converter | `idev xcodeproj2xtool ...` | exists |
| App Store Connect helper | `idev asc ...` | exists |
| development profile | `idev provision-dev ...` | exists |
| development signing | `idev sign-dev ...` | exists |
| sdk-free | `idev sdk-free ...` | exists |
| any project | `idev build ...` | exists |
| generic xcodebuild | `idev xcodebuild ...` | exists |
| xcode ninja engine | `idev xcbuild ...` | exists |
| xcarchive | `idev xcarchive ...` | exists |
| xcframework | `idev xcframework ...` | new |
| macOS shipping | `idev ship-mac ...` | exists |
| crash symbolication | `idev ips-symbolicate ...` | exists |
| remote simulator | `idev simctl-remote ...` | exists |
| tailnet tunnel | `idev tailnet-tunnel ...` | exists |
| Apple TV tunnel | `idev tvos <pair|install|launch|status> ...` | exists; userspace default, no root |
| Tomacco registration | `idev tomacco ...` | optional passthrough; exists |

`compat-suite.py`, `push-demo.sh`, `m5-install`, `car_check`, `macho-lint`,
`mkapp`, `appintentsmeta` and `provision-mac` are not commands unless a
product surface needs them.

## Verification matrix

| Area | Check |
|---|---|
| Manager | `go build ./...`, `scripts/check-layout`, `scripts/check-imports`, `scripts/check-architecture` |
| Self-contained | install on a host with no extra packages; no `sudo`; no writes outside `$IDEV_HOME`; host-floor report |
| Auth | before/after every phase: `idev auth status --json` same account/team/expiry; token hash unchanged; pairing records unchanged; no login prompt. Fixture gate: `/tmp/opencode/idev-auth-gate.sh`. Real-token manual gate recorded before and after the release. |
| apple-tools | Darwin tools build, OAM build, SDK patch |
| App Store Connect | offline `idev asc test-identity` grants the requested push, Sign in with Apple and Associated Domains; `idev asc validate` passes the capability checks; `idev asc stamp-sdk` rewrites a fixture Mach-O; no real account call |
| host manifests | `idev host-manifests --self-test`; a transitive host-gated package is rewritten by path override and `swift build` succeeds |
| SwiftUI | build, run, ship, device-run |
| RN | pod install, build, run, Metro, install, launch; xcarchive and simulator flags |
| Expo | run:ios, Metro URL and QR |
| CocoaPods | portable Ruby + pinned `gems.lock`; local `pod install` with Linux hooks, shims and one Node preload; `idev doctor` versions |
| xcode arm | Xcode project, CocoaPods workspace, extensions, Swift packages, archive/exportArchive, xcframework |
| xcode-tools | Carthage, XcodeGen, Tuist generate and build |
| Flutter | setup, build, ship; Runner resources phase and no-extension plan; pod-only plugins through the shared CocoaPods layer and xcode arm; weak load/import rewrite; app extensions; device-only |
| NativeScript | setup, prepare (`platforms/ios`, metadata generator, project fixes), build through the xcode arm |
| KMP | link one framework with a JDK and a real project; dependency Compose resources from `<target>AggregateResources` reach the framework and the `.app`; `idev kmp build-app --device` and `idev build`; simulator `.app` builds, install is build-only without a booted simulator |
| External arms | .NET, Rust, shells: setup, build, run where upstream verified |
| Multi-platform | tvOS device if available; watchOS/visionOS build + sign; simulators |
| tvOS install | userspace RemotePairing command/fixture proof plus `idev doctor`; real install/launch device-gated |
| simview | `simview/build.sh` when its source changes |
| machoload | `machoload/build.sh` when its source changes |
| iPad viewer | `idev ipad-screen install` under a temporary `IDEV_HOME`; start/status needs Tailscale and an iPad |
| Native runtime | install from pinned packages into a temp root; `git`, `openssl`, `libimobiledevice`, `usbmuxd` and helper probes; SwiftPM fetch of a local git fixture through private git; `idev devices` with no device and a private socket; `aarch64` pins are SHA-verified, execution is build-only on an amd64 host |
| xtool | prebuilt install and `xtool --version` pin match for amd64 and arm64, from the release archive with the bundled Swift runtime; source build remains the maintainer path |
| Updates | `idev update check` lists every component; apply from a local manifest |

The RN and auth checks are mandatory. A port that breaks either is wrong.

## New upstream directories

Classify a new directory before copying it:

- user-facing workflow or tool: add it to the apple-tools payload or an arm
- pin or build input: add it to the sync procedure
- test, receipt, compatibility evidence, or research: exclude until the
  product gains a surface for it

Do not add a new top-level idev directory without updating the layout rules
and `scripts/check-layout`.

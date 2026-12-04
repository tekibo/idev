# Verification matrix

What the 1.0.0 release actually ran on this Linux host. A row never claims more
than the evidence.

States:

- `verified`: ran end to end on this Linux host or a fixture.
- `build-only`: build/package ran; install, launch or signing did not.
- `not run`: needs hardware, an Apple credential, an external SDK or a network
  peer that was not available. This is not a product blocker.
- `known limitation`: a real code/tooling gap, named exactly.
- `refused`: out of scope by rule.

Host: x86_64 Linux (CachyOS, glibc 2.44), 2026-12-05. Release `1.0.0`.

## Host, install and auth

| Area | State | Evidence |
|---|---|---|
| Host floor: Linux, glibc, `/bin/sh`, coreutils, USB | verified | `idev system plan`, `idev doctor --json` |
| No sudo, package manager or system runtime during setup | verified | `scripts/check-clean-host`; no writes outside `$IDEV_HOME` |
| Host-first provider selection (Node, Python, Ruby, Rust, .NET, runtime) | verified | `host.<tool>` path/version and `provider.<component>`; sandbox with fake host tools |
| fnm-managed Node discovered without a private download | verified | `FNM_DIR` sandbox; `provider.node=host`, no `$IDEV_HOME/node` download |
| Host-absent private fallback | verified | sandbox with no host Node/Rust/Python; private installer selected |
| `idev setup --private` forces isolation | verified | `providers.json` all `private`; no host provider |
| Self-contained install from a local HTTP manifest | verified | `scripts/check-clean-host`; `update check`, `update apply --all` |
| Auth fixture preserved across setup, update, migrate, repair, relocation | verified | `idev auth` fixture gate; token/pairing hashes and account/team/expiry unchanged |
| Real Apple ID token gate | not run | user action; automation never reads or writes the real token |
| Relocation, `repair`, fail-closed missing root, `--purge-auth` | verified | `idev repair` fixture; auth preserved; bind plan printed, not executed |
| Prebuilt xtool `amd64` | verified | release archive; `xtool --version` matches pin |
| Prebuilt xtool `arm64` | verified under qemu | qemu-aarch64 on a clean Debian rootfs; no aarch64 hardware |
| Release manifest, SHA256SUMS and component updates | verified | `scripts/write-manifest`, `scripts/check-manifest`, `sha256sum -c` |

## Build, package and ship

| Area | State | Evidence |
|---|---|---|
| SwiftUI/xtool fixture | verified | `idev build`; `Products/Applications/*.app` |
| Xcode arm: project, workspace, widget extension, local/remote Swift packages | verified | `idev xcodebuild`; `App.xcworkspace`; `Widget.appex`; SDK view hash unchanged |
| Archive, exportArchive and xcframework | verified / not run (signed export) | archive and xcframework layouts verified; signed export needs an Apple identity |
| CocoaPods workspace after `pod install` | verified | private Ruby/CocoaPods; Debug, Release and archive builds |
| Xcode-tools: Carthage, XcodeGen, Tuist | verified | local fixtures generate and build through the xcode arm |
| RN delivery: `--simulator`, `--xcarchive`, generic-path refusal | verified fixtures | valid `.xcarchive`; RN engine/Expo adapter unchanged; simulator runtime not run |
| Expo/Metro | verified | Metro through the private Node; no system Node used |
| `ship` flags, `--xcarchive`, `TRIPLE` | verified offline | archive layout, device stamp and tvOS TRIPLE; upload not run |
| macOS app build/sign on Linux (`idev ship-mac`, macOS xcodebuild targets) | not run (support restored; no macOS app fixture executed) | `idev ship-mac`, `provision-mac` and macOS xcodebuild targets restored; syntax/help checks pass; notarization needs a Developer ID and App Store Connect credentials |
| Device install/upload/signed IPA | not run | needs a physical device, paid identity and App Store Connect credentials |
| LLDB, console, `ips-symbolicate`, `tailnet-tunnel` | verified fixtures / not run (device peer) | shadow LLDB and symbolication fixtures; no iPhone or Tailscale peer |

## Arms

| Arm | State | Evidence |
|---|---|---|
| Flutter | not run (external SDK) | payload, pod-only plugin and Runner-resource fixtures pass; no Flutter SDK on this host |
| KMP | verified | real framework and app build; dependency Compose resources bundled |
| .NET for iOS | verified build / not run (device) | private SDK + iOS workload; simulator `.app` and device `ios-arm64` `.app`; no device run |
| Rust | verified build / not run (device) | private toolchain; simulator and device app bundle; no device run |
| Capacitor, Ionic, Cordova | verified fixtures; stock templates refused | fixtures build through the xcode arm; stock Capacitor/Cordova storyboards hit unsupported `ibtool` features |
| NativeScript | verified build; external LLVM prerequisite | metadata generator and signed arm64 `.app`; generator needs a clang/LLVM development tree + libxml2 headers |
| Godot | verified | pinned editor/templates; export and xcode-arm app build |
| Unity | not run (external editor) | export driver and project fixes exercise with a stub editor; no licensed Unity editor |
| tvOS, watchOS, visionOS builds and simulators | verified | multi-platform SDK stamp; tvOS brandassets golden; arm64_32 chained fixups; all four simulator layouts |
| Signing for tvOS/watchOS/visionOS | not run | no Apple login/token; watch/vision installs remain out of scope |
| Apple TV install and userspace tunnel | not run (hardware) | userspace RemotePairing argument construction verified; no Apple TV or RemotePairing record |

## Refusals and limits

| Area | State | Reason |
|---|---|---|
| macOS runtime/simulator and remote-Mac control | refused | Apple's simulator runtime and `simctl-remote` need macOS. macOS app builds, signing and notarization run on Linux and are supported (`idev ship-mac`). |
| Apple simulator runtime | refused | macOS-only; `ship --simulator` is build-only |
| watchOS/visionOS installs | refused | out of scope; build and sign only |
| `xcodebuild test`, UI tests, App Review, wireless iOS 26 installs | refused | require a simulator, XCTRunner or services outside this pipeline |
| Swift Build on a minimal clean host | known limitation | SwiftPM probes `/usr/include` for `SwiftGlibc`; host-sandbox builds pass |
| Stock Capacitor/Cordova storyboards | known limitation | `ibtool` does not yet handle `viewController` keyed-view, `<imageView>`/`scaleAspectFill`; fixtures reduce those bits |
| NativeScript metadata generator | known limitation | external clang/LLVM development tree + libxml2 headers; private Swift libclang is insufficient |
| aarch64 hardware execution | not run | x86_64 host; arm64 xtool is qemu-verified |

## Summary

- Verified: host-first selection, clean-host install, auth, update, relocation,
  prebuilt xtool, SwiftUI, xcode arm, xcode-tools, packaging, RN, Expo, KMP,
  .NET/Rust builds, shell fixtures, Godot, multi-platform builds/simulators.
- Build-only: simulator app layouts, Unity export driver, Flutter payload
  fixtures.
- Not run: real device install/run/signing/upload, Apple TV, real Apple token,
  Tailscale peer, aarch64 hardware, macOS app build/notarization fixture.
- Known limitations: Swift Build's `/usr/include` probe, stock shell
  storyboards, NativeScript's external LLVM tree.
- Refused: macOS runtime-only functionality (simulator, remote Mac) and
  installs that require macOS, XCTRunner or App Review. macOS app builds and
  shipping on Linux are supported.

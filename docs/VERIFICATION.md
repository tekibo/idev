# Verification matrix

One row per user-facing feature. Each row records the state (`device-verified`,
`build-only` or `refused`), the command that was run, the date, and the evidence.
Upstream receipts and tests are not evidence. The full release matrix grows here
as the arms land.

## Arms

| Feature | State | Command | Evidence |
|---|---|---|---|
| Rust setup: private rustup 1.29.3 + Rust 1.100.0 + `aarch64-apple-ios` / `aarch64-apple-ios-sim` | verified | `idev rust setup` then `idev rust setup --check` | `/tmp/opencode/verify-23/setup.out`, `.../setup2.out`, `.../setup-force.out` (2026-12-04) |
| Rust setup is idempotent and `--force` keeps the payload | verified | `idev rust setup`, `idev rust setup --force` | `.../setup2.out` (`already installed`), `.../setup-force.out`, `.../home/rust/payload/build.py` |
| Rust simulator cargo build and `.app` layout | verified | `idev rust build --simulator <crate>` | `.../build-sim.out`, `.../fixture/target/ios-sim/Hello Rust.app` (`Info.plist`, `PkgInfo`, Mach-O `iossimulator` arm64, `assets/note.txt`) |
| Rust device cargo build and `.app` layout | verified | `idev rust build --device <crate>` | `.../build-device.out`, `.../fixture/target/ios/Hello Rust.app` (Mach-O `ios` arm64) |
| Rust device install/run | build-only | needs a signed app and an iPhone | no device on this host; signing is the next step |
| Rust build refuses without the Darwin SDK | verified | `idev rust build --simulator <crate>` with no `DARWIN_SDK_BUNDLE` | `.../build-nosdk.out`, exit 2 with the expected SDK path |
| Rust build refuses without the private Swift clang | verified | move the private Swift toolchain away, then `idev rust setup --check` | link error names `idev setup --swift`; no system clang fallback |
| Rust build uses no system rustup/cargo/rustc | verified | `PATH=<fake rustc/cargo/rustup>:/usr/bin:/bin idev rust build ...` | `.../fakebin`; both build rows above |
| `idev build` routes a `Cargo.toml` project | verified | `idev build --project <crate>` | `.../build-route.out` |
| Doctor reports the arm and targets | verified | `idev doctor --private --json` | `.../doctor.json`, `private.rust` |
| Rust arm64 host bootstrap | verified pin only | `curl` the pinned `aarch64-unknown-linux-gnu/rustup-init` and compare SHA-256 | `.../rustup-init-arm64`, `9f608c14...` matches `sources.lock`; not executed on an arm64 host |
| .NET SDK install: exact `10.0.404` tarball under `$IDEV_HOME/dotnet` | verified | `idev dotnet setup` with the Darwin SDK 27.2 | `/tmp/opencode/verify-22/setup.out`, `dotnet --version` 10.0.404 |
| .NET iOS workload matches the Darwin SDK | verified | `dotnet workload list` from the private SDK | `/tmp/opencode/verify-22/workload-list.out`: `ios 27.2.10000/10.0.100` |
| .NET simulator build (`net10.0-ios`) | verified | `idev build` on a `net*-ios` UIKit fixture | `/tmp/opencode/verify-22/build-sim.out`, `.../build-sim.out`; `.app` with `_CodeSignature` |
| .NET device build (`net10.0-ios`) | verified | `idev dotnet build --device -c Release` on the fixture | `/tmp/opencode/verify-22/build-device.out`; unsigned `ios-arm64` Mach-O app |
| .NET simulator/device run | build-only | needs a configured simulator or a signed device app | no simulator or iPhone on this host |
| Doctor reports the .NET arm | verified | `idev dotnet doctor --json`, `idev doctor --private --json` | `/tmp/opencode/verify-22/doctor.json`, `private.dotnet` status ok, workload 27.2.10000 |
| `idev setup` exposes the .NET flow and flag | verified | `idev setup --flow dotnet --dry-run`, `idev setup --dotnet --dry-run` | plan shows the `dotnet` payload and component; pins print the SDK URL/SHA-256 |
| .NET build uses no system .NET | verified | no `dotnet` on the host `PATH`; build ran through `$IDEV_HOME/dotnet/sdk/dotnet` | `command -v dotnet` empty; both build rows above |
| .NET build uses the private clang for the hook and xcrun | verified | `libmacshim.so` built by `$IDEV_HOME/toolchains/.../clang`; `xcrun clang` maps to it | `setup.out`, `bin/xcrun` uses `IDEV_CLANG`; no system compiler path |

## Multi-platform

The multi-platform phase rebuilds the SDK, so its rows stand alone from the base
SDK rows. The base xtool pin and the RN arm are unchanged.

| Feature | State | Command | Evidence |
|---|---|---|---|
| Multi-platform pins in the lock | verified | `jq '.apple_dev.multi_platform' internal/platform/config/sources.lock` | `/var/tmp/idev-verify-27/pins.json`: xtool `0a2b5d0`, stamp `epoch=6,darwinTools=1.2.0-x86sim.1,oam=1.4.1`, toolset `v1.2.0-x86sim.1` `b15c86a`, AssetKit `ef657de`, OAM runtime `1.4.1` (2026-12-04) |
| Multi-platform xtool source build beside the base pin | verified | `idev setup --multi-platform` | `/var/tmp/idev-verify-27/setup-multiplatform.log`: built from `x86sim/xtool` `0a2b5d0`; `setup-multiplatform-2.log` says already installed; `idev xtool-mp --version` reports the pin |
| SDK rebuild with the x86sim stamp | verified | `idev sdk build Xcode_27.2.xip /var/tmp/idev-verify-27/sdk --install` | `/var/tmp/idev-verify-27/sdk-build.log`; `darwin-sdk-version.txt` `epoch=6,darwinTools=1.2.0-x86sim.1,oam=1.4.1`; all nine platforms; a fake build with `epoch=4` or without XROS is refused (`sdk-build-stale.log`, `sdk-build-missing-platform.log`) |
| `sdk status --json` parses the stamp and platforms | verified | `idev sdk status --json` | `/var/tmp/idev-verify-27/sdk-status.json`: `current: true`, stamp, nine platforms; a hand-set `epoch=4` flips `current: false` (fixture `/tmp/opencode/verify-27/fake-sdk`) |
| Doctor reports the multi-platform state | verified | `idev doctor --private --json` | `/var/tmp/idev-verify-27/doctor-mp.json`, `private.multi_platform`; a stale stamp or missing actool is a WARN with the rebuild or apple-tools hint |
| tvOS device build | verified | `idev xtool dev build -c release --triple arm64-apple-tvos` | `/var/tmp/idev-verify-27/build-arm64-apple-tvos.log`; `.../evidence/app-arm64-apple-tvos/Info.plist` `CFBundleSupportedPlatforms=[AppleTVOS]`, `UIDeviceFamily=[3]`; Mach-O `LC_BUILD_VERSION platform tvos sdk 27.2` |
| watchOS device build (universal arm64_32 + arm64) | verified | `idev xtool dev build -c release --triple arm64_32-apple-watchos` | `.../evidence/arm64_32-apple-watchos.plist`: `[WatchOS]`, family `[4]`, `WKWatchOnly=true`, no companion keys; `file` shows both slices; `platform watchos` |
| visionOS device build | verified | `idev xtool dev build -c release --triple arm64-apple-xros` | `.../evidence/arm64-apple-xros.plist`: `[XROS]`, family `[7]`; `platform xros sdk 27.2` |
| tvOS simulator build | verified | `idev xtool dev build -c release --triple arm64-apple-tvos-simulator` | `.../evidence/tvos-sim.bin` `platform tvossimulator`; `.../arm64-apple-tvos-simulator.plist` `[AppleTVSimulator]` |
| watchOS simulator build | verified | `... --triple arm64-apple-watchos-simulator` | `.../arm64-apple-watchos-simulator.plist` `[WatchSimulator]`; `platform watchossimulator` |
| visionOS simulator build | verified | `... --triple arm64-apple-xros-simulator` | `.../arm64-apple-xros-simulator.plist` `[XRSimulator]`; `platform xrsimulator` |
| tvOS brand assets (`.brandassets`, App Icon + Top Shelf) | verified | actool golden `--platform appletvos --target-device tv --app-icon Icon` | `/var/tmp/idev-verify-27/brandassets.log`: partial Info.plist and five layered/flattened/radiosity renditions match actool 27.2; car_check passes |
| arm64_32 chained fixups | verified | `tests/watchos-chained-fixups/run.sh` against the SDK toolset | `/var/tmp/idev-verify-27/watchos-fixups.log`: `gap.c` 8 and `pages.c` 520 fixups match Apple's ld64 27106.1 |
| tvOS ship path (`TRIPLE`, icon, stamp) | verified | `TRIPLE=arm64-apple-tvos idev ship --device` | `/var/tmp/idev-verify-27/ship-tvos-device-idev.log`; `idev` puts the multi-platform xtool on `PATH`, `Assets.car` and `CFBundleIcons` are written through `compile-app-icon.sh` (`appletvos`, `--target-device tv`), and `asc.py stamp-sdk` writes tvOS SDK 27.2, not iPhoneOS |
| Darwin tools in every platform | verified | `idev setup --apple-tools` | `/var/tmp/idev-verify-27/apple-tools.log`; `actool` is executable in all nine `Developer/usr/bin` directories; `doctor-mp-after.json` has `private.apple_tools` and `private.multi_platform` both `ok` |
| tvOS app sign | blocked | `idev xtool-mp sign <tvOS.app>` | `.../sign-arm64-apple-tvos.log`: `sign requires logging in with xtool auth`; signed out, and a tvOS development profile also needs a registered Apple TV UDID |
| watchOS and visionOS sign | blocked | `idev xtool-mp sign <watchOS.app>`, `<visionOS.app>` | `.../sign-arm64_32-apple-watchos.log`, `.../sign-arm64-apple-xros.log`: not signed in; idev never logs in |
| watch companion keys (build side) | build-only | `idev xtool dev build -c release --triple arm64_32-apple-watchos` with a companion `Info.plist` | `.../build-watch-companion.log`: `WKCompanionAppBundleIdentifier` kept, `WKRunsIndependentlyOfCompanionApp=true`, no `WKWatchOnly`; the signed bundle is blocked by auth |
| watch-only keys | verified | `idev xtool dev build -c release --triple arm64_32-apple-watchos` without a companion | `WKWatchOnly=true`, no `WKRunsIndependentlyOfCompanionApp`, `WKApplication=true` (`.../evidence/arm64_32-apple-watchos.plist`) |
| tvOS install and launch | blocked | needs a paired Apple TV, Developer Mode and a root `pymobiledevice3` tunnel | no Apple USB device and no UDID on this host; idev never starts a privileged `tunneld` (#28 owns the userspace tunnel) |
| visionOS device install | refused | out of scope | spec and upstream: visionOS is build and sign only |
| Auth gate around the pin/SDK change | verified (signed out) | `idev auth status --json` before and after | `/var/tmp/idev-verify-27/auth-before-json.txt` and `auth-after-json.txt` are identical (`signed_in: false`, `Logged out`); the real `~/.config/xtool` is a symlink to another sandbox (`/tmp/opencode/verify-26/home/state/xtool`) with no token and is unchanged; no login/logout |
| RN arm and base xtool pin unchanged | verified | `git diff 56116ee -- payloads/react-native` | `/var/tmp/idev-verify-27/diff-base.txt`: no RN change; `apple_dev.xtool_sha` stays `7cc56c3` and `sdk_stamp` stays `epoch=4`; the multi-platform set lives under `apple_dev.multi_platform` |

# Verification matrix

One row per user-facing feature. Each row records the state (`device-verified`,
`build-only` or `refused`), the command that was run, the date, and the evidence.
Upstream receipts and tests are not evidence. The full release matrix grows here
as the arms land.

## Release 1.0.0

| Feature | State | Command | Evidence |
|---|---|---|---|
| Prebuilt xtool `amd64` runs on a minimal host | verified | `scripts/build-xtool-prebuilt dist amd64`; then `xtool --version` in `debian:stable-slim` with no packages added | `/var/tmp/idev-release/dist/xtool-linux-amd64.tar.gz`, `/tmp/opencode/release11/xtool-amd64-clean.log` (2026-12-05) |
| Prebuilt xtool `arm64` runs on a minimal host | verified under qemu | cross Swift SDK build; `qemu-aarch64-static -L <clean arm64 Debian rootfs> xtool --version` | `/var/tmp/idev-release/dist/xtool-linux-arm64.tar.gz`, `/tmp/opencode/release11/xtool-arm64-qemu.log`; no arm64 hardware on this host |
| Manifest publishes real xtool components and the runtime | verified | `scripts/write-manifest`, `scripts/check-manifest dist` | `/var/tmp/idev-release/dist/manifest.json`: `xtool-amd64`, `xtool-arm64`, `runtime.base=alpine-3.22`, 37 pinned packages per arch; `/tmp/opencode/release11/check-manifest.log` |
| Swift runtime on a minimal host | verified | `swift --version` with `swift-compat-amd64` on `debian:stable-slim` | `/tmp/opencode/release11/swift-clean.log`; compat carries ncurses, sqlite3, libcurl, libxml2, libatomic |
| Swift C link on a minimal host | blocked | a full `swiftc hello.swift` in `debian:stable-slim` | glibc development headers and crt objects are absent; the host floor supplies the glibc runtime only. The host sandbox builds SwiftUI/RN with its libc-dev. |
| Install from a local HTTP manifest | verified | `IDEV_SOURCES=http://127.0.0.1:18888/manifest.json idev setup --base` | `/tmp/opencode/release11/base2.log`; `xtool 7cc56c3`, Swift 6.4.2, runtime `alpine-3.22`, portable Python/Node/rcodesign/ipsw installed into a fresh root |
| `update check` covers every manifest component | verified | `idev update check --json` | `/tmp/opencode/release11/update-final.json`; includes `xcode`, `runtime`, `xtool`, `swift-build` (2026-12-05) |
| `update apply` from the local manifest | verified | `idev update apply apple-tools`, `idev update apply xtool`, `idev update apply --all` | `/tmp/opencode/release11/update-apply-final.log`; `update apply --all` reconciles installed components and the manager |
| Auth fixture unchanged across migrate/update | verified | `idev auth migrate`, `idev update apply xtool`, `idev auth status --json` | `/tmp/opencode/release11/auth-before.txt`, `auth-after.txt` (identical), `auth-after.json` (2026-12-05) |
| SwiftUI fixture builds | verified | `idev build` on the `xtool.yml` + SwiftPM fixture | `/tmp/opencode/release11/swiftui-final.log`, `fixtures/swiftui/xtool/Hello.app` with the Darwin SDK 27.2 bundle |
| CocoaPods local pod fixture | verified | `idev pod install` on a local path pod | `/tmp/opencode/release11/cocoapods2.log`; `Podfile.lock` and `Pods/` written, CocoaPods 1.16.2 on portable Ruby 3.4.6 |
| RN delivery fixture | verified synthetic CLI | `idev rn build-ios --xcarchive` with a fixture React Native CLI | `/tmp/opencode/release11/rn2.log`; `ios/build/Fixture.xcarchive/Info.plist` and `dSYMs/` written |
| Real RN app compile | build-only | needs a real React Native project and Xcode SDK; the fixture proves the delivery path | no real RN `node_modules` on this host; the protected arm was not modified |
| aarch64 real-hardware execution | build-only | needs an aarch64 Linux host | x86_64 host; the arm64 xtool was qemu-verified |
| Clean-host container gate | verified with one blocked flow | `scripts/check-clean-host dist` with a local HTTP manifest and the download cache | `/tmp/opencode/release11/clean-host4.log`: base install, xtool, auth hashes, doctor host/auth, `update apply --all`, xtool and runtime apply passed; the reactnative flow is `blocked` because the minimal image has no glibc development headers/crt for native gems and Swift Build |
| SwiftUI fixture in the clean container | blocked | `idev build` in the fixture | the same missing libc headers/crt; the fixture built on the host sandbox (`/tmp/opencode/release11/swiftui-final.log`) with the release artifacts and the Darwin SDK |
| CocoaPods fixture in the clean container | blocked | `idev pod install` | native `bigdecimal` needs `cc` and libc headers (`/tmp/opencode/release11/clean-host4.log`); the fixture passed on the host sandbox (`cocoapods2.log`) |
| RN fixture in the clean container | blocked | `idev rn build-ios --xcarchive` | the RN flow did not complete in the minimal image; the delivery fixture passed on the host sandbox (`rn2.log`) |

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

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
| Xcode-tools install: Carthage 0.40.0, XcodeGen 2.49.0, Tuist 4.218.5 built from pinned commits | verified | `idev setup --xcode-tools` in a temporary `IDEV_HOME` | `/tmp/opencode/verify-19/setup.out`, `.../setup-tuist.log` (exit 0), `.../setup2.out` (idempotent), wrappers in `.../home/xcode-tools/bin` |
| XcodeGen-generated project builds with the xcode arm | verified | `idev xcodegen generate`, then `idev xcodebuild -project GenApp.xcodeproj -scheme GenApp -destination 'generic/platform=iOS Simulator' build` | `/tmp/opencode/verify-19/xcodegen.log`, `.../fixtures/xcodegen/dd/Build/Products/Debug-iphonesimulator/GenApp.app` |
| Tuist-generated project builds with the xcode arm | verified | `idev tuist generate`, then `idev xcodebuild -workspace TuistApp.xcworkspace -scheme TuistApp -destination 'generic/platform=iOS Simulator' build` | `/tmp/opencode/verify-19/tuist.log`, `.../fixtures/tuist/TuistApp.xcworkspace`, `.../fixtures/tuist/dd/Build/Products/Debug-iphonesimulator/TuistApp.app` |
| Carthage bootstrap resolves a dependency and builds it with the xcode arm | verified | `idev carthage bootstrap --use-xcframeworks --platform iOS`, then the app's `idev xcodebuild` | `/tmp/opencode/verify-19/carthage.log`, `Cartfile.resolved`, `Carthage/Build/FixtureKit.xcframework` (device + simulator), built `CarthageApp.app` with the embedded framework |
| Carthage prebuilt-binary dependency | network-gated | `idev carthage bootstrap` on a Cartfile whose dependency only publishes a prebuilt xcframework | needs the dependency's GitHub release asset; the local git fixture proves resolution and the arm build without it |
| `idev setup` exposes the xcode-tools flag and `idev next` offers it | verified | `idev setup --xcode-tools --dry-run`, `idev next --json` on each fixture | `/tmp/opencode/verify-19/dry-run.out`, `.../next-xcodegen.json`, `.../next-tuist.json`, `.../next-carthage.json`, `.../next-missing.json` |
| Doctor reports each xcode tool | verified | `idev doctor --private --json` | `/tmp/opencode/verify-19/doctor.json`, `private.carthage`, `private.xcodegen`, `private.tuist` status ok |
| A payload script outside the lock pin is refused before a build | verified | change `VERSION` in the extracted `carthage/install.sh`, drop its stamp, rerun setup | `/tmp/opencode/verify-19/setup-pin-refusal.out` (exit 1: does not pin `VERSION=0.40.0`); restored and reran in `setup-restore.out` |
| Release archive, manifest and `check-manifest` include xcode-tools | verified | `scripts/build-release /tmp/opencode/verify-19/release` | `/tmp/opencode/verify-19/build-release.log` (exit 0), `release/xcode-tools-0.1.0.tar.gz`, `release/manifest.json` component `xcode-tools` |
| xcode-tools use no system Swift/Python/git | verified | the setup and fixture commands above; `idev carthage version` etc. with `PATH=/usr/bin:/bin` | `/tmp/opencode/verify-19/versions.out`; `setup.out` shows private Swift; the source clones run through `$IDEV_HOME/runtime/bin/git` |

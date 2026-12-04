# Verification matrix

One row per user-facing feature. Each row records the state (`device-verified`,
`build-only`, `credential-gated` or `refused`), the command that was run, the
date, and the evidence. Upstream receipts and tests are not evidence. The full
release matrix grows here as the arms land.

`credential-gated` means the code path is implemented and the failure is the
documented missing Apple identity/provisioning profile, not the arm; the row
records the exact gate and the unsigned command that ran before it.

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
| Xcode arm `archive` and `idev xcarchive` project mode | verified | `idev xcodebuild ... archive`, `idev xcarchive -project Template.xcodeproj -scheme Template -o ...` | `/tmp/opencode/verify-18/xcode-archive.log`, `.../archive/xcarchive.log`, `.../archive-layout.txt`; `Products/Applications/Template.app`, `dSYMs/Template.app.dSYM`, root `Info.plist` (`ArchiveVersion`, `CreationDate`, `Name`, `SchemeName`, `ApplicationProperties`) |
| Xcode arm `-exportArchive` | credential-gated | `idev xcodebuild -exportArchive -archivePath ... -exportPath ...`; ad-hoc archive built, self-signed identity reaches the profile lookup | `/tmp/opencode/verify-18/export-refused.log`: unsigned archive needs `SWEETPAD_CODE_SIGN_P12`/`SWEETPAD_PROVISIONING_PROFILES`; signed IPA/package needs an Apple identity and profile |
| `idev xcarchive` keeps the #12 `.app`/dSYM packager | verified | `idev xcarchive build/App.app --dsym dsym -o ...` | `/tmp/opencode/verify-18/legacy-pack.log`, `.../legacy-pack/App2.xcarchive`; xtool/RN packager path unchanged |
| `idev xcframework` framework slices and dSYMs | verified | `idev xcframework -framework ios/App.framework -debug-symbols ... -framework ios-fat/App.framework -output ...` | `/tmp/opencode/verify-18/xcframework-layout.txt`, `.../fixtures/xcframework/Cli.xcframework`; `Info.plist` (`XCFrameworkFormatVersion` 1.0, `CFBundlePackageType` XFWK), `ios-arm64`, `ios-arm64_x86_64-simulator`, per-framework `Info.plist`, `dSYMs/` |
| `idev xcframework` libraries, headers and architecture/platform detection | verified | `idev xcframework -library libApp-ios.a -headers headers -library libApp-sim.a -headers headers -output ...` | `.../xcframework-layout.txt`, `.../CliLib.xcframework`; `HeadersPath`, `SupportedArchitectures`, arm64/x86_64 simulator slice; no `llvm-lipo`/`llvm-otool` needed |
| CocoaPods workspace after a real `pod install` | verified | `idev setup --cocoapods`, `idev pod install`, `idev xcodebuild -workspace Template.xcworkspace -scheme Template build` (Debug + Release simulator/device) | `/tmp/opencode/verify-18/cocoapods-setup.log`, `.../pod-install.log`, `.../pods-build-debug.log`, `.../pods-release-{sim,device}.log`, `.../cocoapods-layout.txt`; `Podfile.lock`, `Pods/Manifest.lock`, schemes `LocalKit`/`Pods-Template`/`Template`, Pods xcconfig, `LocalKit.framework` compile/link/embed |
| CocoaPods workspace archive | verified | `idev xcarchive -workspace Template.xcworkspace -scheme Template -derivedDataPath ... -o ...` | `/tmp/opencode/verify-18/pods-archive.log`, `.../pods-archive/Template.xcarchive`; app archive with LocalKit embedded and `LocalKit.framework.dSYM` |
| Doctor reports the packaging tools | verified | `idev doctor --private --json` | `/tmp/opencode/verify-18/doctor.json`, `private.xcode_packaging` ok with the arm `xcodebuild` and `tools/xcframework.py` paths |
| RN arm unaffected | verified | `idev xcodebuild -project ios/Rn.xcodeproj -list`; `git diff -- payloads/react-native` | `/tmp/opencode/verify-18/rn-refusal.out` exit 2 with the RN-arm message; no RN payload change |

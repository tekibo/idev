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
| Xcode arm `archive` and `idev xcarchive` project mode | verified | `idev xcodebuild ... archive`, `idev xcarchive -project Template.xcodeproj -scheme Template -o ...` | `/tmp/opencode/verify-18/xcode-archive.log`, `.../archive/xcarchive.log`, `.../archive-layout.txt`; `Products/Applications/Template.app`, `dSYMs/Template.app.dSYM`, root `Info.plist` (`ArchiveVersion`, `CreationDate`, `Name`, `SchemeName`, `ApplicationProperties`) |
| Xcode arm `-exportArchive` | credential-gated | `idev xcodebuild -exportArchive -archivePath ... -exportPath ...`; ad-hoc archive built, self-signed identity reaches the profile lookup | `/tmp/opencode/verify-18/export-refused.log`: unsigned archive needs `SWEETPAD_CODE_SIGN_P12`/`SWEETPAD_PROVISIONING_PROFILES`; signed IPA/package needs an Apple identity and profile |
| `idev xcarchive` keeps the #12 `.app`/dSYM packager | verified | `idev xcarchive build/App.app --dsym dsym -o ...` | `/tmp/opencode/verify-18/legacy-pack.log`, `.../legacy-pack/App2.xcarchive`; xtool/RN packager path unchanged |
| `idev xcframework` framework slices and dSYMs | verified | `idev xcframework -framework ios/App.framework -debug-symbols ... -framework ios-fat/App.framework -output ...` | `/tmp/opencode/verify-18/xcframework-layout.txt`, `.../fixtures/xcframework/Cli.xcframework`; `Info.plist` (`XCFrameworkFormatVersion` 1.0, `CFBundlePackageType` XFWK), `ios-arm64`, `ios-arm64_x86_64-simulator`, per-framework `Info.plist`, `dSYMs/` |
| `idev xcframework` libraries, headers and architecture/platform detection | verified | `idev xcframework -library libApp-ios.a -headers headers -library libApp-sim.a -headers headers -output ...` | `.../xcframework-layout.txt`, `.../CliLib.xcframework`; `HeadersPath`, `SupportedArchitectures`, arm64/x86_64 simulator slice; no `llvm-lipo`/`llvm-otool` needed |
| CocoaPods workspace after a real `pod install` | verified | `idev setup --cocoapods`, `idev pod install`, `idev xcodebuild -workspace Template.xcworkspace -scheme Template build` (Debug + Release simulator/device) | `/tmp/opencode/verify-18/cocoapods-setup.log`, `.../pod-install.log`, `.../pods-build-debug.log`, `.../pods-release-{sim,device}.log`, `.../cocoapods-layout.txt`; `Podfile.lock`, `Pods/Manifest.lock`, schemes `LocalKit`/`Pods-Template`/`Template`, Pods xcconfig, `LocalKit.framework` compile/link/embed |
| CocoaPods workspace archive | verified | `idev xcarchive -workspace Template.xcworkspace -scheme Template -derivedDataPath ... -o ...` | `/tmp/opencode/verify-18/pods-archive.log`, `.../pods-archive/Template.xcarchive`; app archive with LocalKit embedded and `LocalKit.framework.dSYM` |
| Doctor reports the packaging tools | verified | `idev doctor --private --json` | `/tmp/opencode/verify-18/doctor.json`, `private.xcode_packaging` ok with the arm `xcodebuild` and `tools/xcframework.py` paths |
| RN arm unaffected | verified | `idev xcodebuild -project ios/Rn.xcodeproj -list`; `git diff -- payloads/react-native` | `/tmp/opencode/verify-18/rn-refusal.out` exit 2 with the RN-arm message; no RN payload change |
| KMP install plan includes the arm, private Python and apple-tools | verified | `idev setup --flow kmp --dry-run` | `.../verify-21/install-plan.out` (`Payloads: apple-tools, kmp`) (2026-12-04) |
| KMP device framework link and xcframework | verified | `idev kmp <gradle root> --module :app --target ios_arm64 --dynamic --xcframework` | `.../verify-21/framework-device.out`, `app/build/omarchy-kmp/ios_arm64/Shared.framework` (Mach-O arm64, iPhoneOS 27.2) (2026-12-04) |
| KMP simulator framework link and xcframework | verified | same with `--target ios_simulator_arm64` | `.../verify-21/framework-sim.out`, slice `ios-arm64-simulator` (2026-12-04) |
| KMP dependency Compose resources reach the framework and the app | verified | `<target>AggregateResources` through `idev kmp build-app` | `.../verify-21/aggregate.out` (aggregate has `probe.app.resources` and `probe.shared.resources`), `app-device.out`, `app-tree.txt` (`dep-marker.txt` in both) (2026-12-04) |
| KMP init fallback for a plugin without `AggregateResources` | verified | `assemble<Target>MainResources` fixture | `.../verify-21/fallback.out` (RESOURCES points at `assembledResources/iosSimulatorArm64Main`) (2026-12-04) |
| KMP device app build through `idev build` | verified | `idev build --project <iosApp>` | `.../verify-21/app-device.out`, `app-tree.txt` (`App` Mach-O arm64, embedded `Shared.framework`, both resource sets) (2026-12-04) |
| KMP app build through `idev kmp build-app --device` | verified | `idev kmp build-app --device <iosApp>` | same `app-device.out` path; `ship.sh --device` exits 0 after `device app ready` (2026-12-04) |
| KMP simulator `.app` build with no booted simulator | build-only | `idev kmp build-app --simulator <iosApp>` | `.../verify-21/app-sim.out`: `.app` built, resources copied, ship exits 3 (no booted simulator) (2026-12-04) |
| `idev build` routes a KMP xtool app to `build-app`, not the generic build | verified | `idev build --json --project <iosApp>` | `.../verify-21/build-route-app.json` (`idev kmp build-app --device`), `build-route-root.json`, `build-route-rn.json` (RN stays `idev rn build-ios`) |
| KMP doctor reports the external JDK or its absence | verified | `idev doctor --private --json` with and without `java` | `.../verify-21/doctor.json` (`JDK 17.0.21.1`), `doctor-nojava.json`, `next-nojava.json` (`kmp_toolchain` step) (2026-12-04) |
| KMP build refuses without the JDK or the Darwin SDK | verified | `build-framework.sh` with `PATH` without `java`, then without `DARWIN_SDK_BUNDLE` | `.../verify-21/nojava.out` (exit 1), `nosdk.out` (exit 2) (2026-12-04) |
| KMP downloads use the private Python and the pinned digests | verified | `kmp_download` of the pinned libffi archive | `.../verify-21/python-download.out` (`9d817bb...` matches the pin), no `curl` invocation (2026-12-04) |
| KMP LLVM/libffi and aarch64 pins match the x86sim pin set | verified | compare `payloads/kmp/build-framework.sh` with `x86sim-pins.toml` | `.../verify-21/pins-compare.out` (`PINS-MATCH`) (2026-12-04) |
| KMP aarch64 host link | build-only | pinned distribution and digests only; host is x86_64 | `.../verify-21/pins-compare.out`; no aarch64 host in this checkout (2026-12-04) |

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
| NativeScript payload setup through the release manifest | verified | `idev nativescript setup` against a local release manifest | `/tmp/opencode/verify-25/setup.out`, `fresh-setup.out`, `/var/tmp/idev-ns-fresh/setup2.out`, `generator.out` from `/var/tmp/idev-ns-dist/manifest.json`; payload at `$IDEV_HOME/shells/nativescript`, component recorded |
| CocoaPods layer provides the `xcodeproj` gem | verified | `idev setup --cocoapods`, `idev pod --version`, gem tree inspection | `/tmp/opencode/verify-25/home/cocoapods/gems/specifications/xcodeproj-1.28.1.gemspec`; `pod --version` 1.16.2 on private Ruby 3.4.6 |
| NativeScript metadata generator from the pinned source | verified | `build-metadata-generator.sh`, `--check` | `/tmp/opencode/verify-25/generator.out`, `.../home/shells/nativescript/metadata-generator-1947334ef740/provenance.txt` (NativeScript/ios `1947334e`, clang 23.1.5); 1.1 MB `objc-metadata-generator` |
| `ns prepare ios` writes `platforms/ios` with the generator and project fixes | verified | `idev nativescript prepare` on the `nscreated` fixture | `/tmp/opencode/verify-25/prepare2.log`; 13 file references typed, `internal/metadata-generator-x86_64/bin` linked, no `explicitFileType = undefined` |
| `fix-project.py` offline project fix | verified | `fix-project.py` on a synthetic pbxproj | `/tmp/opencode/verify-25/fixproj/ios/Test.xcodeproj/project.pbxproj`: 3 references typed, x86_64 excluded from simulator |
| NativeScript fixture builds through `idev` and the xcode arm | verified | `idev nativescript build --simulator` from no `platforms/ios` | `/tmp/opencode/verify-25/build-final3.log`; `.../derived-data/Build/Products/Debug-iphonesimulator/nscreated.app/nscreated` is Mach-O 64-bit arm64; signed `.app`, `** BUILD SUCCEEDED **` |
| `idev build` routes a NativeScript project | verified | `idev build --project <fixture> --dry-run` | `/tmp/opencode/verify-25/build-route.out`: `kind: nativescript`, `arm: nativescript`, `route: idev nativescript build` |
| Doctor, next and setup flow report the arm | verified | `idev nativescript doctor --json`, `idev doctor --private --json`, `idev next --json`, `idev setup --flow nativescript --dry-run` | `/tmp/opencode/verify-25/doctor.json`, `doctor-private.json`, `next.json`; `private.nativescript`; flow payload `nativescript` + `cocoapods` + `xcode` |
| NativeScript simulator/device run | build-only | needs a booted simulator or a signed device app | no simulator or iPhone on this host |
| NativeScript metadata generator compiler | verified with an explicit host `clang++` | `build-metadata-generator.sh` resolves the private Swift toolchain first, then `NATIVESCRIPT_LLVM_ROOT`, then host `clang++` | the private Swift 6.4.2 toolchain has no `clang/Tooling` headers or `libclang-cpp`; the fixture build records clang 23.1.5 in `provenance.txt` |
| NativeScript release archive and manifest entry | verified | `scripts/build-release /var/tmp/idev-ns-dist`, `scripts/check-manifest` | `/var/tmp/idev-ns-dist/manifest.json`: `nativescript` `0.1.0`, `nativescript-0.1.0.tar.gz`, SHA-256 `4c03b142...`; `manifest: ok` |
| .NET SDK install: exact `10.0.404` tarball under `$IDEV_HOME/dotnet` | verified | `idev dotnet setup` with the Darwin SDK 27.2 | `/tmp/opencode/verify-22/setup.out`, `dotnet --version` 10.0.404 |
| .NET iOS workload matches the Darwin SDK | verified | `dotnet workload list` from the private SDK | `/tmp/opencode/verify-22/workload-list.out`: `ios 27.2.10000/10.0.100` |
| .NET simulator build (`net10.0-ios`) | verified | `idev build` on a `net*-ios` UIKit fixture | `/tmp/opencode/verify-22/build-sim.out`, `.../build-sim.out`; `.app` with `_CodeSignature` |
| .NET device build (`net10.0-ios`) | verified | `idev dotnet build --device -c Release` on the fixture | `/tmp/opencode/verify-22/build-device.out`; unsigned `ios-arm64` Mach-O app |
| .NET simulator/device run | build-only | needs a configured simulator or a signed device app | no simulator or iPhone on this host |
| Doctor reports the .NET arm | verified | `idev dotnet doctor --json`, `idev doctor --private --json` | `/tmp/opencode/verify-22/doctor.json`, `private.dotnet` status ok, workload 27.2.10000 |
| `idev setup` exposes the .NET flow and flag | verified | `idev setup --flow dotnet --dry-run`, `idev setup --dotnet --dry-run` | plan shows the `dotnet` payload and component; pins print the SDK URL/SHA-256 |
| .NET build uses no system .NET | verified | no `dotnet` on the host `PATH`; build ran through `$IDEV_HOME/dotnet/sdk/dotnet` | `command -v dotnet` empty; both build rows above |
| .NET build uses the private clang for the hook and xcrun | verified | `libmacshim.so` built by `$IDEV_HOME/toolchains/.../clang`; `xcrun clang` maps to it | `setup.out`, `bin/xcrun` uses `IDEV_CLANG`; no system compiler path |

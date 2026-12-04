# Verification matrix

One row per user-facing feature. Each row records the state (`device-verified`,
`build-only` or `refused`), the command that was run, the date, and the evidence.
Upstream receipts and tests are not evidence. The full release matrix grows here
as the arms land.

## Arms

| Feature | State | Command | Evidence |
|---|---|---|---|
| Godot 4.7.2 editor and iOS template install by pinned URL + SHA-256 (release SHA-512 also checked) | verified | `idev godot setup` | `/tmp/opencode/verify-26/setup.out`, `.../home/games/godot/4.7.2/install.json` (editor `cadd3204...`, templates `f298490b...`), 2026-12-04 |
| Godot iOS export writes the Xcode project | verified | `idev godot export --project <godot-hello> --out ...` | `/tmp/opencode/verify-26/export.out`, `.../godot-out/Godot_Hello.xcodeproj`, `Godot_Hello.xcframework` (2026-12-04) |
| Godot exported project builds with the xcode arm | verified | `idev godot build --project <godot-hello> --out ...` | `/tmp/opencode/verify-26/godot-build2.out`: `** BUILD SUCCEEDED **`; `.../Debug-iphoneos/Godot_Hello.app/Godot_Hello` is Mach-O arm64 (2026-12-04) |
| `idev build` routes `project.godot` and Unity projects | verified | `idev build --json --project <fixture>` | `.../route-godot.json`, `.../route-unity.json` (2026-12-04) |
| Unity export driver: external `UNITY_EDITOR`, `IdevBuild.cs`, `fix-project.py`, libtool/llvm-nm | verified with a stub editor | `idev unity export --project <fixture>` | `/tmp/opencode/verify-26/unity-export.out`; `.../unity-out/Il2CppOutputProject/IL2CPP/build/deploy_x86_64` symlink, patched `project.pbxproj`, patched `validate-tbd.sh` (2026-12-04) |
| Real Unity export and xcode-arm build | build-only | `idev unity build` | needs an installed licensed Unity editor with iOS Build Support; none on this host. idev refuses with the external prerequisite (`.../unity-missing.out`) (2026-12-04) |
| Unity `setup` refuses and doctor reports the missing editor | verified | `idev unity setup`, `idev unity doctor --json` | `.../unity-setup.out`, `.../unity-doctor.json` (2026-12-04) |
| Doctor reports both game editors | verified | `idev doctor --private --json` | `.../doctor.json`: `private.godot` ok, `private.unity` missing (external) (2026-12-04) |
| `idev setup --games --dry-run` prints the pinned editor, template, SHA-256 and the Unity rule | verified | `idev setup --games --dry-run` | `.../setup-dry-run.out` (2026-12-04) |
| `idev setup --games` installs the release payload beside the editor and keeps the editor | verified | `idev setup --games` (local manifest) | `.../setup-games2.out`: `already installed`, payload at `.../home/games/payload`, editor still present (2026-12-04) |
| Rust setup: private rustup 1.29.3 + Rust 1.100.0 + `aarch64-apple-ios` / `aarch64-apple-ios-sim` | verified | `idev rust setup` then `idev rust setup --check` | `/tmp/opencode/verify-23/setup.out`, `.../setup2.out`, `.../setup-force.out` (2026-12-04) |
| Rust setup is idempotent and `--force` keeps the payload | verified | `idev rust setup`, `idev rust setup --force` | `.../setup2.out` (`already installed`), `.../setup-force.out`, `.../home/rust/payload/build.py` |
| Rust simulator cargo build and `.app` layout | verified | `idev rust build --simulator <crate>` | `.../build-sim.out`, `.../fixture/target/ios-sim/Hello Rust.app` (`Info.plist`, `PkgInfo`, Mach-O `iossimulator` arm64, `assets/note.txt`) |
| Rust device cargo build and `.app` layout | verified | `idev rust build --device <crate>` | `.../build-device.out`, `.../fixture/target/ios/Hello Rust.app` (Mach-O `ios` arm64) |
| Rust device install/run | build-only | needs a signed app and an iPhone | no device on this host; signing is the next step |
| Rust build refuses without the Darwin SDK | verified | `idev rust build --simulator <crate>` with no `DARWIN_SDK_BUNDLE` | `.../build-nosdk.out`, exit 2 with the expected SDK path |
| Rust build refuses without the private Swift clang | verified | move the private Swift toolchain away, then `idev rust setup --check` | link error names `idev setup --swift`; no system clang fallback |
| Rust build uses no system rustup/cargo/rustc | verified | `PATH=<fake rustc/cargo/rustup>:/usr/bin:/bin idev rust build ...` | `.../fakebin`; both build rows above |
| `idev build` routes a `Cargo.toml` project | verified | `idev build --project <crate>` | `.../build-route.out` (2026-12-04) |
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

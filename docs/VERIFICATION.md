# Verification matrix

One row per user-facing feature. Each row records the state (`device-verified`,
`verified`, `build-only`, `blocked` or `refused`), the command that was run, the date, and the evidence.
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
| Shell CLIs install into the private npm prefix | verified | `idev setup --shells` with a local manifest | `/tmp/opencode/verify-24/setup-shells.out`; `$IDEV_HOME/shells/package-lock.json`, `npm ci` 283 packages |
| Capacitor `add ios` writes `ios/App` on the private Node | verified | `idev capacitor add` | `.../add-cap.out`, `fixtures/cap/ios/App/App.xcodeproj` |
| Capacitor on-demand private CLI fallback | verified | `idev capacitor add` on a project without `node_modules` or a CLI | `.../add-cap2.out`; project `npm install`, then the private prefix `cap add ios` |
| A project-local CLI wins over the private prefix | verified | hide `$IDEV_HOME/shells`, then `idev capacitor sync` | `.../sync-cap-local.out`; no private payload needed |
| Capacitor build through the xcode arm (fixture storyboards limited to the current ibtool) | verified | `idev capacitor build` | `.../build-cap4.out`, `.../fixtures/cap/ios/App/build/x86sim/Build/Products/Debug-iphonesimulator/App.app` |
| Capacitor 8.6.3 stock storyboards | blocked | `idev capacitor build` before the fixture storyboard edit | `.../build-cap.out`: `ibtool: viewController has no keyed view`; the payload ibtool is the #15 port target, not this ticket |
| Ionic `add ios` and web build | verified | `idev ionic add` | `.../add-ionic2.out`; `npm run build` then `cap add ios`, `ios/App` written |
| Ionic build through the xcode arm (same storyboard limit) | verified | `idev ionic build` | `.../build-ionic.out`, `.../fixtures/ionic/ios/App/build/x86sim/Build/Products/Debug-iphonesimulator/App.app` |
| Cordova `platform add ios` writes `platforms/ios` | verified | `idev cordova add` | `.../add-cordova.out`, `fixtures/cordova/platforms/ios/App.xcworkspace` |
| Cordova build through the xcode arm (launch storyboard without the unsupported image view) | verified | `idev cordova build` | `.../build-cordova2.out`, `.../fixtures/cordova/platforms/ios/build/x86sim/Build/Products/Debug-iphonesimulator/CordovaFixture.app` |
| Shell CLIs use no system Node, npm or npx | verified | `PATH=<fake node/npm/npx>:$PATH idev ionic sync` | `.../sync-ionic-fakepath.out`; `.../fake-usage.log` is empty |
| `idev build` routes Capacitor, Ionic and Cordova | verified | `idev build --json`; `idev build` on the Capacitor and Cordova fixtures | `.../build-route-cap.out`, `.../build-route-cordova.out`; routes `capacitor build` / `cordova build` |
| Doctor and next report the shells | verified | `idev doctor --private --json`, `idev next --json`, `idev setup --flow shells --dry-run` | `.../doctor.json` (`private.shells ok`), next flow row, setup plan lists `shells` |
| Shell add/sync/build on a stock device | build-only | needs a signed app and an iPhone; the fixtures are simulator builds | no device on this host |

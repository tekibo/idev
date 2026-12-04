# Verification matrix

Public record of what the 1.0.0 release actually ran. Every row names the
command, the evidence, and the exact gate. A claim never goes beyond the
evidence.

States:

- `device-verified`: the command ran end to end on the named target. For CLI,
  installer, host-compile and packaging features the target is this Linux host,
  not an Apple device. Hardware/device rows say so explicitly.
- `build-only`: a build, compile or package step ran; install, launch, signing
  or a real device was not exercised.
- `blocked`: the feature did not run because an external gate is missing
  (hardware, token, signed identity, SDK, container runner or network). The
  reason names the exact missing input.
- `refused`: the code path correctly rejects an out-of-scope or unsafe request.

Host for this matrix: x86_64 Linux (CachyOS, glibc 2.44), 2026-12-05. Release
`1.0.0`, branch `integration/self-contained-1.0`. Evidence under
`/tmp/opencode/verify-*`, `/var/tmp/idev-verify-*` and
`/tmp/opencode/release11` is transient by design; the commands reproduce it.
No upstream receipt or test is used as evidence.

Summary: 86 `device-verified`, 5 `build-only`, 25 `blocked`, 7 `refused`.

## Host-first runtime (ticket #30)

| Feature | State | Command | Evidence and exact gate |
|---|---|---|---|
| Host tool probes with path and version | device-verified | `idev doctor --json` with a fixture host `PATH` | `verify-30/doctor-host-final.json`: `host.git`, `host.python3`, `host.node`, `host.ruby`, `host.rustc`, `host.cargo`, `host.dotnet`, `host.java`, `host.clang`, `host.swift`, `host.openssl`, `host.make`, `host.zip`, `host.rsync`, `host.jq`, `host.file`, `host.ideviceinfo`, `host.usbmuxd`, `host.flutter`, `host.godot`, `host.sourcekit-lsp`; `verify-30/doctor-host-unity.json` covers `host.unity` via `UNITY_EDITOR`; each found tool reports its path and version |
| Provider selection per component | device-verified | `idev doctor --json` after `idev setup --node/--python/--runtime` | `verify-30/doctor-host-final.json`: `provider.node`, `provider.python`, `provider.runtime`, `provider.ruby`, `provider.rust`, `provider.dotnet`, `provider.lsp` all `ok`; host paths and versions are in `detail` |
| Host Node is linked, not downloaded | device-verified | `idev setup --node` with host `node` 99.0.0 and no manifest | `verify-30/host-node.log`: `node: host ...`; `verify-30/doctor-host-final.json`: `provider.node` host. `$IDEV_HOME` stayed 28K and has no Node tarball |
| Host Python is linked and may create the private venv | device-verified | `idev setup --python` with host `python3` | `verify-30/host-python.log`: `provider.python` host; `$IDEV_HOME/python/bin/python3` is a link to the host interpreter. The pymobile path still uses `cfg.PythonBin()` and creates its venv under `$IDEV_HOME` |
| Host runtime tools skip the private Alpine tree | device-verified | `idev setup --runtime` with host git/openssl/make/zip/rsync/jq/file/ideviceinfo/usbmuxd | `verify-30/host-runtime.log`: `runtime: host tools`; `provider.runtime` host; no `$IDEV_HOME/runtime` download |
| Host Ruby with development headers + private gem tree | device-verified with fixture host Ruby/gem | `idev setup --cocoapods` with a fixture host `ruby`/`gem` that reports headers and a pod binstub | `verify-30/cocoapods-host.log`: `CocoaPods: 1.16.2`, `Ruby: ruby 3.3.0`; `cocoapods/ruby/bin` contains host links, gems stay under `$IDEV_HOME/cocoapods/gems` |
| Host Rust with iOS targets | device-verified with fixture host rustc/cargo | `idev setup --rust` with fake host Rust that reports both target libdirs | `verify-30/rust-host.log`: `rust: host`; `rust/cargo/bin` links host tools; no rustup target mutation |
| Host .NET with iOS workload | build-only | `idev setup --dotnet` with a host dotnet and fixture workload | the host install path requires a Darwin SDK and builds the private Linux hook/Xcode stand-in; this host's fixture has no real Darwin SDK, so the private fallback remains the exercised path |
| `--private` forces full isolation | device-verified | `idev --private setup --node` with host node present | `verify-30/private-node.log`: downloads Node 26.14.0 into `$IDEV_HOME/node`; `provider.node` source `private` |
| Host-present sandbox has no duplicate private downloads | device-verified | fixture `PATH` with fake host tools; `setup --node`, `--python`, `--runtime` | `verify-30/host-node.log`, `host-python.log`, `host-runtime.log`; `$IDEV_HOME` is 28K, no private node/python/runtime archive |
| Host-absent private fallback still installs and works | device-verified | minimal `PATH=/usr/bin:/bin`; `idev setup --node` from the release manifest | `verify-30/private-node-minimal-path.log`: Node 26.14.0 installed from the pinned tarball/cache and `$IDEV_HOME/node/bin/node --version` reports `v26.14.0`; provider source `private` |
| Host use is read-only | device-verified | fixture host tools are plain scripts; no package manager or sudo in the run | `verify-30/doctor-host-final.json` plus the setup logs; only `$IDEV_HOME/config/providers.json`, links, venv/gem trees and caches were written |
| LSP uses host Swift/SourceKit-LSP when selected | device-verified | `idev lsp` with host `sourcekit-lsp`; initialize with a `file://` root | `verify-30/lsp-pwd.txt` shows the workspace root; the initialize message is replayed intact in `verify-30/lsp-in.txt`; the protocol code is unchanged |
| LSP falls back to the private SourceKit-LSP | device-verified | `idev --private lsp` with no private sourcekit-lsp | `verify-30/lsp-private.err`: exit 127 names `$IDEV_HOME/bin/sourcekit-lsp`; no host path is used |
| Host setup leaves auth/pairing untouched | device-verified | fixture token/pairing; `idev setup --node` with host Node; hash before/after | `verify-30/host-auth-before.txt`, `verify-30/host-auth-after.txt` identical; `verify-30/host-auth.log` shows the migration and host link only |
| Protected RN arm untouched | device-verified | `git diff integration/self-contained-1.0 -- payloads/react-native` | empty diff; no RN payload path is used by host selection |
| Doctor does not mark host-provided private components missing | device-verified | `idev doctor --json` after host setup | `verify-30/doctor-host-final.json` (`private.node`, `private.python`, `private.runtime` ok with host details); `verify-30/doctor-host-rust.json` (`private.rust` ok via host targets); `verify-30/doctor-host-cocoapods.json` (`private.pod` ok via host Ruby + private gems). Dotnet host setup is build-only on this host because it needs a Darwin SDK |

## Host, install and update

| Feature | State | Command | Evidence and exact gate |
|---|---|---|---|
| Host floor: Linux, glibc, `/bin/sh`, coreutils, USB | device-verified | `idev system plan`, `idev doctor --json` | `verify-29/clean-host-final.log`: `host.linux`, `host.glibc 2.41`, `host.shell`, `host.coreutils`, `host.usb`; the host sandbox reports glibc 2.44 |
| No sudo, package manager or system runtime during install | device-verified | `scripts/check-clean-host dist` | `verify-29/clean-host-final.log`: the container rejects any `python3`, `node`, `ruby`, `gem`, `swift`, `git`, `curl`, `wget` or `pod` on `PATH` before install |
| Self-contained install from a local manifest | device-verified | `IDEV_SOURCES=http://127.0.0.1:<port>/manifest.json idev setup --base` | `verify-29/clean-host-final.log`; `release11/base2.log`: xtool, Swift, runtime, Python, Node, rcodesign and ipsw land under `$IDEV_HOME` |
| Clean-host release gate | device-verified with one blocked flow | `scripts/check-clean-host dist` | `verify-29/clean-host-final.log`: install, auth hashes, doctor host/auth, `update check`, `update apply --all`, xtool and runtime apply pass; the Swift Build flow is blocked (see below) |
| Fail closed on a missing explicit root | refused | `IDEV_HOME=/absent idev auth status --json` | `verify-29/auth-gate.log` step 8: exit 2 names `/absent`; no fallback root is created |
| Relocation and `idev repair` | device-verified | move `$IDEV_HOME`, then `idev repair` | `idev-10-verify/repair-json.out`, `repair-second.out`, `missing-repair.out`; auth hashes unchanged |
| Uninstall preserves auth by default | device-verified | `idev uninstall --dry-run`, default uninstall | `idev-10-verify/uninstall-default.out`, `uninstall-dry.out`: auth state stays; `--purge-auth` is the only removal path |
| `update check` covers every manifest component | device-verified | `idev update check --json` | `release11/update-final.json`: includes `xcode`, `runtime`, `xtool`, `swift-build`, `glibc-dev-*` |
| `update apply` from the local manifest | device-verified | `idev update apply apple-tools`, `xtool`, `runtime`, `--all` | `verify-29/clean-host-final.log`; `release11/update-apply-final.log` |
| Manager version is 1.0.0 | device-verified | `idev version` | `verify-29/clean-host-final.log`; `internal/platform/manifest/manifest.go` |

## Authentication

| Feature | State | Command | Evidence and exact gate |
|---|---|---|---|
| Auth fixture preserved across setup, update, xtool and runtime apply | device-verified | fixture `XTLAuthToken` + `UDID.plist`, hash before/after | `verify-29/clean-host-final.log`, `verify-29/auth-before.txt`, `auth-after.txt`: hashes identical |
| Auth preserved across migrate, repair, relocation and confirm | device-verified | `idev auth migrate`, `idev repair`, move, `idev auth confirm` | `verify-29/auth-fixture.log`: before/mid/after hashes identical around migrate and confirm; `verify-29/auth-gate.log`: all 9 checks pass; `release11/auth-after.json` |
| Auth status is read-only and never logs in/out | refused | `idev auth login`, `idev xtool auth login` | `verify-29/auth-gate.log` step 8: exit 2, "read-only"; no token is written |
| Bind-mount fallback plan is unprivileged | device-verified | `idev auth migrate --bind` | `verify-29/auth-gate.log` step 9: prints `mount --bind`, copies nothing over the original, changes no hash |
| Real-token manual gate | blocked | user runs `hash`, setup/update/migrate/move/confirm, `hash`, `idev auth status` | manual release action; automation never reads or writes the real `~/.config/xtool` or `~/.pymobiledevice3`. The fixture gate above is the automation substitute |
| Real Apple ID sign-in/rotation | refused | `idev auth login` | read-only by design; the user runs `xtool auth` directly. No automation touches it |

## Release components and runtime

| Feature | State | Command | Evidence and exact gate |
|---|---|---|---|
| Prebuilt xtool `amd64` on a minimal host | device-verified | `scripts/build-xtool-prebuilt dist amd64`; `xtool --version` in `debian:stable-slim` | `release11/xtool-amd64-clean.log`; `dist/xtool-linux-amd64.tar.gz` |
| Prebuilt xtool `arm64` | device-verified under qemu | cross Swift SDK build; `qemu-aarch64-static` in an arm64 Debian rootfs | `release11/xtool-arm64-qemu.log`; no arm64 hardware on this host |
| Manifest publishes real xtool components and the runtime | device-verified | `scripts/write-manifest`, `scripts/check-manifest dist` | `verify-29/release-check.log`; `manifest.json`: `xtool-amd64`, `xtool-arm64`, `runtime.base=alpine-3.22`, 37 pinned packages per arch |
| Swift runtime on a minimal host | device-verified | `swift --version` with `swift-compat-amd64` in `debian:stable-slim` | `release11/swift-clean.log`; compat carries ncurses, sqlite3, libcurl, libxml2, libatomic |
| Private glibc development sysroot | device-verified | `idev setup --swift`; `swiftc hello.swift`, `clang hello.c`, `clang++ hello.cpp` in the clean image | `verify-29/c-link.log`: all three binaries run; the sysroot carries `stdio.h`, `crt1.o`, `libc_nonshared.a`, GCC start files and C++ headers |
| Native gem extensions on a minimal host | device-verified | `idev setup --cocoapods`; `gem install bigdecimal`, `nkf` | `verify-29/cocoapods-clean-final.log`: bigdecimal 4.1.3 and nkf 0.3.0 build; CocoaPods 1.16.2 on Ruby 3.4.6 |
| Swift Build source install on a minimal host | blocked | `idev setup --swift-build` | `verify-29/clean-host-blocked-final.txt`: SwiftPM's manifest compiler probes `/usr/include` for `SwiftGlibc`; the minimal image has no C/C++ development tree and `SDKROOT` is not a valid SwiftPM destination. The release's `glibc-dev` sysroot is available, but the probe is hardcoded; bind-mount fallback is documented in `docs/INSTALL.md` |
| aarch64 real-hardware execution | blocked | run the release on an arm64 Linux host | this host is x86_64. The arm64 xtool is qemu-verified and the arm64 glibc/compat archives are built; no aarch64 hardware was available |
| Release SHA256SUMS and manifest verification | device-verified | `sha256sum -c SHA256SUMS`, `scripts/check-manifest dist` | `verify-29/release-check.log`; both `idev-linux-amd64` and `idev-linux-arm64` archives |

## SwiftUI and the xcode arm

| Feature | State | Command | Evidence and exact gate |
|---|---|---|---|
| SwiftUI fixture builds with `idev build` | device-verified | `idev build` on the `xtool.yml` + SwiftPM fixture | `release11/swiftui-final.log`, `fixtures/swiftui/xtool/Hello.app` with the Darwin SDK 27.2 bundle |
| SwiftUI fixture in the minimal container | blocked | `idev build` in the clean image | `verify-29/clean-host-final.log`: no Darwin SDK mounted, and the same SwiftPM `/usr/include` probe as above. The host-sandbox build is the evidence above |
| xcode arm install and SDK view | device-verified | `idev setup --xcode`; `idev xcodebuild -version`, `-showsdks` | `verify-17` setup and fake-SDK logs; the RN SDK view hash is unchanged |
| xcode arm build of a synthetic project | device-verified | `idev xcodebuild -project Template.xcodeproj -scheme Template ... build` | `verify-17` build logs; `Debug-iphonesimulator/Template.app` |
| xcode arm refuses RN and Expo projects | refused | `idev xcodebuild -project ios/Rn.xcodeproj -list` | `verify-18/rn-refusal.out`: exit 2 with the RN-arm message; `git diff -- payloads/react-native` is empty |
| XcodeGen project builds | device-verified | `idev xcodegen generate`, then `idev xcodebuild` | `verify-19/xcodegen.log`, `GenApp.app` |
| Tuist project builds | device-verified | `idev tuist generate`, then `idev xcodebuild` | `verify-19/tuist.log`, `TuistApp.xcworkspace`, `TuistApp.app` |
| Carthage bootstrap and app build | device-verified | `idev carthage bootstrap --use-xcframeworks --platform iOS`, then `idev xcodebuild` | `verify-19/carthage.log`, `Carthage/Build/FixtureKit.xcframework`, `CarthageApp.app` |
| Carthage prebuilt-binary dependency | blocked | `idev carthage bootstrap` on a Cartfile that only publishes a prebuilt xcframework | needs the dependency's GitHub release asset; the local git fixture proves resolution and the arm build without it |
| CocoaPods workspace after a real `pod install` | device-verified | `idev setup --cocoapods`, `idev pod install`, `idev xcodebuild -workspace Template.xcworkspace` | `verify-18/pod-install.log`, `pods-build-debug.log`, `pods-release-{sim,device}.log`, `cocoapods-layout.txt` |
| CocoaPods workspace archive | device-verified | `idev xcarchive -workspace Template.xcworkspace -scheme Template` | `verify-18/pods-archive.log`, `Template.xcarchive` with `LocalKit.framework` and `LocalKit.framework.dSYM` |
| `idev xcodebuild -exportArchive` with a signed identity | blocked | `idev xcodebuild -exportArchive ...` | `verify-18/export-refused.log`: unsigned archive needs `SWEETPAD_CODE_SIGN_P12`/`SWEETPAD_PROVISIONING_PROFILES`; a signed IPA needs an Apple identity and profile |
| Xcode-tools install: Carthage 0.40.0, XcodeGen 2.49.0, Tuist 4.218.5 | device-verified | `idev setup --xcode-tools` | `verify-19/setup.out`, `setup-tuist.log`, `setup2.out`; private Swift/Python/git only |
| A payload script outside the lock pin is refused | refused | change `VERSION` in the extracted `carthage/install.sh`, drop its stamp, rerun setup | `verify-19/setup-pin-refusal.out`: exit 1 naming the pin; restored and rerun |

## React Native, Expo, Flutter, KMP

| Feature | State | Command | Evidence and exact gate |
|---|---|---|---|
| RN delivery fixture: `--xcarchive` | device-verified | `idev rn build-ios --xcarchive` with a fixture React Native CLI | `release11/rn2.log`: `ios/build/Fixture.xcarchive/Info.plist` and `dSYMs/` |
| RN focused help | device-verified | `idev rn build-ios --help` | `verify-29/project-matrix.log` runner; renders the idev options instead of forwarding to the RN CLI |
| Real RN app compile/install | build-only | `idev rn build-ios` on a real app | no real RN `node_modules` and no device on this host; the protected arm was not modified |
| Expo command and environment construction | device-verified | `idev expo`, `idev ios` on the fixture CLI | `verify-16/args-*.txt`, `env-*.txt`, `settings-*.json`: same command construction before/after |
| Real Expo build/run | build-only | `idev expo run:ios` | no Expo project dependencies or device on this host; the synthetic CLI proves the command path only |
| Flutter `xcode_settings.py --resources` and `--storyboards` | device-verified | `python3 flutter/tools/xcode_settings.py <ios> --resources`, `--storyboards` | `verify-20/evidence/xcode-settings.out`, `xcode-settings-tests.out` (13 cases) |
| Flutter Runner resources and app extensions | device-verified | extracted `build.sh` resources loop; `gen-extensions.py --self-test` | `verify-20/evidence/runner-resources.out`, `gen-extensions-selftest.out` |
| Flutter pod-only plugin `pod install` and xcode-arm build | device-verified | `pod-plugins.py` with a local podspec | `verify-20/evidence/pod-plugins.log`, `pod-plugins.json`; private CocoaPods/Ruby, no system Ruby/Node |
| Flutter weak imports and `xcrun` shim | device-verified | 29 weaklink cases; `shims/xcrun --sdk appletvos/watchsimulator` | `verify-20/evidence/weaklink-tests.out`, `xcrun-shim.out` |
| Real Flutter setup/build | blocked | `idev flutter setup`, `idev flutter build` | `verify-20/evidence/flutter-setup-refusal.out`: the Flutter SDK is absent (`flutter` not on `PATH`, `FLUTTER` unset); the arm refuses with the exact input. Device-only |
| KMP device framework and xcframework | device-verified | `idev kmp <root> --module :app --target ios_arm64 --dynamic --xcframework` | `verify-21/framework-device.out`, `Shared.framework` Mach-O arm64 |
| KMP simulator framework | device-verified | same with `--target ios_simulator_arm64` | `verify-21/framework-sim.out`, `ios-arm64-simulator` slice |
| KMP Compose resources and `build-app` | device-verified | `idev kmp build-app --device`, `idev build` | `verify-21/aggregate.out`, `app-device.out`, `app-tree.txt`; resources in both app and framework |
| KMP simulator install | build-only | `idev kmp build-app --simulator` | `verify-21/app-sim.out`: `.app` built, ship exits 3 (no booted simulator) |
| KMP aarch64 host link | blocked | run the Gradle link on an aarch64 host | x86_64 host; the pinned distributions and digests match, no arm64 host |

## .NET, Rust, shells and game shells

| Feature | State | Command | Evidence and exact gate |
|---|---|---|---|
| .NET SDK 10.0.404 and iOS workload 27.2 | device-verified | `idev dotnet setup` | `verify-22/setup.out`, `dotnet --version 10.0.404`; `workload-list.out`: `ios 27.2.10000/10.0.100` |
| .NET simulator and device builds | device-verified | `idev build`, `idev dotnet build --device -c Release` | `verify-22/build-sim.out`, `build-device.out`; signed simulator `.app`, unsigned `ios-arm64` device app |
| .NET run on a device | blocked | `idev dotnet run` | no configured simulator or signed iPhone on this host |
| Rust private rustup and targets | device-verified | `idev rust setup`, `--check` | `verify-23/setup.out`, `setup2.out`, `setup-force.out`; Rust 1.100.0, `aarch64-apple-ios`, `aarch64-apple-ios-sim` |
| Rust simulator and device `.app` builds | device-verified | `idev rust build --simulator`, `--device` | `verify-23/build-sim.out`, `build-device.out`; Mach-O `iossimulator`/`ios` arm64 |
| Rust install/run on a device | blocked | `idev rust install` | needs a signed app and an iPhone; no device on this host |
| Rust refuses without the private Swift clang or SDK | refused | move the private Swift toolchain away / clear `DARWIN_SDK_BUNDLE` | `verify-23/build-nosdk.out`, `verify-23` link error names `idev setup --swift`; no system clang fallback |
| Capacitor `add ios` and build | device-verified | `idev capacitor add`, `idev capacitor build` | `verify-24/add-cap.out`, `build-cap4.out`, `Debug-iphonesimulator/App.app` (reduced fixture) |
| Ionic `add ios` and build | device-verified | `idev ionic add`, `idev ionic build` | `verify-24/add-ionic2.out`, `build-ionic.out` |
| Cordova `platform add ios` and build | device-verified | `idev cordova add`, `idev cordova build` | `verify-24/add-cordova.out`, `build-cordova2.out` (reduced fixture) |
| Stock Capacitor 8.6.3 storyboards | blocked | `idev capacitor build` on the unmodified template | `verify-24/build-cap.out`: `ibtool: viewController has no keyed view`; `build-cap3.out`: `<imageView>` unsupported. The fixture removes those bits, so this is not a stock success |
| Stock Cordova 13 launch storyboard | blocked | `idev cordova build` on the unmodified template | `verify-24/build-cordova.out`: `<imageView> contentMode='scaleAspectFill'` unsupported; the fixture removes the image view |
| Shell CLIs use no system Node/npm/npx | device-verified | `PATH=<fake node/npm/npx>:$PATH idev ionic sync` | `verify-24/sync-ionic-fakepath.out`; `fake-usage.log` is empty |
| Shell device install/run | blocked | `idev capacitor build` on a signed device | no signed app and no iPhone; the fixtures are simulator builds |
| NativeScript payload and `ns prepare ios` | device-verified | `idev nativescript setup`, `idev nativescript prepare` | `verify-25/setup.out`, `prepare2.log`; `platforms/ios` and the generator are in place |
| NativeScript fixture build through the xcode arm | device-verified | `idev nativescript build --simulator` | `verify-25/build-merged.log`; `nscreated.app` Mach-O arm64, `** BUILD SUCCEEDED **` |
| NativeScript metadata generator | device-verified with an explicit host `clang++` | `build-metadata-generator.sh`, `--check` | `verify-25/generator.out`: NativeScript/ios `1947334e`, provenance records `clang version 21.0.0` (swiftlang LLVM `fb5f84d`). The private Swift 6.4.2 toolchain has no `clang/Tooling` headers or `libclang-cpp`; `NATIVESCRIPT_LLVM_ROOT` or a host clang/LLVM development tree plus libxml2 is required. This is a documented external prerequisite, not a system package install |
| NativeScript device run | blocked | `idev nativescript run` | no booted simulator or signed device on this host |
| Godot 4.7.2 editor/template install and export | device-verified | `idev godot setup`, `idev godot export`, `idev godot build` | `verify-26/setup.out`, `export.out`, `godot-build2.out`; `** BUILD SUCCEEDED **`, Mach-O arm64 `Godot_Hello.app` |
| Unity export driver with a stub editor | device-verified | `idev unity export --project <fixture>` | `verify-26/unity-export.out`; patched project, libtool/llvm-nm, `IdevBuild.cs` |
| Real Unity export/build | blocked | `idev unity build` | needs a licensed Unity editor with iOS Build Support; none on this host. `verify-26/unity-missing.out` records the refusal |
| `idev build` routes every arm | device-verified | `idev build --json --project <fixture>` | `verify-29/project-matrix.log`: SwiftUI, RN, Expo, Flutter, KMP, xcodeproj, workspace, CocoaPods, Carthage, XcodeGen, Tuist, .NET, Rust, Capacitor, Ionic, Cordova, NativeScript, Godot, Unity all route to their arm |

## Multi-platform: tvOS, watchOS, visionOS, simulators

| Feature | State | Command | Evidence and exact gate |
|---|---|---|---|
| Multi-platform pins in the lock | device-verified | `jq '.apple_dev.multi_platform' sources.lock` | `idev-verify-27/pins.json`: xtool `0a2b5d0`, stamp `epoch=6,darwinTools=1.2.0-x86sim.1,oam=1.4.1`, toolset `b15c86a`, AssetKit `ef657de`, OAM `1.4.1` |
| Multi-platform xtool build beside the base pin | device-verified | `idev setup --multi-platform` | `idev-verify-27/setup-multiplatform.log`, `idev xtool-mp --version` |
| SDK rebuild with the x86sim stamp | device-verified | `idev sdk build Xcode_27.2.xip <out> --install` | `idev-verify-27/sdk-build.log`; nine platforms; stale `epoch=4` and missing XROS are refused |
| tvOS, watchOS, visionOS device builds | device-verified | `idev xtool dev build -c release --triple arm64-apple-{tvos,watchos,xros}` | `idev-verify-27/build-arm64-apple-*.log`; Info.plist platform/family and Mach-O `LC_BUILD_VERSION` |
| tvOS/watchOS/visionOS simulator builds | device-verified | `... --triple arm64-apple-*-simulator` | `idev-verify-27/evidence/*-simulator.plist`, `platform tvossimulator/watchossimulator/xrsimulator` |
| tvOS brand assets (`.brandassets`) | device-verified | actool golden `--platform appletvos --target-device tv --app-icon Icon` | `idev-verify-27/brandassets.log`; five renditions match actool 27.2, `car_check` passes |
| arm64_32 chained fixups | device-verified | `tests/watchos-chained-fixups/run.sh` against the SDK toolset | `idev-verify-27/watchos-fixups.log`; fixups match Apple's ld64 27106.1 |
| tvOS ship path (`TRIPLE`, icon, stamp) | device-verified | `TRIPLE=arm64-apple-tvos idev ship --device` | `idev-verify-27/ship-tvos-device-idev.log`; `Assets.car`, `CFBundleIcons`, tvOS SDK 27.2 stamp |
| Darwin tools in every platform SDK | device-verified | `idev setup --apple-tools` | `idev-verify-27/apple-tools.log`: `actool` executable in all nine `Developer/usr/bin` directories |
| tvOS app signing | blocked | `idev xtool-mp sign <tvOS.app>` | `idev-verify-27/sign-arm64-apple-tvos.log`: "sign requires logging in with xtool auth"; signed out, and a tvOS profile also needs a registered Apple TV UDID |
| watchOS and visionOS signing | blocked | `idev xtool-mp sign <watchOS.app>`, `<visionOS.app>` | `idev-verify-27/sign-arm64_32-apple-watchos.log`, `sign-arm64-apple-xros.log`: not signed in; idev never logs in |
| watch companion keys | build-only | `idev xtool dev build ...` with a companion `Info.plist` | `idev-verify-27/build-watch-companion.log`: companion keys kept, but the signed bundle is blocked by auth |
| visionOS device install | refused | `idev install-app <visionOS.app>` | out of scope: visionOS is build and sign only (spec, upstream) |
| Real simulators on this host | blocked | boot an iOS/tvOS/watchOS/visionOS simulator | no Apple simulator on Linux; `idev ship --simulator` is `build-only` here. Remote `simctl-remote` is the documented path when configured |

## Apple TV, packaging, debugging and services

| Feature | State | Command | Evidence and exact gate |
|---|---|---|---|
| Apple TV userspace tunnel command construction | device-verified | `idev tvos install/launch/status` with a fixture private venv | `verify-28/evidence/install-userspace.log`, `launch-userspace.log`, `install-tunneld.log`, `pmd-args.log`, `status.json`; exact `--remotepairing`/`--tunnel` args, no privileged path |
| tvOS tunnel doctor and fail-closed path | device-verified | `idev doctor --private --json` with/without the fixture venv | `verify-28/doctor-fixture.json`, `doctor-missing.json`, `install-missing.log`, `status-missing.json` |
| Real Apple TV install and launch | blocked | `idev tvos install --bundle <tvOS.app> --bundle-id <id> --udid <remote-id>` | no Apple TV, paired RemotePairing record or Developer Mode device on this host. The fixture proves argument construction only; no privileged tunneld was started |
| `idev xcarchive` from a built `.app` + dSYM | device-verified | `idev xcarchive build/App.app --dsym dsym -o ...` | `verify-18/legacy-pack.log`, `App2.xcarchive`; Products, dSYMs, root `Info.plist` |
| `idev xcarchive` project/workspace mode | device-verified | `idev xcarchive -project Template.xcodeproj -scheme Template -o ...` | `verify-18/archive/xcarchive.log`, `archive-layout.txt`; `Template.app`, `Template.app.dSYM` |
| `idev xcframework` frameworks, libraries, headers and dSYMs | device-verified | `idev xcframework -framework ...`, `-library ... -headers ...` | `verify-18/xcframework-layout.txt`; `Info.plist`, `ios-arm64`, `ios-arm64_x86_64-simulator`, `HeadersPath`, `dSYMs` |
| `idev ship --upload` / signed IPA | blocked | `idev ship --device --upload` | needs a paid Apple identity, provisioning profile and App Store Connect credentials; none in automation |
| `idev xcarchive` + `-exportArchive` signed export | blocked | `idev xcodebuild -exportArchive ...` | same credential gate as the xcode arm row above (`verify-18/export-refused.log`) |
| LLDB Swift expressions shadow and `target.sdk-path` | device-verified | `tools/lldb-ios-shadow.sh` with a fixture toolchain/SDK | `/tmp/opencode/verify-13/lldb-shadow.sh`, `device-run-lldb.sh`; the fixture check runs without a device and is idempotent, and `device-run.sh --help` lists `--lldb` and `LLDB_PLAIN` |
| Real device `p`/`po`/`expression` | blocked | `idev device-run --lldb` on an iPhone | no iPhone or Developer Mode device on this host; the script path is proven without a device |
| Console streaming and `--symbolicate` | device-verified (script construction) | `idev device-run --console`, `--symbolicate`, `idev ips-symbolicate` | `/tmp/opencode/verify-13/device-run-console.sh`, `device-run-symbolicate.sh`, `ips-symbolicate.sh`; a real RSD session still needs a device |
| `idev asc` capability grants and TEST identity | device-verified (offline) | `idev asc test-identity`, `idev asc stamp-sdk` | `/tmp/opencode/idev-14-checks-merge/test-identity.out`, `stamp-sdk.out`: the TEST profile includes `aps-environment`, `com.apple.developer.applesignin` and associated domains; `stamp-sdk` writes the Mach-O build version |
| `host-manifests.py --self-test` direct + transitive | device-verified | `idev host-manifests --self-test` | `/tmp/opencode/idev-14-checks/hm-self.out` covers direct, transitive and refusal cases |
| Real push/Sign in with Apple/Associated Domains validation | blocked | portal validation with a paid team | needs an Apple Developer account; the offline TEST identity is the automation proof |
| App Store Connect upload / App Review | blocked | `idev ship --upload` | needs a paid identity and App Store Connect API key; App Review submission is out of scope |
| `idev simctl-remote` / `idev tailnet-tunnel` with a real remote simulator or Tailscale | blocked | remote simulator/tailnet run | no remote simulator and no Tailscale peer in automation; command construction is exposed and help is shipped |

## Reproduce

```bash
go build ./...
scripts/build-release --assemble dist
scripts/check-manifest dist
IDEV_CLEAN_HOST_CACHE=<download-cache> scripts/check-clean-host dist
IDEV_HOME=/tmp/verify-home idev build --json --project <fixture>
PATH=<host-tool-fixture>:$PATH idev setup --node
PATH=<host-tool-fixture>:$PATH idev setup --python
PATH=<host-tool-fixture>:$PATH idev setup --runtime
idev --private setup --node   # force the private fallback
idev lsp < initialize.json    # host or private SourceKit-LSP
```

The clean-host gate exits `3` with `blocked: no container runner` when Docker
or Podman is absent, and records the blocked flow instead of converting it to a
pass. The Darwin SDK and Apple identity are user-supplied and never
redistributed.

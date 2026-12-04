# Rust iOS apps

The Rust arm builds `aarch64-apple-ios-sim` (simulator) and `aarch64-apple-ios` (device) apps with the private
rustup toolchain and the Darwin SDK idev sdk installed. `build.py` puts the binary in an `.app` the way Xcode lays
one out. No Mac, no Xcode install, no `xcodebuild`.

| Setup | Status |
|-------|--------|
| Plain Rust (UIKit through objc2) | builds |
| Tauri 2 (tao + WKWebView) | builds on Linux Swift; plugins with Swift code are not covered |
| Dioxus 0.7 mobile | builds when `devtools` is off |
| Bevy 0.20 (winit 0.30 + wgpu on Metal) | builds with the scene adapter |

## Setup

```
idev setup --flow rust      # the payload and the private toolchain
idev rust setup             # or only the toolchain, after the payload
idev rust setup --check     # report the toolchain, targets and the C link check
```

`idev rust setup` downloads the pinned `rustup-init` for the host architecture, verifies its SHA-256, installs
rustup and rustc 1.100.0 under `$IDEV_HOME/rust` with the minimal profile, and adds the two iOS targets. Nothing
global changes: `RUSTUP_HOME` and `CARGO_HOME` point into the private root, and no system rustup, cargo or rustc is
required after setup. `$IDEV_HOME/bin/{rustup,cargo,rustc}` are wrappers that set the private roots.

The pieces:

- `ios-cc` (called as `aarch64-apple-ios-sim-cc` / `aarch64-apple-ios-cc`): the private Swift clang for the target
  with the SDK as sysroot and the SDK bundle's `ld64.lld`.
- `ios-env.sh`: source it to use plain cargo (or a tool that runs cargo): `CARGO_TARGET_<T>_LINKER`, `CC_<t>`,
  `CXX_<t>`, `AR_<t>`, `CFLAGS_<t>`, bindgen's clang arguments, `SDKROOT` for one target
  (`IOS_ENV_TARGET=sim|device`, default sim), and a private `xcrun` on `PATH`.
- `build.py`: cargo, then the `.app`. `idev rust build` runs it with the private Python.

## Build an app

```
idev rust build [--simulator | --device] [--release] [--target-dir DIR] [--bin NAME] [CRATE]
```

The app is `<target dir>/ios-sim/<Name>.app` (simulator) or `ios/<Name>.app` (device); the last line of the output
says where. `idev build` detects a `Cargo.toml` (or `src-tauri/Cargo.toml`) and routes here.

Its settings come from `Cargo.toml`:

```toml
[package.metadata.ios]
bundle-id = "com.example.app"      # CFBundleIdentifier (default com.example.<package>)
display-name = "My App"            # the name under the icon (default: the package name)
version = "1.0"                    # default: the package version
min-os = "17.0"                    # MinimumOSVersion and IPHONEOS_DEPLOYMENT_TARGET
entry = "main_rs"                  # a library app: its staticlib linked with a main() that calls this function
resources = ["assets"]             # copied into the .app (default: assets/ when the crate has one)
features = ["..."]                 # cargo features for the iOS build

[package.metadata.ios.info-plist]  # any extra Info.plist keys
UIStatusBarHidden = true
```

The Info.plist has what Xcode writes for an app target (platform, SDK, `UILaunchScreen` so the app is not
letterboxed, device families, orientations).

### The scene life cycle (iOS 27)

iOS 27 refuses to launch an app built with its SDK that does not use the scene life cycle ("UIScene life cycle is
required for apps built with this SDK"). An app makes its window in a `UIWindowSceneDelegate` named in the
Info.plist. tao 0.37 and later (Tauri 2.12) has one: `build.py` names `TaoSceneDelegate`. Older tao (Dioxus 0.7) and
winit before 0.31 (Bevy 0.20) make windows the pre-scene way; `build.py` links `scene-adapter.m` and names its
`RustSceneAdapter`. `scene-adapter = true | false` in `[package.metadata.ios]` overrides the choice.

## Tauri 2

`idev rust build path/to/app` does what `tauri ios build` and its Xcode project do, directly:

- The app is the crate's library (`crate-type = ["staticlib", "cdylib", "rlib"]`): cargo builds its staticlib and a
  generated `main()` calls `start_app` (`#[tauri::mobile_entry_point]`).
- The frontend (`build.frontendDist`) is built into the binary with the `tauri/custom-protocol` feature. Build it
  first; `build.py` does not run `beforeBuildCommand`. `TAURI_DEV=1` leaves the feature off.
- tauri links its Swift half (the `Tauri` package in tauri's `mobile/ios-api`) with the private Swift toolchain and
  the Darwin SDK, in `<target dir>/tauri-ios-api`.
- Name and bundle id come from `tauri.conf.json`; `[package.metadata.ios]` overrides.

Tauri plugins with Swift code of their own expect the project `tauri-cli` generates; plugins without Swift code work.

## Devices

`--device` builds for `aarch64-apple-ios`, signed ad hoc by the linker. Sign it for an iPhone with
`idev provision-dev --bundle-id <id>` and `idev sign-dev <App>.app out.ipa`, then install the `.ipa` with
`idev install-app out.ipa`.

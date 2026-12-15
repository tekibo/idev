# Rust

```bash
idev setup --flow rust      # payload and private toolchain
idev rust setup             # toolchain only, or after a payload update
idev rust setup --check     # toolchain, two targets, C link check
idev rust setup --json
idev rust build --simulator # target/ios-sim/<Name>.app
idev rust build --device    # target/ios/<Name>.app
idev rust build --release --bin <name> --target-dir /tmp/target
idev build                  # detects Cargo.toml and routes here
```

The toolchain is Rust 1.100.0 from the pinned rustup 1.29.3 bootstrap under
`$IDEV_HOME/rust`, with `aarch64-apple-ios-sim` and `aarch64-apple-ios`. No
system rustup, cargo or rustc is used. The scripts live in
`$IDEV_HOME/rust/payload` and run on the private Python. `--force` reinstalls
the pinned toolchain.

A build needs the Darwin SDK from `Xcode.xip`, the private Swift clang and the
SDK's `ld64.lld`. Without the SDK, `idev rust build` exits with the expected
`$IDEV_HOME/.config/swiftpm/swift-sdks/darwin.artifactbundle` path.

`Cargo.toml` may set `[package.metadata.ios]` fields such as `bundle-id`,
`display-name`, `version`, `min-os`, `resources`, `features`, `entry` and
`info-plist`. The app bundle has `Info.plist`, `PkgInfo`, the executable and the
copied resources. A Tauri layout with `src-tauri/Cargo.toml` is detected too.

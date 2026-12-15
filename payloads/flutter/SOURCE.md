# Vendored source

The Flutter scripts in this directory are vendored from the pinned upstream
commit in `internal/platform/config/sources.lock`.

- apple-dev commit: `7ca15300e5e27f6b60cf9b811f9899731edac7b2`
- `build.sh` packages the Runner target's Copy Bundle Resources phase (beyond
  storyboards and asset catalogs), builds pod-only plugins through the shared
  CocoaPods layer and the xcode arm, downgrades chained-fixups symbol imports
  for weak frameworks, and strips the no-extension ghost from the extension
  plan.
- `tools/pod-plugins.py` is new in this port; it never calls the RN arm.
- `tools/xcode_settings.py` accepts `--resources`.
- `shims/xcrun` covers the SDK platforms and passes the SDK target/sysroot to
  clang; `shims/xcodebuild` delegates builds to the xcode arm.

The scripts use `$IDEV_HOME/cache/flutter`, require `DARWIN_SDK_BUNDLE`, and
run on the private Python, Git and runtime. The Flutter SDK itself is an
external prerequisite: install it and put `flutter` on `PATH` (or set
`FLUTTER`). Follow `docs/UPSTREAM.md` to port upstream changes. The
user-facing surface does not show the upstream names.

# Vendored source

The files in this directory are vendored from the pinned upstream commit in
`internal/platform/config/sources.lock`.

- apple-dev commit: `7ca15300e5e27f6b60cf9b811f9899731edac7b2`
- sweetpad: `0.1.29`, pinned by URL and SHA-256 in `sources.lock`
  (`idev.sweetpad`); the installer downloads it separately and extracts it to
  `$IDEV_HOME/xcode/sweetpad-0.1.29`.

Follow `docs/UPSTREAM.md` to port upstream changes. The user-facing surface does
not show these upstream names. `linux-bin/xcodebuild` carries one idev
adaptation: a default `-derivedDataPath` from `IDEV_XCODE_DERIVED_DATA`.

# Vendored source

The Rust scripts in this directory are vendored from the pinned apple-dev commit in
`internal/platform/config/sources.lock`.

- apple-dev commit: `7ca15300e5e27f6b60cf9b811f9899731edac7b2`
- upstream path: `rust/` (scripts only; the samples are not vendored)

idev adaptations:

- the toolchain is the private rustup under `$IDEV_HOME/rust`; the scripts never call a system rustup or cargo
- the SDK resolves from the idev private root or `DARWIN_SDK_BUNDLE`; the arm never writes the SDK
- clang, `llvm-ar` and `ld64.lld` come from the private Swift toolchain or the Darwin SDK bundle
- `bin/xcrun` is a standalone SDK shim, not a symlink into the Flutter arm
- `build.py` runs on the private Python (`tomllib` needs 3.11+)

Follow `docs/UPSTREAM.md` to port upstream changes. The user-facing surface does not show the upstream names.

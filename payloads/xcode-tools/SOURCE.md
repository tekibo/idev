# Source

Ported from the frozen apple-dev tree at `7ca15300e5e27f6b60cf9b811f9899731edac7b2`
(the `carthage/`, `xcodegen/` and `tuist/` directories added in `dd4a4aa`).

| Tool | Upstream | Version | Commit |
|---|---|---|---|
| Carthage | https://github.com/Carthage/Carthage | 0.40.0 | `e33e133a5427129b38bfb1ae18d8f56b29a93204` |
| XcodeGen | https://github.com/yonaskolb/XcodeGen | 2.49.0 | `45ad520d50c26f42b0f4e823e8dd5e18e3ae27c9` |
| Tuist (ProjectDescription only) | https://github.com/tuist/tuist | 4.218.5 | `d6ea260c244b3221900880ccfbd4a5c081c85a31` |

The versions and commits are duplicated in each `install.sh` so a payload can be
checked on its own; `internal/platform/config/sources.lock` is the idev pin and
`idev setup --xcode-tools` verifies the clone against it.

## Adaptations

- Roots come from `IDEV_XCODE_TOOLS_ROOT`; no `$HOME/.local/share/omarchy-apple-dev`.
- `swift` and `git` come from the private toolchain/runtime on PATH; the
  wrappers find the private Python by relative path.
- The xcode tools call the xcode arm (`$IDEV_HOME/xcode/bin`) instead of a
  sibling `linux-bin`; `tuist.py` sends its generated project to XcodeGen and
  writes intermediates under `Derived/idev`.
- `carthage/bin/xcrun` defers everything except Carthage's four special cases to
  the arm's `xcrun`; no dotnet arm is required.
- The patches are the upstream ones (`carthage/patches/`), unmodified.

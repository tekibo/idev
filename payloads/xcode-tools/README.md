# Xcode-tools payload

Carthage, XcodeGen and Tuist's `ProjectDescription` for the xcode arm.

`idev setup --xcode-tools` extracts this payload to
`$IDEV_HOME/xcode-tools/payload` and runs each tool's `install.sh` with the
private Swift toolchain and private git. The source commits and versions are
pinned in `internal/platform/config/sources.lock`. The generated projects build
with the xcode arm (`idev setup --xcode`, then `idev xcodebuild`).

| Tool | Version | Command |
|---|---|---|
| Carthage | 0.40.0 | `idev carthage` |
| XcodeGen | 2.49.0 | `idev xcodegen` |
| Tuist ProjectDescription | 4.218.5 | `idev tuist` |

The wrappers live in each tool's `bin/`; `idev setup --xcode-tools` links them
into `$IDEV_HOME/xcode-tools/bin`. They find the private Python and Swift under
`$IDEV_HOME` and the xcode arm's `xcodebuild`/`xcrun` at
`$IDEV_HOME/xcode/bin`. No system Swift, Python, git, or Xcode is used.

## Fixtures

- `project.yml` -> `idev xcodegen generate` -> `idev xcodebuild`.
- `Project.swift` -> `idev tuist generate` -> `idev xcodebuild` on the workspace.
- A Cartfile with a local git dependency -> `idev carthage bootstrap
  --use-xcframeworks`; Carthage resolves and checks out the dependency, builds
  its framework through the xcode arm, and the app project then builds with it.

A dependency that only ships a prebuilt binary reaches the network; the
verification matrix records that row as network-gated. The local git fixture
proves resolution and the arm build without network.

## Provenance

Ported from apple-dev `dd4a4aa` (`carthage/`, `xcodegen/`, `tuist/`), with idev
paths, private Python/Swift, and `Derived/idev` output. See `SOURCE.md`.

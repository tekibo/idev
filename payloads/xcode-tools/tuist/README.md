# Tuist projects on Linux

[Tuist](https://github.com/tuist/tuist) runs on macOS only, but a Tuist project
is Swift manifests (Project.swift, Workspace.swift,
Tuist/ProjectDescriptionHelpers) written against one plain-Swift library,
ProjectDescription. `tuist/install.sh` builds that library from the pinned Tuist
release 4.218.5 with the private Swift toolchain, and `tuist/bin/tuist generate`
does what Tuist does with it: compiles each manifest against it (helpers as
their own module), runs it with `--tuist-dump`, and reads the project from the
JSON it prints. The project is then written by XcodeGen as `<Name>.xcodeproj`,
inside `<Name>.xcworkspace`, and the xcode arm builds it.

```
idev setup --xcode --xcode-tools
cd MyApp && idev tuist generate
idev xcodebuild -workspace MyApp.xcworkspace -scheme MyApp -destination 'generic/platform=iOS Simulator' build
```

## What it carries over

Targets (products, destinations, deployment targets, Info.plist files and
Tuist's default / extended Info.plist, entitlements, source and resource globs
with excludes, asset catalogs, Icon Composer icons, localized resources,
settings, configurations and xcconfigs, pre / post build scripts, a literal
PRODUCT_NAME as the product name), dependencies on targets, Swift packages (the
project's `packages:` and Tuist/Package.swift's), frameworks, xcframeworks,
libraries and SDKs, the manifest's schemes and Tuist's automatic ones.

Not carried over yet: Tuist plugins, a workspace with several projects,
dependencies on other projects' targets, resource synthesizers, Tuist's server
features (cache, selective testing, previews). Settings defaults are XcodeGen's
presets (close to Tuist's `.recommended`, not byte-equal).

## Why not Tuist itself

Tuist's Package.swift builds its project generation for macOS only. The manifest
library is the part that defines what a project is, and it builds unchanged on
Linux.

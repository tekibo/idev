# XcodeGen on Linux

[XcodeGen](https://github.com/yonaskolb/XcodeGen) is a Swift package that builds
and runs on Linux unchanged: `install.sh` builds the pinned release 2.49.0 with
the private Swift toolchain, and `xcodegen generate` turns a `project.yml` into
the `.xcodeproj` that the xcode arm (`idev xcodebuild`) then builds.

```
idev setup --xcode --xcode-tools
cd MyApp && idev xcodegen generate
idev xcodebuild -project MyApp.xcodeproj -scheme MyApp -destination 'generic/platform=iOS Simulator' build
```

The setting presets ship as the binary's resource bundle
(`XcodeGen_XcodeGenKit.bundle`, next to it), so `settingPresets` work as on a
Mac. Local and remote Swift packages in `packages:` are resolved by Swift Build.

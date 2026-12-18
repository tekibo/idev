# NativeScript

```bash
idev setup --flow nativescript      # payload, CocoaPods layer, xcode arm
idev nativescript setup --generator # build the metadata generator now
idev nativescript prepare           # platforms/ios + generator + project fixes
idev nativescript build --simulator
idev nativescript build --device -c Release
idev nativescript doctor --json
```

`prepare [DIR]` runs the project's `node_modules/.bin/ns` (else
`npx --yes nativescript`) through the `ns` wrapper with private Node and the
CocoaPods Ruby. It builds `objc-metadata-generator` from the pinned
`NativeScript/ios` source, installs it at
`platforms/ios/internal/metadata-generator-<arch>/bin`, and types the project's
file references. `build [DIR]` runs prepare and then the xcode arm's Swift
Build: `--simulator` (default) or `--device`, `-c/--configuration` (default
Debug), `--scheme` when the project has several, and `-- XCODEBUILD_ARGS`.
`--dry-run` prints the command without running it; `setup --dry-run` prints the
payload, pins and paths.

The generator needs clang's C++ tooling headers, `libclang-cpp`, LLVM and
libxml2 headers. The private Swift toolchain is tried first; if it lacks them,
set `NATIVESCRIPT_LLVM_ROOT` or install an LLVM tree at
`$IDEV_HOME/shells/nativescript/llvm`. An explicit host `clang++` with those
development files is the documented fallback; the compiler is recorded in the
generator's `provenance.txt`. `idev nativescript doctor` reports it.

The app's runtime is the `NativeScript` binary product of the project's
`NativeScript/ios-spm` Swift package; SwiftPM resolves it during the build.
Do not add a system `ruby`, `pod`, `node` or `python3`.

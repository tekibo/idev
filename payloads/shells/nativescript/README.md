# NativeScript arm payload

Installed at `$IDEV_HOME/shells/nativescript` by `idev setup --flow nativescript`
or `idev nativescript setup`. `idev nativescript prepare` runs `prepare.sh`,
which runs the NativeScript CLI through `ns` with private Node, then builds the
metadata generator and applies `fix-project.py`. `idev nativescript build`
prepares and compiles `platforms/ios` with the xcode arm.

- `ns`: the NativeScript CLI wrapper. It preloads `ns-linux.js`, puts the xcode
  arm's `xcodebuild`, the CocoaPods Ruby (and its `xcodeproj` gem), private Node
  and private Python on `PATH`, and runs the project's `node_modules/.bin/ns`,
  else `npx --yes nativescript`.
- `ns-linux.js`: the two CLI gates on macOS (the iOS platform's `targetedOS`
  and `validate()`) and the doctor Xcode-version read.
- `build-metadata-generator.sh`: builds `objc-metadata-generator` from the
  NativeScript/ios source pin. The iOS runtime package ships only a macOS
  binary. The build uses the private Swift toolchain when it has clang's C++
  tooling headers and `libclang-cpp`, else `NATIVESCRIPT_LLVM_ROOT`, else an
  explicit host `clang++` with those development files and libxml2. The chosen
  compiler is recorded in `provenance.txt` next to the generator.
- `metadata-generator-clang22.patch`: the clang 22/23 API changes for the
  pinned source.
- `fix-project.py`: installs the Linux generator into `platforms/ios/internal`,
  types the file references the CLI's pbxproj writer leaves as
  `explicitFileType = undefined` / `lastKnownFileType = unknown`, excludes
  x86_64 from simulator builds (the Linux simulator is arm64), drops the unused
  Swift bridging header and the unused SwiftUI boot source, and keeps
  `SWIFT_VERSION` valid for Swift Build.
- `prepare.sh`: the arm entry point; run it in, or with, the app directory.

The app's runtime framework is the `NativeScript` binary product of
`NativeScript/ios-spm` `9.1.1`; the app's project resolves it as a Swift
package. The metadata generator and the CocoaPods layer are the only local
build inputs it needs.

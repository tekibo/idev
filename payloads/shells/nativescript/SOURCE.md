# Source

Ported from `omarchy-apple-dev` `32ec8dcbdf4c91f8145fa3cf987e0aed4e2bb1f8`
(`dd4a4aa` introduced the NativeScript shell):

| Upstream | idev |
|---|---|
| `shells/nativescript/ns` | `ns`; `POD_HOME` and `python3` replaced by the private CocoaPods layer and private Python, and the xcode arm and private Node/Python on `PATH` |
| `shells/nativescript/ns-linux.js` | unchanged gate patches |
| `shells/nativescript/fix-project.py` | adds the Swift bridging-header, SwiftUI boot and `SWIFT_VERSION` fixes for the private Swift clang |
| `shells/nativescript/build-metadata-generator.sh` | path, pin and compiler resolution under `$IDEV_HOME`; records `provenance.txt` |
| `shells/nativescript/metadata-generator-clang22.patch` | unchanged |
| `shells/samples/nativescript-hello` | excluded (sample) |

The metadata generator source pin is `NativeScript/ios`
`1947334ef7400d05eba37982ac21c50cda5e1688` (runtime 9.1), recorded in
`internal/platform/config/sources.lock`. The app's runtime framework comes
from `NativeScript/ios-spm` tagged by the project's `@nativescript/ios`
version; the app resolves it through SwiftPM.

The metadata generator build is a source build, not a vendored binary. It
needs a clang/LLVM development tree (the C++ tooling headers, `libclang-cpp`
and LLVM) and libxml2 headers. The private Swift 6.4.2 toolchain ships
`libclang.so` and the clang builtin headers but not the C++ tooling
development files, so the script fails closed with the exact missing pieces
instead of using an unpinned compiler. `NATIVESCRIPT_LLVM_ROOT` and
`$IDEV_HOME/shells/nativescript/llvm` are the private alternatives; an
explicit host `clang++` with those development files is the documented
external prerequisite. No package manager is invoked.

Upstream's tests, samples, receipts and compatibility evidence are excluded.

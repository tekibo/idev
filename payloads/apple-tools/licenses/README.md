# Third-party licenses

The multi-platform build downloads prebuilt archives and builds small tools
from pinned sources. The archives carry no license files, so idev ships the
texts here.

| File | Covers |
|---|---|
| `LLVM-LICENSE.TXT` | `toolset-{x86_64,aarch64}.tar.gz` from `x86sim/darwin-tools-linux-llvm` `v1.2.0-x86sim.1`: LLVM/lld 23.1.7 (`ld64.lld`, `llvm-lib`, `lipo`, `dsymutil`), Apache-2.0 WITH LLVM-exception. The archive is x86sim's patch of xtool-org 1.2.0, adding lld arm64_32 chained fixups. |
| `darwin-tools-LICENSE.md` | The `x86sim/darwin-tools-linux-llvm` build scripts and packaging, MIT. |
| `OpenAppleMacros-LICENSE.md` | `OpenAppleMacrosServer-{x86_64,aarch64}.tar.gz` from `xtool-org/OpenAppleMacros` `v1.4.1` and the fork built from `joshuaswarren/OpenAppleMacros` `cb003a17`, MIT. |
| `AssetKit-LICENSE` | `x86sim/AssetKit` `ef657de4`, used to build `actool`, MIT. |
| `LZFSE-LICENSE` | Apple's LZFSE reference implementation vendored by AssetKit in `Sources/CLZFSE`, BSD-3-Clause. |
| `swift-png-LICENSE` | `tayloraswift/swift-png` `8a0bcd4d`, linked into `actool`, Apache-2.0. |

Apple's `Xcode.xip`, the built Darwin SDK, simulator runtimes and
`DeveloperDiskImage` are never redistributed. The user supplies `Xcode.xip`.

#!/usr/bin/env python3
"""After `ns prepare ios` on Linux: make platforms/ios build with Swift Build and run on an arm64 simulator.

  fix-project.py PLATFORMS_IOS_DIR GENERATOR_BIN_DIR

- The metadata generator: internal/metadata-generator-<uname -m>/bin (what internal/nsld.sh runs at link time) becomes
  the Linux build (build-metadata-generator.sh), in place of the macOS binary the runtime package ships.
- The project file: the CLI's pbxproj writer (the `xcode` npm package) leaves `explicitFileType = undefined;`,
  `fileEncoding = undefined;` and `lastKnownFileType = unknown;` on the files it adds (plugin sources, xcframeworks,
  the launch storyboard). Xcode ignores an unknown explicit type and goes by the extension; sweetpad's project reader
  takes it literally (sources not compiled, an .xcframework copied whole), so the types are spelled out.
- internal/nativescript-build.xcconfig excludes arm64 from simulator builds on x86_64 hosts (an Intel Mac's
  simulator runs x86_64 apps); x86Sim's simulator, like Apple's on Apple silicon, runs arm64: x86_64 is excluded
  instead.
"""
import glob
import os
import platform
import re
import shutil
import sys

TYPES = {"xcframework": "wrapper.xcframework", "framework": "wrapper.framework", "a": "archive.ar",
         "bundle": "wrapper.plug-in", "m": "sourcecode.c.objc", "mm": "sourcecode.cpp.objcpp",
         "swift": "sourcecode.swift", "c": "sourcecode.c.c", "cpp": "sourcecode.cpp.cpp", "h": "sourcecode.c.h",
         "modulemap": "sourcecode.module-map", "storyboard": "file.storyboard", "xib": "file.xib",
         "xcassets": "folder.assetcatalog", "strings": "text.plist.strings", "plist": "text.plist.xml",
         "json": "text.json", "xcprivacy": "text.xml", "png": "image.png"}


def fix_pbxproj(path):
    s = open(path).read()

    def fix(m):
        line = m.group(0).replace(" explicitFileType = undefined;", "").replace(" fileEncoding = undefined;", "")
        if "lastKnownFileType = unknown;" in line:
            p = re.search(r'path = "?([^";]+)"?;', line)
            ext = p.group(1).rsplit(".", 1)[-1] if p else ""
            if ext in TYPES:
                line = line.replace("lastKnownFileType = unknown;", "lastKnownFileType = %s;" % TYPES[ext])
        return line

    s2, n = re.subn(r'^.*isa = PBXFileReference;.*(?:= undefined;|lastKnownFileType = unknown;).*$', fix, s, flags=re.M)
    if s2 != s:
        open(path + ".tmp", "w").write(s2)
        os.replace(path + ".tmp", path)
    return n


def fix_xcconfig(path):
    s = open(path).read()
    s2 = s.replace("EXCLUDED_ARCHS[sdk=iphonesimulator*] = i386 armv6 armv7 armv7s armv8 $(EXCLUDED_ARCHS_$(NATIVE_ARCH_64_BIT))",
                   "EXCLUDED_ARCHS[sdk=iphonesimulator*] = i386 armv6 armv7 armv7s armv8 x86_64")
    if s2 != s:
        open(path, "w").write(s2)
    return s2 != s


def fix_swift_bridging(ios):
    """Drop the Swift bridging header when the app has no Swift sources.

    The NativeScript project sets SWIFT_OBJC_BRIDGING_HEADER even for a pure
    Objective-C app. Swift Build then compiles an empty Swift module through
    the SDK module maps; an SDK built for a newer clang carries a module-map
    feature the private clang does not know, so the build stops before the
    Objective-C sources. Keep SWIFT_VERSION so Swift Build still has a valid
    version for the module map it generates.
    """
    if glob.glob(os.path.join(ios, "**", "*.swift"), recursive=True):
        return 0
    changed = 0
    for path in glob.glob(os.path.join(ios, "*.xcodeproj", "project.pbxproj")):
        s = open(path).read()
        lines = [line for line in s.splitlines(True)
                 if "SWIFT_OBJC_BRIDGING_HEADER" not in line]
        s2 = "".join(lines)
        if "SWIFT_VERSION" not in s2:
            s2 = s2.replace("STRIP_SWIFT_SYMBOLS = NO;",
                            "STRIP_SWIFT_SYMBOLS = NO;\n\t\t\t\tSWIFT_VERSION = 5.0;")
        if s2 != s:
            open(path + ".tmp", "w").write(s2)
            os.replace(path + ".tmp", path)
            changed += 1
    return changed


def fix_swift_boot(ios):
    """Remove the SwiftUI boot source when the project does not enable it.

    NativeScript 9 ships NativeScriptMainWindow.swift for the SwiftUI boot
    path; the project builds with NS_SWIFTUI_BOOT=0 and main.m is the entry
    point. Compiling the unused Swift file needs a clang importer newer than
    the private Swift toolchain; the Objective-C app builds and runs without
    it. The file reference stays for a user who turns the boot path on.
    """
    if "NS_SWIFTUI_BOOT=1" in "".join(
            open(p).read() for p in glob.glob(os.path.join(ios, "*.xcodeproj", "project.pbxproj"))
            + glob.glob(os.path.join(ios, "internal", "*.xcconfig"))):
        return 0
    changed = 0
    pattern = re.compile(r"^\s*[0-9A-Fa-f]+ /\* NativeScriptMainWindow\.swift in Sources \*/,\n", re.M)
    for path in glob.glob(os.path.join(ios, "*.xcodeproj", "project.pbxproj")):
        s = open(path).read()
        s2 = pattern.sub("", s)
        if s2 != s:
            open(path + ".tmp", "w").write(s2)
            os.replace(path + ".tmp", path)
            changed += 1
    return changed


def main():
    ios, gen = sys.argv[1], sys.argv[2]
    internal = os.path.join(ios, "internal")
    dst = os.path.join(internal, "metadata-generator-%s" % platform.machine(), "bin")
    if os.path.realpath(dst) != os.path.realpath(gen):
        shutil.rmtree(os.path.dirname(dst), ignore_errors=True)
        os.makedirs(os.path.dirname(dst))
        os.symlink(gen, dst)
    n = sum(fix_pbxproj(p) for p in glob.glob(os.path.join(ios, "*.xcodeproj", "project.pbxproj")))
    swift = fix_swift_bridging(ios)
    boot = fix_swift_boot(ios)
    x = os.path.join(internal, "nativescript-build.xcconfig")
    arch = os.path.isfile(x) and fix_xcconfig(x)
    print("nativescript: Linux metadata generator in %s; %d file references typed; %s; %s; %s" % (
        os.path.relpath(dst, ios), n, "simulator builds arm64" if arch else "architectures unchanged",
        "Swift bridging header removed" if swift else "Swift settings kept",
        "SwiftUI boot source not compiled" if boot else "SwiftUI boot source kept"))


if __name__ == "__main__":
    main()

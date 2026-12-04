#!/usr/bin/env python3
"""xcodebuild -create-xcframework on Linux: an .xcframework from frameworks or libraries built for several platforms,
laid out as Xcode's xcodebuild lays it out (linux-bin/xcodebuild runs this for -create-xcframework).

    xcframework.py -create-xcframework (-framework F [-debug-symbols D]... | -library L [-headers H]
                   [-debug-symbols D]...)... -output OUT.xcframework [-allow-internal-distribution]

Each binary's platform and variant come from its Mach-O LC_BUILD_VERSION (or LC_VERSION_MIN_*) and its architectures
from the Mach-O/fat/ar slices themselves, so a slice's library identifier (ios-arm64, ios-arm64_x86_64-simulator, ...)
matches Xcode's. No llvm-lipo or llvm-otool is needed.
"""
import os
import plistlib
import shutil
import struct
import sys

MH_MAGIC = 0xFEEDFACE
MH_MAGIC_64 = 0xFEEDFACF
FAT_MAGIC = 0xCAFEBABE
FAT_MAGIC_64 = 0xCAFEBABF
FAT_CIGAM = 0xBEBAFECA
FAT_CIGAM_64 = 0xBFBAFECA
LC_BUILD_VERSION = 0x32
VERSION_MIN = {0x24: "macos", 0x25: "ios", 0x2F: "tvos", 0x30: "watchos"}
# LC_BUILD_VERSION platform -> (SupportedPlatform, SupportedPlatformVariant)
PLATFORMS = {1: ("macos", None), 2: ("ios", None), 3: ("tvos", None), 4: ("watchos", None), 6: ("ios", "maccatalyst"),
             7: ("ios", "simulator"), 8: ("tvos", "simulator"), 9: ("watchos", "simulator"), 11: ("xros", None),
             12: ("xros", "simulator")}
CPU_ABI64 = 0x01000000
CPU_ARCH_ABI64_32 = 0x02000000
CPU_TYPES = {7: "x86", 0x01000007: "x86_64", 12: "arm", 0x0100000C: "arm64", 0x0200000C: "arm64_32"}
ARM_SUBTYPES = {6: "armv6", 9: "armv7", 11: "armv7s", 12: "armv7k"}
X86_SUBTYPES = {8: "x86_64h"}


def die(msg):
    sys.stderr.write(f"error: {msg}\n")
    sys.exit(64)


def arch_name(cputype, cpusubtype):
    subtype = cpusubtype & 0x00FFFFFF
    name = CPU_TYPES.get(cputype)
    if name == "x86_64" and subtype in X86_SUBTYPES:
        return X86_SUBTYPES[subtype]
    if name == "arm":
        return ARM_SUBTYPES.get(subtype, "arm")
    if name == "arm64" and subtype == 2:
        return "arm64e"
    return name or f"cpu{cputype:#x}"


def macho_slice(data, offset, size):
    """(architectures, platform, variant) for one thin Mach-O image at offset."""
    if size < 28:
        return None
    magic = struct.unpack_from("<I", data, offset)[0]
    if magic not in (MH_MAGIC, MH_MAGIC_64):
        return None
    header = 32 if magic == MH_MAGIC_64 else 28
    cputype, cpusubtype, _filetype, ncmds = struct.unpack_from("<iiII", data, offset + 4)
    arch = arch_name(cputype, cpusubtype)
    if header + ncmds * 8 > size:
        return None
    platform = variant = None
    cursor = header
    for _index in range(ncmds):
        if cursor + 8 > size:
            break
        cmd, cmdsize = struct.unpack_from("<II", data, offset + cursor)
        if cmdsize < 8:
            break
        body = offset + cursor
        if cmd == LC_BUILD_VERSION and cmdsize >= 24:
            number = struct.unpack_from("<I", data, body + 8)[0]
            platform, variant = PLATFORMS.get(number, (None, None))
        elif cmd in VERSION_MIN:
            platform = VERSION_MIN[cmd]
            variant = "simulator" if platform != "macos" and arch in ("x86_64", "i386") else None
        cursor += cmdsize
    return arch, platform, variant


def ar_slices(data):
    """(architectures, platform, variant) for the Mach-O members of an ar archive."""
    if not data.startswith(b"!<arch>\n"):
        return None
    found, platforms = [], set()
    offset = 8
    while offset + 60 <= len(data):
        header = data[offset:offset + 60]
        if header[58:60] != b"`\n":
            break
        name = header[:16].decode("utf-8", "replace").strip()
        size = int(header[48:58].decode("utf-8", "replace").strip() or "0")
        body = offset + 60
        member_name = name
        if name.startswith("#1/"):
            length = int(name[3:])
            member_name = data[body:body + length].rstrip(b"\0").decode("utf-8", "replace")
            body += length
            size -= length
        if member_name != "__.SYMDEF" and member_name != "__.SYMDEF SORTED" and not member_name.startswith("__.SYMDEF"):
            found_slice = macho_slice(data, body, size)
            if found_slice:
                found.append(found_slice[0])
                if found_slice[1]:
                    platforms.add(found_slice[1:])
        end = body + size
        offset = end + (end & 1)
    if not found:
        return None
    if len(platforms) > 1:
        die(f"an archive holds objects for several platforms: {sorted(platforms)}")
    platform, variant = platforms.pop() if platforms else (None, None)
    return sorted(set(found), key=arch_sort), platform, variant


def arch_sort(arch):
    return (arch != "arm64", arch)


def binary_slices(binary):
    """[(arch, platform, variant)] for a Mach-O, fat Mach-O or static archive."""
    try:
        data = open(binary, "rb").read()
    except OSError as error:
        die(f"{binary}: {error}")
    if data.startswith(b"!<arch>\n"):
        found = ar_slices(data)
        if not found:
            die(f"{binary}: no Mach-O objects")
        return [(arch, found[1], found[2]) for arch in found[0]]
    if len(data) < 8:
        die(f"{binary}: not a Mach-O binary")
    magic, count = struct.unpack_from(">II", data, 0)
    if magic in (FAT_MAGIC, FAT_MAGIC_64, FAT_CIGAM, FAT_CIGAM_64):
        wide = magic in (FAT_MAGIC_64, FAT_CIGAM_64)
        endian = "<" if magic in (FAT_CIGAM, FAT_CIGAM_64) else ">"
        if count == 0 or count > 64:
            die(f"{binary}: bad fat header")
        slices = []
        entry = 32 if wide else 20
        for index in range(count):
            start = 8 + index * entry
            if start + entry > len(data):
                die(f"{binary}: truncated fat header")
            if wide:
                _cpu, _sub, offset, size = struct.unpack_from(endian + "iiQQ", data, start)
            else:
                _cpu, _sub, offset, size = struct.unpack_from(endian + "iiII", data, start)
            found = macho_slice(data, offset, size)
            if not found:
                die(f"{binary}: fat slice {index} is not a Mach-O image")
            slices.append(found)
        if len({s[1:] for s in slices}) > 1:
            die(f"{binary}: slices are for several platforms; pass one framework per platform")
        return sorted(slices, key=lambda s: arch_sort(s[0]))
    found = macho_slice(data, 0, len(data))
    if not found:
        die(f"{binary}: not a Mach-O binary")
    return [found]


def framework_binary(fw):
    name = os.path.splitext(os.path.basename(fw.rstrip("/")))[0]
    info = None
    for path in (os.path.join(fw, "Info.plist"), os.path.join(fw, "Resources/Info.plist"),
                 os.path.join(fw, "Versions/A/Resources/Info.plist")):
        if os.path.isfile(path):
            with open(path, "rb") as handle:
                info = plistlib.load(handle)
            break
    exe = (info or {}).get("CFBundleExecutable", name)
    for rel in (exe, f"Versions/A/{exe}"):
        if os.path.isfile(os.path.join(fw, rel)):
            return rel
    die(f"{fw}: no executable {exe}")


def main(argv):
    items, out = [], None
    index = 0
    while index < len(argv):
        arg = argv[index]
        if arg in ("-framework", "-library"):
            items.append({"kind": arg[1:], "path": os.path.abspath(argv[index + 1]), "symbols": [], "headers": None})
            index += 2
        elif arg == "-debug-symbols":
            if not items:
                die("-debug-symbols must follow a -framework or -library")
            items[-1]["symbols"].append(os.path.abspath(argv[index + 1]))
            index += 2
        elif arg == "-headers":
            if not items or items[-1]["kind"] != "library":
                die("-headers must follow a -library")
            items[-1]["headers"] = os.path.abspath(argv[index + 1])
            index += 2
        elif arg == "-output":
            out = os.path.abspath(argv[index + 1])
            index += 2
        elif arg in ("-create-xcframework", "-allow-internal-distribution"):
            index += 1
        else:
            die(f"unknown argument {arg}")
    if not items or not out:
        die("-create-xcframework needs at least one -framework or -library and -output")
    if not out.endswith(".xcframework"):
        die("the -output path must end in .xcframework")
    if os.path.exists(out):
        die(f"the path does not point to a valid location: {out} already exists")
    os.makedirs(out)
    libs = []
    for item in items:
        src = item["path"].rstrip("/")
        rel_bin = framework_binary(src) if item["kind"] == "framework" else ""
        binary = os.path.join(src, rel_bin) if rel_bin else src
        slices = binary_slices(binary)
        arch_list = [s[0] for s in slices]
        plat, variant = slices[0][1], slices[0][2]
        if not plat:
            die(f"{binary}: no platform in its load commands")
        ident = f"{plat}-{'_'.join(arch_list)}" + (f"-{variant}" if variant else "")
        if any(lib["LibraryIdentifier"] == ident for lib in libs):
            die(f"both {src} and another item represent two equivalent library definitions ({ident})")
        dest = os.path.join(out, ident)
        os.makedirs(dest)
        name = os.path.basename(src)
        if os.path.isdir(src):
            shutil.copytree(src, os.path.join(dest, name), symlinks=True)
        else:
            shutil.copy2(src, os.path.join(dest, name))
        lib = {"LibraryIdentifier": ident, "LibraryPath": name, "SupportedArchitectures": arch_list,
               "SupportedPlatform": plat}
        lib["BinaryPath"] = f"{name}/{rel_bin}" if rel_bin else name
        if variant:
            lib["SupportedPlatformVariant"] = variant
        if item["headers"]:
            shutil.copytree(item["headers"], os.path.join(dest, "Headers"), symlinks=True)
            lib["HeadersPath"] = "Headers"
        for sym in item["symbols"]:
            if sym.endswith(".dSYM"):
                sub = "dSYMs"
            elif sym.endswith(".bcsymbolmap"):
                sub = "BCSymbolMaps"
            else:
                die(f"{sym}: debug symbols must be a .dSYM or a .bcsymbolmap")
            os.makedirs(os.path.join(dest, sub), exist_ok=True)
            target = os.path.join(dest, sub, os.path.basename(sym))
            if os.path.isdir(sym):
                shutil.copytree(sym, target, symlinks=True)
            else:
                shutil.copy2(sym, target)
            lib.setdefault("DebugSymbolsPath" if sub == "dSYMs" else "BitcodeSymbolMapsPath", sub)
        libs.append(lib)
    with open(os.path.join(out, "Info.plist"), "wb") as handle:
        plistlib.dump({"AvailableLibraries": sorted(libs, key=lambda lib: lib["LibraryIdentifier"]),
                       "CFBundlePackageType": "XFWK", "XCFrameworkFormatVersion": "1.0"}, handle)
    print(f"xcframework successfully written out to: {out}")
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))

#!/usr/bin/env python3
"""Portable otool for the Flutter shims (no llvm-otool required).

Supported on thin or fat Mach-O:
  -l           every load command, with dylib and rpath names
  -D           the install name (LC_ID_DYLIB)
  -L           the install name and every linked library
  -archs       architectures in the file

Anything else is refused: the Flutter build only needs these. When the host
has llvm-otool the shim prefers it.
"""
import struct
import sys

CPU = {0x0100000C: "arm64", 0x01000007: "x86_64", 0x0200000C: "arm64e"}
FAT, FAT64 = 0xCAFEBABE, 0xCAFEBABF
LC_LOAD_DYLIB, LC_ID_DYLIB, LC_LOAD_WEAK_DYLIB, LC_REEXPORT_DYLIB = 0xC, 0xD, 0x80000018, 0x8000001F
LC_LOAD_UPWARD_DYLIB, LC_RPATH, LC_LAZY_LOAD_DYLIB = 0x80000023, 0x8000001C, 0x20
DYLIB_CMDS = (LC_LOAD_DYLIB, LC_ID_DYLIB, LC_LOAD_WEAK_DYLIB, LC_REEXPORT_DYLIB,
              LC_LOAD_UPWARD_DYLIB, LC_LAZY_LOAD_DYLIB)

NAMES = {
    0x1: "LC_SEGMENT", 0x2: "LC_SYMTAB", 0x3: "LC_SYMSEG", 0x4: "LC_THREAD", 0x5: "LC_UNIXTHREAD",
    0x6: "LC_LOADFVMLIB", 0x7: "LC_IDFVMLIB", 0x8: "LC_IDENT", 0x9: "LC_FVMFILE", 0xA: "LC_PREPAGE",
    0xB: "LC_DYSYMTAB", LC_LOAD_DYLIB: "LC_LOAD_DYLIB", LC_ID_DYLIB: "LC_ID_DYLIB",
    0xE: "LC_LOAD_DYLINKER", 0xF: "LC_ID_DYLINKER", 0x10: "LC_PREBOUND_DYLIB",
    0x11: "LC_ROUTINES", 0x12: "LC_SUB_FRAMEWORK", 0x13: "LC_SUB_UMBRELLA", 0x14: "LC_SUB_CLIENT",
    0x15: "LC_SUB_LIBRARY", 0x16: "LC_TWOLEVEL_HINTS", 0x17: "LC_PREBIND_CKSUM",
    LC_LOAD_WEAK_DYLIB: "LC_LOAD_WEAK_DYLIB", 0x19: "LC_SEGMENT_64", 0x1A: "LC_ROUTINES_64",
    0x1B: "LC_UUID", LC_RPATH: "LC_RPATH", 0x1D: "LC_CODE_SIGNATURE", 0x1E: "LC_SEGMENT_SPLIT_INFO",
    LC_REEXPORT_DYLIB: "LC_REEXPORT_DYLIB", 0x20: "LC_LAZY_LOAD_DYLIB", 0x21: "LC_ENCRYPTION_INFO",
    0x22: "LC_DYLD_INFO", 0x23: "LC_LOAD_UPWARD_DYLIB", 0x24: "LC_VERSION_MIN_MACOSX",
    0x25: "LC_VERSION_MIN_IPHONEOS", 0x26: "LC_FUNCTION_STARTS", 0x27: "LC_DYLD_ENVIRONMENT",
    0x28: "LC_MAIN", 0x29: "LC_DATA_IN_CODE", 0x2A: "LC_SOURCE_VERSION", 0x2B: "LC_DYLIB_CODE_SIGN_DRS",
    0x2C: "LC_ENCRYPTION_INFO_64", 0x2D: "LC_LINKER_OPTION", 0x2E: "LC_LINKER_OPTIMIZATION_HINT",
    0x2F: "LC_VERSION_MIN_TVOS", 0x30: "LC_VERSION_MIN_WATCHOS", 0x31: "LC_NOTE",
    0x32: "LC_BUILD_VERSION", 0x80000022: "LC_DYLD_INFO_ONLY",
}


def fat_slices(data):
    magic = struct.unpack_from(">I", data, 0)[0]
    if magic in (FAT, FAT64):
        n = struct.unpack_from(">I", data, 4)[0]
        out = []
        for i in range(n):
            if magic == FAT:
                cpu, _sub, off, size, _align = struct.unpack_from(">iiIII", data, 8 + 20 * i)
            else:
                cpu, _sub, off, size, _align = struct.unpack_from(">iiQQI", data, 8 + 32 * i)
            out.append((cpu & 0xFFFFFFFF, off, size))
        return out
    if struct.unpack_from("<I", data, 0)[0] in (0xFEEDFACF, 0xFEEDFACE):
        return [(struct.unpack_from("<i", data, 4)[0] & 0xFFFFFFFF, 0, len(data))]
    return []


def thin_slice(data):
    """The arm64 slice (or the first one) of a thin or fat file."""
    slices = fat_slices(data)
    for cpu, off, size in slices:
        if cpu == 0x0100000C:
            return data[off:off + size]
    if slices:
        _cpu, off, size = slices[0]
        return data[off:off + size]
    return data


def commands(slice_data):
    ncmds = struct.unpack_from("<I", slice_data, 16)[0]
    off = 32
    for _ in range(ncmds):
        cmd, size = struct.unpack_from("<II", slice_data, off)
        yield cmd, slice_data[off:off + size]
        off += size


def name_at(blob, offset):
    return blob[offset:].split(b"\0", 1)[0].decode()


def main(argv):
    flags = [a for a in argv if a.startswith("-")]
    files = [a for a in argv if not a.startswith("-")]
    if not files:
        sys.exit("otool: usage: otool -l|-D|-L|-archs FILE...")
    if flags not in (["-l"], ["-D"], ["-L"], ["-archs"]):
        sys.exit("otool: unsupported arguments: " + " ".join(argv))
    for path in files:
        with open(path, "rb") as f:
            data = f.read()
        if flags == ["-archs"]:
            print(" ".join(CPU.get(cpu, f"cpu{cpu:#x}") for cpu, _o, _s in fat_slices(data)))
            continue
        sl = thin_slice(data)
        print(f"{path}:")
        for cmd, blob in commands(sl):
            if flags == ["-D"] and cmd != LC_ID_DYLIB:
                continue
            if flags == ["-L"] and cmd not in DYLIB_CMDS:
                continue
            print("cmd " + NAMES.get(cmd, f"0x{cmd:x}"))
            print("cmdsize " + str(struct.unpack_from("<I", blob, 4)[0]))
            if cmd in DYLIB_CMDS:
                print("\tname " + name_at(blob, struct.unpack_from("<I", blob, 8)[0]) +
                      " (offset 0)")
            elif cmd == LC_RPATH:
                print("\tpath " + name_at(blob, struct.unpack_from("<I", blob, 8)[0]) +
                      " (offset 12)")


main(sys.argv[1:])

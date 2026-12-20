#!/usr/bin/env python3
"""Minimal Mach-O reader for the One arm's shims.

One's iOS build takes two answers from Apple's command line tools that LLVM's
equivalents spell differently:

  xcrun dwarfdump --uuid FILE   the UUID line of an executable or dSYM
  xcrun nm -n -m FILE          the non-external symbols in __BUN,__bun, whose
                               offsets are the AOT program's symbol receipt

Reading the Mach-O headers directly gives both in Apple's format, on Linux,
without depending on how llvm-dwarfdump or llvm-nm print.

    macho.py uuid FILE      UUID: XXXXXXXX-XXXX-XXXX-XXXX-XXXXXXXXXXXX (arm64) FILE
    macho.py symbols FILE   <16 hex digits> (__BUN,__bun) non-external <name>
"""
import struct
import sys

LC_SEGMENT_64 = 0x19
LC_SYMTAB = 0x2
LC_UUID = 0x1B
N_EXT = 0x01
N_TYPE = 0x0E
N_SECT = 0x0E
N_STAB = 0xE0
MH_MAGIC_64 = 0xFEEDFACF
CPU_TYPE_ARM64 = 0x0100000C


def read(path):
    """(bytes, uuid, [(segname, sectname, addr, size, offset)], (symoff, nsyms, stroff, strsize))"""
    with open(path, "rb") as f:
        data = f.read()
    if len(data) < 32 or struct.unpack_from("<I", data, 0)[0] != MH_MAGIC_64:
        raise SystemExit(f"{path}: not a 64-bit Mach-O file")
    cputype = struct.unpack_from("<i", data, 4)[0]
    if cputype != CPU_TYPE_ARM64:
        raise SystemExit(f"{path}: not arm64 (cputype {cputype:#x})")
    ncmds = struct.unpack_from("<I", data, 16)[0]
    at = 32
    uuid = None
    sections = []
    symtab = None
    for _ in range(ncmds):
        if at + 8 > len(data):
            raise SystemExit(f"{path}: truncated load commands")
        cmd, size = struct.unpack_from("<II", data, at)
        if size < 8 or at + size > len(data):
            raise SystemExit(f"{path}: invalid load command")
        if cmd == LC_UUID:
            uuid = data[at + 8:at + 24]
        elif cmd == LC_SEGMENT_64:
            nsects = struct.unpack_from("<I", data, at + 64)[0]
            p = at + 72
            for _ in range(nsects):
                sectname = data[p:p + 16].split(b"\0")[0].decode("utf-8", "replace")
                segname = data[p + 16:p + 32].split(b"\0")[0].decode("utf-8", "replace")
                addr, sect_size, offset = struct.unpack_from("<QQI", data, p + 32)
                sections.append((segname, sectname, addr, sect_size, offset))
                p += 80
        elif cmd == LC_SYMTAB:
            symtab = struct.unpack_from("<IIII", data, at + 8)
        at += size
    return data, uuid, sections, symtab


def uuid_text(raw):
    h = raw.hex().upper()
    return f"{h[0:8]}-{h[8:12]}-{h[12:16]}-{h[16:20]}-{h[20:32]}"


def bun_symbols(data, sections, symtab):
    """[(address, name)] of the non-external symbols in __BUN,__bun, sorted by address"""
    index = next(
        (i + 1 for i, (seg, sec, *_rest) in enumerate(sections) if seg == "__BUN" and sec == "__bun"),
        None,
    )
    if index is None or symtab is None:
        return []
    symoff, nsyms, stroff, strsize = symtab
    end = stroff + strsize
    out = []
    for i in range(nsyms):
        strx, ntype, nsect, _desc, value = struct.unpack_from("<IBBHQ", data, symoff + 16 * i)
        if ntype & N_STAB:
            continue
        if (ntype & N_TYPE) != N_SECT or nsect != index or (ntype & N_EXT):
            continue
        at = stroff + strx
        if at >= end:
            continue
        name = data[at:end].split(b"\0")[0].decode("utf-8", "replace")
        out.append((value, name))
    return sorted(out)


def main(argv):
    if len(argv) != 3 or argv[1] not in ("uuid", "symbols"):
        raise SystemExit(__doc__.strip().splitlines()[-2].strip() + "\n" + __doc__.strip().splitlines()[-1].strip())
    data, uuid, sections, symtab = read(argv[2])
    if argv[1] == "uuid":
        if uuid is None:
            raise SystemExit(f"{argv[2]}: no LC_UUID")
        print(f"UUID: {uuid_text(uuid)} (arm64) {argv[2]}")
    else:
        for address, name in bun_symbols(data, sections, symtab):
            print(f"{address:016x} (__BUN,__bun) non-external {name}")
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv))

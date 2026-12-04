package darwin

const patchPlatformScript = `
import json
import os
import plistlib
import re
import sys

bundle = sys.argv[1]
swift_root = sys.argv[2]
platforms_dir = os.path.join(bundle, "Developer/Platforms")
platforms = sorted(
    name for name in os.listdir(platforms_dir)
    if name.endswith(".platform") and os.path.isdir(os.path.join(platforms_dir, name))
) if os.path.isdir(platforms_dir) else []

for platform_name in platforms:
    path = os.path.join(platforms_dir, platform_name, "Info.plist")
    if not os.path.isfile(path):
        continue
    raw = open(path, "rb").read()
    data = plistlib.loads(raw)
    props = data.setdefault("DefaultProperties", {})
    if props.get("STRINGS_FILE_INPUT_ENCODING") == "utf-8":
        continue
    props["STRINGS_FILE_INPUT_ENCODING"] = "utf-8"
    fmt = plistlib.FMT_BINARY if raw.startswith(b"bplist00") else plistlib.FMT_XML
    with open(path + ".tmp", "wb") as handle:
        plistlib.dump(data, handle, fmt=fmt)
    os.replace(path + ".tmp", path)
`

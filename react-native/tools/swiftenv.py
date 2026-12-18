"""Private toolchain paths shared by the Expo arm helpers."""

from __future__ import annotations

import os
import shutil


def swift_bin() -> str:
    value = os.environ.get("IDEV_SWIFT_BIN", "")
    if value:
        return value
    swift = shutil.which("swift")
    return os.path.dirname(os.path.realpath(swift)) if swift else ""


def swift_include() -> str:
    value = os.environ.get("IDEV_SWIFT_INTEROP_INCLUDE", "")
    if value:
        return value
    binary = swift_bin()
    if not binary:
        return ""
    return os.path.normpath(os.path.join(binary, "..", "include"))


def apple_tools_root() -> str:
    return os.environ.get("IDEV_APPLE_TOOLS", os.environ.get("I_DEV_APPLE_TOOLS", ""))


def sdk_bundle() -> str:
    return os.environ.get("DARWIN_SDK_BUNDLE", "")

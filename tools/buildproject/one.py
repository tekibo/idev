"""One apps, built by the One arm (one/build.sh).

  one   one/build.sh [--device] DIR

One builds its own native app (clang/swiftc against the Xcode SDK); this module
only turns build-project's arguments into the arm's command. The iOS Simulator
is the default; --device builds for an iPhone. One's native builds are release
builds, so --release changes nothing and says so.
"""
from pathlib import Path

from . import detect
from .common import FORK, fail, say, stream


def build(d, platform, device, release):
    d = Path(d)
    if platform != "ios":
        fail(f"{d}: One apps build for iOS here (the One arm covers the iOS Simulator and iPhone); this phone runs {platform}")
    if release:
        say("== One native builds are release builds; --release changes nothing")
    cmd = ["bash", str(FORK / "one/build.sh")]
    if device:
        cmd.append("--device")
    cmd.append(str(d))
    rc = stream(cmd, d)
    if rc != 0:
        fail(f"build failed (exit {rc})")
    app = detect.one_last_app(d)
    if app is None:
        fail("the build wrote no .app under .one/native")
    return app

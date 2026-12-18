"""React Native and Expo apps: the iOS project from `expo prebuild` (or the app's own ios/), its pods from
`pod install` (cocoapods/install.sh), then the build: the Expo arm's engine (react-native/, when
react-native/setup.sh has built it) via its xcodebuild shim, else tools/xcbuild.py (the CocoaPods
workspace built on Linux)."""
import os
from pathlib import Path

from . import detect
from .common import FORK, env_with, fail, pod, say, setup_hint, step, stream


def omarchy_home():
    """Contained root ($IDEV_HOME, else $IDEV_HOME), else the real home (legacy layout)."""
    return Path(os.environ.get("IDEV_HOME") or os.environ.get("IDEV_HOME") or Path.home() / ".local/share/idev")


def package_manager(d):
    """The JavaScript package manager the app uses (its lock file)"""
    d = Path(d)
    if (d / "yarn.lock").exists():
        return "yarn"
    if (d / "pnpm-lock.yaml").exists():
        return "pnpm"
    if (d / "bun.lock").exists() or (d / "bun.lockb").exists():
        return "bun"
    return "npm"


def workspace(d):
    """The ios/ workspace pod install made: (ios dir, workspace, scheme)"""
    ios = Path(d) / "ios"
    ws = next((p for p in detect._entries(ios) if p.suffix == ".xcworkspace"), None)
    return (ios, ws, ws.stem) if ws else None


def _bytes(p):
    try:
        return Path(p).read_bytes()
    except OSError:
        return None


def prepare(d, kind):
    """node_modules, ios/ (expo prebuild), pods: what the build needs, done when missing or out of date"""
    d = Path(d)
    if not (d / "node_modules").is_dir():
        pm = package_manager(d)
        step([pm, "install"], d, f"{pm} install")
    if kind == "expo" and not (d / "ios").is_dir():
        step(["npx", "expo", "prebuild", "--platform", "ios", "--no-install"], d, "expo prebuild --platform ios",
             env=env_with(CI="1"))
    ios = d / "ios"
    if not (ios / "Podfile").exists():
        fail(f"{d}: no ios/Podfile (a React Native app has one; Expo makes one with expo prebuild)")
    lock = _bytes(ios / "Podfile.lock")
    manifest = _bytes(ios / "Pods/Manifest.lock")
    stale = (lock is None or lock != manifest
             or detect._mtime(ios / "Podfile") > detect._mtime(ios / "Pods/Manifest.lock") or workspace(d) is None)
    if stale:
        p = pod()
        if not p:
            fail(f"CocoaPods is not installed: {setup_hint('cocoapods')}")
        step([p, "install"], ios, "pod install")


def _engine_bin():
    """The Expo/React Native engine binary (react-native/setup.sh installs it), or None."""
    p = os.environ.get("EXPO_BUILD_BIN")
    if p and Path(p).is_file():
        return p
    roots = [x for x in (os.environ.get("IDEV_HOME"), os.environ.get("IDEV_HOME")) if x]
    for root in roots:
        cand = Path(root) / "bin/expo-build-bin"
        if cand.is_file():
            return str(cand)
    cand = FORK / "react-native/engine/.build/release/expo-build"
    return str(cand) if cand.is_file() else None


def _sdk_bundle():
    """The registered Darwin SDK bundle, for the Expo engine's Developer dir."""
    b = os.environ.get("DARWIN_SDK_BUNDLE")
    if b:
        return b
    cands = []
    if os.environ.get("IDEV_HOME") or os.environ.get("IDEV_HOME"):
        cands.append(omarchy_home() / ".config/swiftpm/swift-sdks/darwin.artifactbundle")
    if os.environ.get("XDG_CONFIG_HOME"):
        cands.append(Path(os.environ["XDG_CONFIG_HOME"]) / "swiftpm/swift-sdks/darwin.artifactbundle")
    cands.append(Path.home() / ".swiftpm/swift-sdks/darwin.artifactbundle")
    for c in cands:
        if c.is_dir():
            return str(c)
    return ""


def build(d, kind, device, release):
    """Simulator (or device: sdk iphoneos) build of a React Native / Expo app: the .app"""
    prepare(d, kind)
    w = workspace(d)
    if not w:
        fail("no .xcworkspace in ios/ after pod install")
    ios, ws, scheme = w
    sdk = "iphoneos" if device else "iphonesimulator"
    cfg = "Release" if release else "Debug"
    say(f"== build {scheme} ({sdk}, {cfg})")
    apps = []

    def line(l):
        if l.startswith("app: "):
            apps.append(Path(l[len("app: "):].strip()))
        # ld64.lld says this for every image; it is not news
        return "does not support linking for platform" not in l

    engine = _engine_bin()
    if engine:
        # The Expo arm's xcodebuild shim: PIF generation + the Swift Build
        # engine (react-native/), in place of the ninja xcbuild.py route.
        rn = FORK / "react-native"
        env = env_with(
            PATH=f"{rn}/bin:{os.environ.get('PATH', '')}",
            IDEV_RN_PLATFORM=sdk,
            EXPO_BUILD_BIN=engine,
            DARWIN_SDK_BUNDLE=_sdk_bundle(),
        )
        rc = stream([str(rn / "bin/xcodebuild"), "-workspace", str(ws), "-scheme", scheme,
                     "-sdk", sdk, "-configuration", cfg], ios, env, line)
        if rc != 0:
            fail(f"the build failed (exit {rc})")
        if not apps:
            for cand in sorted((ios / "build/DerivedData/Build/Products").glob(f"{cfg}-*/**/*.app")):
                apps.append(cand)
    else:
        cmd = ["python3", FORK / "tools/xcbuild.py", "-workspace", ws, "-scheme", scheme, "-sdk", sdk, "-configuration", cfg]
        if "XCBUILD_JOBS" not in os.environ:
            cmd += ["-jobs", "4"]
        rc = stream(cmd, ios, None, line)
        if rc != 0:
            fail(f"the build failed (exit {rc})")
    if not apps:
        fail("the build named no .app")
    return apps[-1]

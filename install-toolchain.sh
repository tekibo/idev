#!/usr/bin/env bash
# Install the iOS-on-Linux toolchain, AUR-free and self-contained.
#
# This is the contained rewrite of the upstream installer: no package manager
# is ever invoked. System packages are probed first (present ones are used
# from the host); only missing ones are listed, and only the selected ones
# (OMARCHY_CONTAIN="git zip ...", or the interactive prompt) are installed
# contained under $OMARCHY_HOME (or $IDEV_HOME) from contained-packages.tsv.
# Swift and Python are pinned self-contained installs. With neither
# OMARCHY_HOME nor IDEV_HOME set, paths fall back to the legacy $HOME layout.
# Safe to re-run: pieces already in place are skipped. --dry-run prints the
# probe and plan without writing.
#
# Mode (what supplies the iOS build files):
#   --mode full       the SDK from an Xcode download (the default)
#   --mode no-xcode   no Xcode download: link stubs and headers from your iPhone or from Apple's public iOS
#                     update download (sdk-free/README.md)
# The choice also comes from OMARCHY_APPLE_MODE, from $OMARCHY_HOME/.config/omarchy-apple-dev/mode (the last run), or from a
# prompt when run from a terminal. Without a terminal and without a choice it is full.
set -euo pipefail

# Put the active toolchain's own bin dir (clang, lldb) first on PATH. swift-bin
# 6.3 used /usr/lib/swift/bin, 6.4 uses /usr/lib/swift/usr/bin, mise its own
# tree, so derive it from the swift on PATH. A system clang of another version
# breaks SwiftUI builds against the SDK (FINDINGS.md item 5).
toolchain_first_on_path() {
  PATH="$(dirname "$(readlink -f "$(command -v swift)")"):$PATH"
  export PATH
}

# Xcode major whose bundled Swift matches the toolchain (FINDINGS.md 16, 22).
matching_xcode() {
  case "$(swift --version 2>/dev/null)" in
    *"Swift version 6.4"*) echo 27 ;;
    *"Swift version 6.3"*) echo 26 ;;
    *) echo "whose Swift matches $(swift --version 2>/dev/null | head -n1)" ;;
  esac
}

# Contained root: with OMARCHY_HOME (or IDEV_HOME) set, every install path
# below stays under it instead of scattering across $HOME. Unset keeps the
# legacy $HOME layout exactly.
if [ -n "${OMARCHY_HOME:-}" ] || [ -n "${IDEV_HOME:-}" ]; then OMARCHY_CONTAINED=1; fi
OMARCHY_HOME="${OMARCHY_HOME:-${IDEV_HOME:-$HOME}}"
O_BIN="$HOME/.local/bin"; O_LIB="$HOME/.local/lib"
if [ -n "${OMARCHY_CONTAINED:-}" ]; then O_BIN="$OMARCHY_HOME/bin"; O_LIB="$OMARCHY_HOME/lib"; fi
export OMARCHY_HOME

VENV="$OMARCHY_HOME/pymobile3-venv"
SDK_SRC="${SDK_SRC:-$OMARCHY_HOME/xcode-apple-sdk-src}"
SDK_CACHE="${SDK_CACHE:-$OMARCHY_HOME/.cache/xtool}"

# pymobiledevice3 venv helpers. The venv is built from the interpreter the
# current shell resolves, never from a mise/asdf "latest" symlink: a symlink
# moves on every toolchain update and strands the packages inside the venv.
venv_healthy() {
  [ -x "$VENV/bin/python" ] && "$VENV/bin/python" -c 'import cryptography, pymobiledevice3' >/dev/null 2>&1
}

venv_create() {
  local py=""
  # Contained preference: the installer stages below put a pinned portable
  # Python at $OMARCHY_HOME/python; a healthy venv is built from it, never a
  # mise/asdf symlink that moves under the venv.
  if [ -x "$OMARCHY_HOME/python/bin/python3" ]; then
    py=$(readlink -f "$OMARCHY_HOME/python/bin/python3")
  elif command -v python3 >/dev/null; then
    py=$("$(command -v python3)" -c 'import os,sys; print(os.path.realpath(sys.executable))')
  else
    echo "python3 not found on PATH. Install python, then re-run." >&2
    return 1
  fi
  echo "venv python: $py ($("$py" --version 2>&1))"
  "$py" -m venv "$VENV"
  "$VENV/bin/pip" install pymobiledevice3
  "$VENV/bin/pip" show pymobiledevice3 | sed -n 's/^Version: /pymobiledevice3 /p'
}

venv_path_ok() { # the raw string and the resolved path must both sit under HOME
  local home
  case "$1" in "$HOME"/?*) ;; *) return 1 ;; esac
  home=$(readlink -f -- "$HOME") || return 1
  case "$(readlink -f -- "$1" 2>/dev/null)" in "$home"/?*) ;; *) return 1 ;; esac
}

venv_reset() { # rm only after the guard passes; then rebuild and reinstall
  if ! venv_path_ok "$VENV"; then
    echo "refusing to remove '$VENV': not a non-empty absolute path under \$HOME" >&2
    return 1
  fi
  rm -rf -- "$VENV"
  venv_create
}

venv_ensure() { # step 4 and --repair both land here: a healthy venv stays
  if venv_healthy; then
    echo "venv ok: $VENV"
    return 0
  fi
  venv_reset
}

# Register the SDK bundle at $1 into whatever toolchain is first on PATH.
# swift sdk install refuses to overwrite an existing bundle, so clear it first.
sdk_install_from() {
  swift sdk remove darwin >/dev/null 2>&1 || true
  "$O_BIN/xtool" sdk install "$1"
}

REPO_DIR=$(dirname "$(readlink -f "$0")")
. "$REPO_DIR/tools/sdk-state.sh"
# SwiftPM keeps Swift SDKs under $XDG_CONFIG_HOME/swiftpm when XDG_CONFIG_HOME is
# set (it is in an Omarchy desktop terminal), else under ~/.swiftpm. In
# contained mode the default is $OMARCHY_HOME/.config/swiftpm instead.
if [ -n "${XDG_CONFIG_HOME:-}" ]; then
  DARWIN_SDK_BUNDLE="$XDG_CONFIG_HOME/swiftpm/swift-sdks/darwin.artifactbundle"
elif [ -n "${OMARCHY_CONTAINED:-}" ]; then
  DARWIN_SDK_BUNDLE="$OMARCHY_HOME/.config/swiftpm/swift-sdks/darwin.artifactbundle"
else
  DARWIN_SDK_BUNDLE="$HOME/.swiftpm/swift-sdks/darwin.artifactbundle"
fi

# Shallow-fetch one commit of a repo into a cache dir (kept; the build reuses it).
fetch_commit() { # repo sha dir
  if [ ! -d "$3/.git" ]; then
    git init -q "$3"
    git -C "$3" fetch -q --depth 1 "$1" "$2"
    git -C "$3" checkout -q FETCH_HEAD
  fi
}

# xtool main at a2875dd (after 1.24.0: the provider user-agent correction xtool-org/xtool#406,
# the stdin fix #375, the profile fix #430, #422, and #432, which keeps the release build from
# crashing the compiler since #389, xtool-org/xtool#431) plus the fork's own packaging/build-server
# fixes, carried in the fork only (upstream #290-#293 and #295 are still open, #302 was closed
# unmerged). Fork tag omarchy-main-pin, head of joshuaswarren/xtool#4 (7cc56c3).
# tvOS, watchOS and visionOS need the commits of x86sim/xtool branch omarchy-platforms on top
# of this pin (b0ab538: platforms and triples in the SDK, per-platform packaging and Info.plist
# keys as Xcode 27, universal arm64_32+arm64 watchOS binaries, tvOS development profiles, and
# darwin-tools 1.1.0-x86sim.2 for arm64_32 chained fixups); without them the SDK has iOS only.
# Built from source with its Swift runtime libraries next to it ($ORIGIN only).
XTOOL_REPO=https://github.com/joshuaswarren/xtool
XTOOL_SHA=7cc56c391a67652e86d164eddbbd62065a26599f
# The SDK stamp that pin writes (SDKBuilder.currentSDKVersion: epoch, darwin-tools and OpenAppleMacros
# versions). Change it together with XTOOL_SHA; tests/sdk-state/check.sh compares it with the pinned source.
XTOOL_SDK_VERSION="epoch=4,darwinTools=1.1.0,oam=1.4.1"
install_xtool() {
  local src="$OMARCHY_HOME/.cache/omarchy-apple-dev/xtool-$XTOOL_SHA"
  local dest="$O_LIB/omarchy-apple-dev/xtool-$XTOOL_SHA"
  # The runtime libraries are copied after xtool, so a run that stopped between the two
  # left xtool alone; checking libswiftCore.so too makes the next run finish the install.
  if [ ! -x "$dest/xtool" ] || [ ! -e "$dest/libswiftCore.so" ]; then
    fetch_commit "$XTOOL_REPO" "$XTOOL_SHA" "$src"
    echo "Building xtool $XTOOL_SHA (first run: about 7 minutes)"
    (cd "$src" && swift build -c release --product xtool -Xswiftc -no-toolchain-stdlib-rpath >/dev/null)
    local bin runtime
    bin=$(cd "$src" && swift build -c release --show-bin-path)
    runtime="$(dirname "$(dirname "$(readlink -f "$(command -v swift)")")")/lib/swift/linux"
    mkdir -p "$dest"
    install -m755 "$bin/xtool" "$dest/"
    LD_LIBRARY_PATH="$runtime" ldd "$dest/xtool" | awk -v rt="$runtime/" 'index($3, rt) == 1 { print $3 }' |
      xargs -r install -m644 -t "$dest"
  fi
  mkdir -p "$O_BIN"
  ln -sfn "$dest/xtool" "$O_BIN/xtool"
}

# xtool's SDK ships OpenAppleMacros v1.3.0 as the Darwin macro plugin server; it has no
# SwiftData macros, no widget #Preview (PreviewsMacros.Common), and the toolchain's own
# FoundationMacros emit `FoundationEssentials.` (#Predicate fails). Build the fork that adds
# them and register its modules with empty plugin stubs, which outrank the toolchain plugins.
# FINDINGS.md 26, 31.
OAM_REPO=https://github.com/joshuaswarren/OpenAppleMacros
OAM_SHA=cb003a1763b08947dd37376ed8240cbfb4745c32
install_oam() {
  local src="$OMARCHY_HOME/.cache/omarchy-apple-dev/oam-$OAM_SHA"
  local plugins="$DARWIN_SDK_BUNDLE/Developer/Platforms/iPhoneOS.platform/Developer/usr/lib/swift/host/plugins"
  fetch_commit "$OAM_REPO" "$OAM_SHA" "$src"
  # @State on a backticked property (`where`): its storage is _where / $where, as Apple's macro makes it
  local p
  p="$(cd "$(dirname "$0")" && pwd)/patches/OpenAppleMacros-backticked-state.patch"
  git -C "$src" apply --reverse --check "$p" 2>/dev/null || git -C "$src" apply "$p"
  echo "Building OpenAppleMacrosServer $OAM_SHA (first run: about 5 minutes)"
  (cd "$src" && swift build -c release --build-system native --static-swift-stdlib \
    --product OpenAppleMacrosServer >/dev/null)
  install -m755 "$src/.build/release/OpenAppleMacrosServer" "$DARWIN_SDK_BUNDLE/OpenAppleMacrosServer"
  : > "$plugins/libSwiftDataMacros.so"
  : > "$plugins/libFoundationMacros.so"
}

# SwiftBuild (xtool 1.20 on Swift 6.4) runs actool for .xcassets and xcstringstool
# for .xcstrings package resources, and looks for both in the iPhoneOS platform's
# Developer/usr/bin. Install the Linux stand-ins there, give .strings copies an
# input encoding (SwiftBuild detects encodings only on macOS), and turn on Swift
# cross-import overlays (StoreKit + SwiftUI = StoreView, ...). FINDINGS.md 24.
# Dylib links of `type: .dynamic` products need the Swift runtime (-L/usr/lib/swift
# resolves under ld64's -syslibroot, the iPhoneOS SDK) and -all_load (SwiftPM builds
# their modules as archives). FINDINGS.md 27.3; also in xtool-org/xtool#293.
install_darwin_tools() {
  local bin="$DARWIN_SDK_BUNDLE/Developer/Platforms/iPhoneOS.platform/Developer/usr/bin"
  (cd "$REPO_DIR/tools/darwin-tools" && swift build -c release --product actool >/dev/null)
  mkdir -p "$bin"
  install -m755 "$REPO_DIR/tools/darwin-tools/.build/release/actool" "$bin/actool"
  install -m755 "$REPO_DIR/tools/xcstringstool" "$REPO_DIR/tools/ibtool" "$bin/"
  install -m644 "$REPO_DIR/tools/nibarchive.py" "$REPO_DIR/tools/keyorder.py" "$bin/"
  install -m755 "$REPO_DIR/tools/momc" "$bin/momc"
  install -m644 "$REPO_DIR/tools/xcstrings_symbols.py" "$bin/xcstrings_symbols.py"
  # macOS builds (swiftbuild --triple arm64-apple-macosx) look in the MacOSX
  # platform's Developer/usr/bin instead.
  local macbin="$DARWIN_SDK_BUNDLE/Developer/Platforms/MacOSX.platform/Developer/usr/bin"
  mkdir -p "$macbin"
  install -m755 "$REPO_DIR/tools/darwin-tools/.build/release/actool" "$macbin/actool"
  install -m755 "$REPO_DIR/tools/xcstringstool" "$REPO_DIR/tools/ibtool" "$macbin/"
  # The Mac nib compiler: the SDK ibtool dispatches MacOSX.Cocoa xibs to the
  # ibmac module and imports it from its own directory (SwiftBuild does not
  # pass PYTHONPATH through to build tasks).
  install -m644 "$REPO_DIR/tools/ibmac.py" "$macbin/"
  install -m644 "$REPO_DIR/tools/nibarchive.py" "$REPO_DIR/tools/keyorder.py" "$macbin/"
  install -m755 "$REPO_DIR/tools/momc" "$macbin/momc"
  install -m644 "$REPO_DIR/tools/xcstrings_symbols.py" "$macbin/xcstrings_symbols.py"
  # tvOS, watchOS, visionOS and simulator builds (--triple arm64-apple-tvos, arm64_32-apple-watchos,
  # arm64-apple-xros, *-simulator) look in their own platform's Developer/usr/bin. The SDK has
  # these platforms only when it was built from an Xcode that ships them.
  local p pbin
  for p in AppleTVOS WatchOS XROS iPhoneSimulator AppleTVSimulator WatchSimulator XRSimulator; do
    [ -d "$DARWIN_SDK_BUNDLE/Developer/Platforms/$p.platform" ] || continue
    pbin="$DARWIN_SDK_BUNDLE/Developer/Platforms/$p.platform/Developer/usr/bin"
    mkdir -p "$pbin"
    install -m755 "$REPO_DIR/tools/darwin-tools/.build/release/actool" "$pbin/actool"
    install -m755 "$REPO_DIR/tools/xcstringstool" "$REPO_DIR/tools/ibtool" "$pbin/"
    install -m644 "$REPO_DIR/tools/nibarchive.py" "$REPO_DIR/tools/keyorder.py" "$pbin/"
    install -m755 "$REPO_DIR/tools/momc" "$pbin/momc"
    install -m644 "$REPO_DIR/tools/xcstrings_symbols.py" "$pbin/xcstrings_symbols.py"
  done
  python3 - "$DARWIN_SDK_BUNDLE" <<'PY'
import json, os, plistlib, sys
bundle = sys.argv[1]
PLATFORMS = ("iPhoneOS.platform", "MacOSX.platform", "AppleTVOS.platform", "WatchOS.platform", "XROS.platform",
             "iPhoneSimulator.platform", "AppleTVSimulator.platform", "WatchSimulator.platform", "XRSimulator.platform")
for platform_name in PLATFORMS:
    platform = os.path.join(bundle, "Developer/Platforms", platform_name, "Info.plist")
    if not os.path.isfile(platform):
        continue
    with open(platform, "rb") as f:
        plist = plistlib.load(f)
    plist.setdefault("DefaultProperties", {})["STRINGS_FILE_INPUT_ENCODING"] = "utf-8"
    with open(platform + ".tmp", "wb") as f:
        plistlib.dump(plist, f)
    os.replace(platform + ".tmp", platform)
toolset = os.path.join(bundle, "toolset-swb.json")
with open(toolset) as f:
    data = json.load(f)
data.setdefault("swiftCompiler", {})["extraCLIOptions"] = ["-Xfrontend", "-enable-cross-import-overlays"]
data.setdefault("linker", {})["extraCLIOptions"] = ["-lswiftCore", "-L/usr/lib/swift", "-all_load"]
with open(toolset + ".tmp", "w") as f:
    json.dump(data, f, indent=4)
os.replace(toolset + ".tmp", toolset)
# Linux has no `tapi`, so swift-build cannot generate eager-linking stubs for
# promoted dylibs; its non-Darwin platforms hardcode the same DefaultProperties.
for platform_name in PLATFORMS:
    sdks = os.path.join(bundle, "Developer/Platforms", platform_name, "Developer/SDKs")
    for sdk in sorted(os.listdir(sdks)) if os.path.isdir(sdks) else []:
        # an SDK is a real directory: skip the version symlinks and stray files (an AppleDouble ._iPhoneOS.sdk)
        if os.path.islink(os.path.join(sdks, sdk)) or not os.path.isdir(os.path.join(sdks, sdk)):
            continue
        p = os.path.join(sdks, sdk, "SDKSettings.json")
        if os.path.isfile(p):
            d = json.load(open(p))
            dp = d.setdefault("DefaultProperties", {})
            dp["STRINGS_FILE_INPUT_ENCODING"] = "utf-8"
            dp["STRINGS_FILE_OUTPUT_ENCODING"] = "binary"
            dp.setdefault("GENERATE_INTERMEDIATE_TEXT_BASED_STUBS", "NO")
            dp.setdefault("GENERATE_TEXT_BASED_STUBS", "NO")
            json.dump(d, open(p, "w"))
        p = os.path.join(sdks, sdk, "SDKSettings.plist")
        raw = open(p, "rb").read() if os.path.isfile(p) else b""
        d = plistlib.loads(raw) if raw else {"DefaultProperties": {}}
        dp = d.setdefault("DefaultProperties", {})
        if dp.get("GENERATE_INTERMEDIATE_TEXT_BASED_STUBS") == "NO" and raw.startswith(b"bplist00"):
            continue
        dp["GENERATE_INTERMEDIATE_TEXT_BASED_STUBS"] = "NO"
        dp["GENERATE_TEXT_BASED_STUBS"] = "NO"
        # binary, as Xcode ships it: sweetpad's settings catalog (xcodebuild -showBuildSettings) reads only that
        plistlib.dump(d, open(p + ".tmp", "wb"), fmt=plistlib.FMT_BINARY)
        os.replace(p + ".tmp", p)
# The CopyStrings task cannot re-encode strings outside Darwin:
# FileTextEncoding.stringEncoding is `#if canImport(Darwin)`. Only the binary
# plist output works on Linux, and the input encoding must be spelled out
# (BOM detection sees only UTF-8/16 BOMs). Patch the spec defaults.
import re, shutil
swift_bin = shutil.which("swift")
if not swift_bin:
    sys.exit("install_darwin_tools: swift not on PATH")
# realpath ends in usr/bin/<driver>; the toolchain root is everything before
# that usr/bin (may be a plain prefix, not exactly four levels up).
toolchain_root = re.sub(r"/usr/bin/[^/]+$", "",
                        os.path.realpath(swift_bin))
for rel, fixes in (
    ("usr/share/pm/SwiftBuild_SWBUniversalPlatform.bundle/CopyStringsFile.xcspec",
     [("STRINGS_FILE_INPUT_ENCODING", "utf-8")]),
    ("usr/share/pm/SwiftBuild_SWBCore.bundle/CoreBuildSystem.xcspec",
     [("STRINGS_FILE_OUTPUT_ENCODING", "binary")]),
    ("usr/share/pm/SwiftBuild_SWBCore.bundle/NativeBuildSystem.xcspec",
     [("STRINGS_FILE_OUTPUT_ENCODING", "binary")]),
):
    p = os.path.join(toolchain_root, rel)
    if not os.path.isfile(p):
        continue
    old = open(p).read()
    lines = old.split("\n")
    for setting, value in fixes:
        for i, line in enumerate(lines):
            if f'Name = "{setting}";' in line or f'Name = {setting};' in line:
                for j in range(i + 1, min(i + 12, len(lines))):
                    if "DefaultValue =" in lines[j]:
                        lines[j] = re.sub(r'"[^"]*"\s*;', f'"{value}";', lines[j])
                        break
    new = "\n".join(lines)
    if new == old:
        continue
    # A package-managed toolchain (AUR swift-bin under /usr/lib/swift) is
    # root-owned: say what to patch instead of aborting the rest of the install.
    if not os.access(p, os.W_OK):
        print(f"WARNING: {p} is not writable; set its {', '.join(s for s, _ in fixes)} "
              f"DefaultValue to {', '.join(v for _, v in fixes)} as root", file=sys.stderr)
        continue
    open(p, "w").write(new)
PY
  echo "Installed actool, xcstringstool, momc and ibtool (version probe; compiles a small xib subset) into $bin"
}

# macOS tar without COPYFILE_DISABLE=1 adds an AppleDouble ._NAME file beside
# every file with extended attributes. In an Xcode.app tree copied that way,
# step 6 later takes ._iPhoneOS.sdk for an SDK and fails with NotADirectoryError.
# Delete only regular files named ._* that carry the AppleDouble magic (00 05 16 07).
remove_appledouble() {
  python3 -I - "$1" <<'PY'
import os, stat, sys
n = 0
def walk_error(e):
    sys.exit(f"remove_appledouble: {e.filename}: {e.strerror}. Make the tree readable, or copy it again with COPYFILE_DISABLE=1.")
for root, dirs, files in os.walk(sys.argv[1], onerror=walk_error):
    for name in files:
        if not name.startswith("._"):
            continue
        p = os.path.join(root, name)
        try:
            if not stat.S_ISREG(os.lstat(p).st_mode):
                continue
            with open(p, "rb") as f:
                magic = f.read(4)
            if magic == b"\x00\x05\x16\x07":
                os.remove(p)
                n += 1
        except OSError as e:
            sys.exit(f"remove_appledouble: {p}: {e.strerror}. Make the tree writable, or copy it again with COPYFILE_DISABLE=1.")
if n:
    print(f"Removed {n} AppleDouble ._ files from {sys.argv[1]} (copy with COPYFILE_DISABLE=1 next time)")
PY
}

# Build the portable darwin.xtoolsdk from an Xcode.xip or Xcode.app ($1),
# keep it in the cache, and register it. Building instead of installing
# directly costs the same extraction plus one local copy, but the result is
# toolchain-independent: it survives toolchain swaps (mise/asdf/manual) and
# re-registers with no .xip and no network (see README, Toolchain swaps).
sdk_build_and_install() {
  mkdir -p "$SDK_CACHE"
  if [ -d "$1" ]; then remove_appledouble "$1"; fi
  tmpd=$(mktemp -d "$SDK_CACHE/.build.XXXXXX")
  "$O_BIN/xtool" sdk build "$1" "$tmpd"
  # Name the cache after the iOS SDK inside it; works for .xip and Xcode.app input.
  ver=unknown
  for sdk in "$tmpd"/darwin.xtoolsdk/Developer/Platforms/iPhoneOS.platform/Developer/SDKs/iPhoneOS[0-9]*.sdk; do
    if [ -e "$sdk" ]; then ver=$(basename "$sdk" .sdk); fi
  done
  cached="$SDK_CACHE/darwin-$ver.xtoolsdk"
  rm -rf "$cached"
  mv "$tmpd/darwin.xtoolsdk" "$cached"
  rmdir "$tmpd"
  echo "SDK cache kept at: $cached"
  # ship.sh stamps DTXcode/DTXcodeBuild from this. An Xcode.app has the file; for a .xip,
  # tools/xip_version.py streams it out of the archive. If that fails, set XCODE_VERSION and
  # XCODE_BUILD for ship.sh instead.
  if [ -f "$1/Contents/version.plist" ]; then cp "$1/Contents/version.plist" "$cached.version.plist"; fi
  if [ -f "$1" ]; then
    if xcode_ver=$(python3 -I "$REPO_DIR/tools/xip_version.py" "$1" "$cached.version.plist"); then
      echo "Xcode version recorded: $xcode_ver"
    else
      echo "could not read Xcode's version from the .xip; ship.sh will ask for XCODE_VERSION and XCODE_BUILD"
    fi
  fi
  # ship.sh trains App Shortcuts (Metadata.appintents/nlu) with Xcode's phrase lists from here. A
  # .xip hides them too; set SSU_RESOURCES for ship.sh to a copy of this directory instead.
  ssu_src="$1/Contents/Frameworks/SiriSSUKitModel.framework/Versions/A/Resources"
  if [ -d "$ssu_src" ]; then rm -rf "$cached.SiriSSUKitModel"; cp -R "$ssu_src" "$cached.SiriSSUKitModel"; fi
  sdk_install_from "$cached"
}

# Survive-status summary: what a toolchain swap leaves behind.
survive_status() {
  echo "-- Survive status --"
  echo "SDK: re-registered from $1"
  local pairdir="$HOME/.pymobiledevice3" token="$HOME/.config/xtool/data/XTLAuthToken"
  if [ -n "${OMARCHY_CONTAINED:-}" ]; then
    pairdir="$OMARCHY_HOME/state/pymobiledevice3"; token="$OMARCHY_HOME/state/xtool/XTLAuthToken"
  fi
  if ls "$pairdir"/*.plist >/dev/null 2>&1; then
    echo "pairing: intact at $pairdir"
  else
    echo "pairing: no records yet (plug the iPhone once; nothing is lost here by a swap)"
  fi
  # xtool reads its sign-in only from ~/.config/xtool/data/XTLAuthToken (XDG_CONFIG_HOME is not consulted).
  # Older builds kept it in ~/.local/share/xtool, which the current xtool never reads: reported as leftover.
  if [ -e "$token" ]; then
    echo "auth: token file at $token"
  else
    echo "auth: missing — run: $O_BIN/xtool auth"
  fi
  if [ -n "$(ls -A "$HOME/.local/share/xtool" 2>/dev/null)" ]; then
    echo "auth: $HOME/.local/share/xtool is an older xtool's sign-in, not read by this one"
  fi
}

# Vendor Swift tarballs (the swift.org ubi9/ubuntu builds, which is what mise
# installs) link the narrow curses sonames RHEL and Debian ship. Arch builds
# ncurses wide-only, so libncurses.so.6, libform.so.6 and libpanel.so.6 do not
# exist here and the toolchain dies at load with "error while loading shared
# libraries"; mise reports a bare exit 127 and rolls the install back
# (FINDINGS.md item 21). The wide libraries serve these callers: the Swift
# toolchain imports no wide-char curses symbols and records no symbol-version
# requirement, so ldd -r resolves clean against them.
#
# The aliases go in a private directory, never /usr/lib: pacman owns that, an
# unowned alias there survives ncurses updates silently, and it would shadow
# the narrow ABI for every other binary on the system.
CURSES_COMPAT_DIR="${CURSES_COMPAT_DIR:-$O_LIB/curses-narrow-compat}"

# Library directories searched for the curses libraries (x86Sim #35). A
# narrow soname the dynamic loader cannot find is aliased too: NixOS's
# appimage-run FHS has /usr/lib64/libncurses.so.6, but its ld.so.cache does not
# list it and Nix's glibc has no default search directories, so the toolchain
# failed exactly as on Arch while "no wide twin" was found.
# CURSES_LIB_DIRS: colon-separated, like PATH (a directory may contain spaces)
CURSES_LIB_DIRS="${CURSES_LIB_DIRS:-/usr/lib:/usr/lib64:/usr/lib/x86_64-linux-gnu:/lib64:/lib:/lib/x86_64-linux-gnu}"

curses_find() {   # first directory of CURSES_LIB_DIRS holding $1
  local d dirs
  IFS=: read -r -a dirs <<< "$CURSES_LIB_DIRS"
  for d in "${dirs[@]}"; do
    if [ -n "$d" ] && [ -e "$d/$1" ]; then echo "$d/$1"; return 0; fi
  done
  return 1
}

curses_compat() {
  mkdir -p "$CURSES_COMPAT_DIR"
  echo "== curses compat aliases in $CURSES_COMPAT_DIR =="
  linked=0
  cache=$(ldconfig -p 2>/dev/null || true)
  for stem in ncurses form panel menu tinfo; do
    narrow="lib${stem}.so.6"
    if have=$(curses_find "$narrow"); then
      # the host ships the narrow name: nothing to do when the loader finds it
      if printf '%s\n' "$cache" | awk -v n="$narrow" '$1 == n { found = 1 } END { exit !found }'; then continue; fi
      target=$have
    elif target=$(curses_find "lib${stem}w.so.6"); then
      :
    else
      continue                              # no wide twin to alias
    fi
    ln -sfn "$target" "$CURSES_COMPAT_DIR/$narrow"
    echo "  $narrow -> $target"
    linked=$((linked + 1))
  done
  if [ "$linked" -eq 0 ]; then echo "  nothing to alias (host already complete)"; fi

  # Optional: an extracted toolchain root ($1). SwiftBuild runs swiftc and the
  # linker with a scrubbed environment, so LD_LIBRARY_PATH never reaches them
  # (FINDINGS.md item 25). Link the aliases into the toolchain's own RUNPATH
  # directories as well, which every binary there searches first.
  if [ -n "${1:-}" ]; then
    if [ ! -d "$1" ]; then
      echo "Not a directory: $1" >&2
      return 1
    fi
    if [ ! -e /usr/lib/libxml2.so.2 ] && [ -e /usr/lib/libxml2.so.16 ]; then
      ln -sfn /usr/lib/libxml2.so.16 "$CURSES_COMPAT_DIR/libxml2.so.2"
    fi
    for dir in "$1/usr/lib" "$1/usr/lib/swift/linux"; do
      [ -d "$dir" ] || continue
      for alias in "$CURSES_COMPAT_DIR"/*.so*; do
        [ -e "$alias" ] && ln -sfn "$(readlink "$alias")" "$dir/$(basename "$alias")"
      done
    done
    echo "  aliases also linked into $1/usr/lib and $1/usr/lib/swift/linux"
    echo "-- verifying $1 --"
    unresolved=$(
      export LD_LIBRARY_PATH="$CURSES_COMPAT_DIR${LD_LIBRARY_PATH:+:$LD_LIBRARY_PATH}"
      { find "$1" -path '*/bin/*' -type f -perm -u+x
        find "$1" -name '*.so*' -type f; } 2>/dev/null |
        while read -r f; do ldd -r "$f" 2>/dev/null | grep -E 'not found' || true; done |
        awk '{print $1}' | sort -u
    )
    if [ -n "$unresolved" ]; then
      echo "still unresolved (no wide twin on this host):"
      echo "$unresolved" | sed 's/^/  /'
      return 1
    fi
    echo "  all sonames resolve"
  fi

  cat <<EOF

Put the directory on the loader path for both the install and runtime:

Shell (simplest — works everywhere):

  export LD_LIBRARY_PATH="$CURSES_COMPAT_DIR\${LD_LIBRARY_PATH:+:\$LD_LIBRARY_PATH}"
  mise install swift@6.3.3

Or mise.toml (mise main, 2026-09-18: install_env renders templates now):

  [tools]
  swift = { version = "6.3.3", install_env = { LD_LIBRARY_PATH = "{{env.HOME}}/$CURSES_COMPAT_DIR" } }
  [env]
  LD_LIBRARY_PATH = "{{env.HOME}}/$CURSES_COMPAT_DIR"

install_env covers the install-time check; [env] covers mise exec.
Plain mise.toml [env] alone never reaches the install subprocess by design.

On current Arch the toolchain also needs libxml2.so.2 aliased to
libxml2.so.16 (same directory) and a real libpython3.9.so.1.0 for lldb —
see FINDINGS.md item 21.

This repo's own install path (AUR swift-bin) does not need any of this; the
package links the wide libraries directly.
EOF
}

# Install mode: --mode, OMARCHY_APPLE_MODE, the saved choice, or a prompt.
MODE_FILE=$OMARCHY_HOME/.config/omarchy-apple-dev/mode
MODE=${OMARCHY_APPLE_MODE:-}
mode_args=()
while [ $# -gt 0 ]; do
  case "$1" in
    --mode) MODE=${2:?--mode needs full or no-xcode}; shift 2 ;;
    --mode=*) MODE=${1#--mode=}; shift ;;
    *) mode_args+=("$1"); shift ;;
  esac
done
set -- "${mode_args[@]+"${mode_args[@]}"}"

print_modes() {
  cat <<'EOF'

How should this install get the iOS build files?

  1) full (Xcode download)
     Works:      Swift, SwiftUI, Objective-C, C and C++; every system framework; app extensions and widgets;
                 Flutter apps; macOS apps; TestFlight and App Store uploads with a paid account.
     Needs:      the Xcode archive from Apple (about 3 GB of it is used) and a free Apple ID to download it.

  2) no Xcode download (experimental)
     Works:      Objective-C and C apps with UIKit; Swift (standard library, async/await, Foundation); Flutter
                 apps (release builds) with an Objective-C runner, Objective-C plugins and the Swift plugins
                 shared_preferences and url_launcher; a small SwiftUI subset; asset catalogs and storyboards;
                 install on your iPhone with a free Apple ID; TestFlight upload of Flutter apps with a paid account.
     Not yet:    most of SwiftUI; the full set of system frameworks (the list grows by release); app extensions and
                 widgets; macOS apps.
     Needs:      an iPhone only to run the apps. Setup needs no phone: it copies the cache from a connected iPhone
                 or pulls it from Apple's public iOS update download; about 7 GB of temporary disk.

EOF
}

resolve_mode() {
  if [ -z "$MODE" ] && [ -f "$MODE_FILE" ]; then MODE=$(cat "$MODE_FILE"); fi
  if [ -z "$MODE" ] && [ -t 0 ] && [ -t 1 ]; then
    print_modes
    while :; do
      read -r -p "Choose 1 or 2 [1]: " answer
      case "${answer:-1}" in
        1) MODE=full; break ;;
        2) MODE=no-xcode; break ;;
      esac
    done
  fi
  MODE=${MODE:-full}
  case "$MODE" in
    full | no-xcode) ;;
    *) echo "Unknown mode '$MODE': use full or no-xcode" >&2; exit 2 ;;
  esac
  mkdir -p "$(dirname "$MODE_FILE")"
  printf '%s\n' "$MODE" >"$MODE_FILE"
  echo "== Mode: $MODE"
}

if [ "${1:-}" = "--mode-help" ]; then
  print_modes
  exit 0
fi

if [ "${1:-}" = "--curses-compat" ]; then
  curses_compat "${2:-}"
  exit 0
fi

# --cocoapods: only CocoaPods (React Native, Expo and Flutter plugins with a Podfile): a pinned portable Ruby and
# CocoaPods in ~/.local/share/omarchy-apple-dev/cocoapods, `pod` in ~/.local/bin (cocoapods/README.md)
if [ "${1:-}" = "--cocoapods" ]; then
  bash "$(dirname "$0")/cocoapods/install.sh"
  exit 0
fi

if [ "${1:-}" = "--repair" ]; then
  # Toolchain swapped out from under a working setup (mise, asdf, manual
  # reinstall): repair runs against whatever toolchain the current shell
  # resolves, so the SDK is re-registered into THAT toolchain. Pairing and
  # Apple ID auth live in user-global paths and were never affected.
  venv_ensure # before the mode split: no-xcode repair needs the venv too
  if [ "$MODE" = no-xcode ] || { [ -z "$MODE" ] && [ "$(cat "$MODE_FILE" 2>/dev/null || true)" = no-xcode ]; }; then
    echo "Mode no-xcode: rebuilding the sysroot (from a connected iPhone, or Apple's public iOS update download)"
    exec "$REPO_DIR/sdk-free/setup.sh"
  fi
  if ! command -v swift >/dev/null 2>&1; then
    echo "No swift on PATH. Activate your toolchain first — for mise:"
    echo '  eval "$(mise activate bash)"   # or reopen your shell'
    exit 1
  fi
  swift --version | head -n1
  toolchain_first_on_path
  # repair: newest cached bundle that carries the pinned xtool's stamp. One built by an older xtool
  # would be registered and then refused by `xtool dev`.
  cached=
  stale_seen=
  while IFS= read -r c; do
    [ -n "$c" ] || continue
    if [ "$(sdk_state "$c" "$XTOOL_SDK_VERSION")" = current ]; then cached=$c; break; fi
    [ -n "$stale_seen" ] || stale_seen=$c
  done < <(ls -dt "$SDK_CACHE"/darwin-*.xtoolsdk 2>/dev/null || true)
  if [ -z "$cached" ] && [ -n "$stale_seen" ]; then
    sdk_stale_note "$(sdk_bundle_version "$stale_seen")" "$XTOOL_SDK_VERSION"
    echo "Not re-registering the cached bundle $stale_seen"
  fi
  if [ -n "$cached" ]; then
    sdk_install_from "$cached"
  elif [ -n "${XCODE_XIP:-}" ] && [ -f "$XCODE_XIP" ]; then
    cached="XCODE_XIP=$XCODE_XIP"
    sdk_build_and_install "$XCODE_XIP"
  elif [ -d "$SDK_SRC/Xcode.app" ]; then
    sdk_build_and_install "$SDK_SRC/Xcode.app"
  else
    echo "No usable cached SDK in $SDK_CACHE, no XCODE_XIP given, and no $SDK_SRC/Xcode.app."
    echo "Nothing to repair from. Either point XCODE_XIP at an Xcode $(matching_xcode) .xip,"
    echo "or run once with XCODE_XIP to build the cache for next time."
    exit 1
  fi
  swift sdk list   # must print: darwin
  install_darwin_tools
  install_oam
  survive_status "$cached"
  exit 0
fi

resolve_mode

# System packages and toolchains, AUR-free and contained.
#
# Stage 1 probes the system packages this installer used to install with a
# package manager. A package the system already provides is used in place and
# never reinstalled. Only missing packages are listed, and only the ones the
# user selects (OMARCHY_CONTAIN="git zip ...", or an interactive prompt) are
# installed contained under $OMARCHY_HOME from contained-packages.tsv.
# --user-only skips every install and warns instead.
warn_user_tools() {
  for tool in zip python3 git cc pkg-config pdftocairo heif-convert; do
    command -v "$tool" >/dev/null || echo "WARNING: $tool is missing; ask an admin for it"
  done
  pkg-config --exists libimobiledevice-1.0 openssl ||
    echo "WARNING: libimobiledevice or openssl headers are missing (xtool build); ask an admin for them"
  # lldb links one libpython3.x (3.12 for Swift 6.4); device-run.sh --lldb needs it.
  lldb_missing=$(ldd "$(dirname "$(readlink -f "$(command -v swift)")")/../lib/liblldb.so"* 2>/dev/null |
    awk '/not found/ {print $1}' | sort -u)
  if [ -n "$lldb_missing" ]; then echo "WARNING: lldb needs $lldb_missing; ask an admin for it"; fi
}

SYSTEM_PACKAGES="usbmuxd zip base-devel git libimobiledevice openssl poppler libheif"
MISSING_PKGS=""

probe_system_packages() {
  MISSING_PKGS=""
  probe_one() {
    local pkg=$1; shift; local missing="" t
    for t in "$@"; do
      case "$t" in
        pc:*) pkg-config --exists "${t#pc:}" 2>/dev/null || missing="$missing ${t#pc:}" ;;
        *) command -v "$t" >/dev/null || missing="$missing $t" ;;
      esac
    done
    if [ -n "$missing" ]; then
      echo "missing: $pkg ($missing)"
      MISSING_PKGS="$MISSING_PKGS $pkg"
    else
      echo "present: $pkg"
    fi
  }
  probe_one usbmuxd usbmuxd
  probe_one zip zip
  probe_one base-devel cc make pkg-config
  probe_one git git
  probe_one libimobiledevice ideviceinfo pc:libimobiledevice-1.0
  probe_one openssl openssl pc:openssl
  probe_one poppler pdftocairo pdfinfo
  probe_one libheif heif-convert
}

# Contained equivalents exist for these; poppler and libheif have none in the
# pinned manifest and are refused before anything is written.
contained_bins() {
  case "$1" in
    git) echo "usr/bin/git" ;;
    zip) echo "usr/bin/zip" ;;
    usbmuxd) echo "usr/sbin/usbmuxd" ;;
    libimobiledevice) echo "usr/bin/ideviceinfo usr/bin/idevice_id usr/bin/idevicepair usr/bin/idevicesyslog usr/bin/ideviceprovision" ;;
    openssl) echo "usr/bin/openssl" ;;
    base-devel) echo "usr/bin/make" ;;
    *) echo "" ;;
  esac
}

contained_install() {
  [ -n "${OMARCHY_CONTAINED:-}" ] || { echo "contained installs need OMARCHY_HOME (or IDEV_HOME) set" >&2; exit 1; }
  local sel
  for sel in "$@"; do
    case " $SYSTEM_PACKAGES " in *" $sel "*) ;; *) echo "unknown system package: $sel (valid: $SYSTEM_PACKAGES)" >&2; exit 1 ;; esac
    if [ -z "$(contained_bins "$sel")" ]; then
      echo "contained install: $sel has no contained equivalent; install it on the host first" >&2
      exit 1
    fi
  done
  local arch loader
  case "$(uname -m)" in
    x86_64) arch=amd64; loader=lib/ld-musl-x86_64.so.1 ;;
    aarch64|arm64) arch=arm64; loader=lib/ld-musl-aarch64.so.1 ;;
    *) echo "contained install: unsupported architecture $(uname -m)" >&2; exit 1 ;;
  esac
  local rootfs="$OMARCHY_HOME/runtime/rootfs" cache="$OMARCHY_HOME/cache/contained"
  mkdir -p "$rootfs" "$O_BIN" "$cache"
  local manifest="$REPO_DIR/contained-packages.tsv"
  [ -f "$manifest" ] || { echo "contained install: $manifest missing" >&2; exit 1; }
  local farch name version url sha bins
  while IFS="$(printf '\t')" read -r farch name version url sha bins; do
    case "$farch" in ''|'#'*) continue ;; esac
    [ "$farch" = "$arch" ] || continue
    local apk="$cache/$name-$version.apk"
    if [ ! -f "$apk" ]; then
      curl -fsSL -o "$apk" "$url"
    fi
    echo "$sha  $apk" | sha256sum -c --quiet || { echo "contained install: sha256 mismatch for $name" >&2; exit 1; }
    tar -xzf "$apk" -C "$rootfs" --exclude='.SIGN.*' --exclude='.PKGINFO' --exclude='.post-*' --exclude='.pre-*' --exclude='.trigger' 2>/dev/null || tar -xzf "$apk" -C "$rootfs"
  done < "$manifest"
  local sel2 rel bin
  for sel2 in "$@"; do
    for rel in $(contained_bins "$sel2"); do
      bin=${rel##*/}
      [ -f "$rootfs/$rel" ] || { echo "contained install: $rel missing after extract" >&2; exit 1; }
      cat > "$O_BIN/$bin" <<EOF
#!/bin/sh
set -eu
self=\$(readlink -f -- "\$0" 2>/dev/null) || self=\$0
here=\${self%%/*}; [ "\$here" = "\$self" ] && here=.
root=\$(CDPATH= cd -- "\$here/.." && pwd -P) || exit 1
rf="\$root/runtime/rootfs"
exec "\$rf/$loader" --library-path "\$rf/lib:\$rf/usr/lib" "\$rf/$rel" "\$@"
EOF
      chmod +x "$O_BIN/$bin"
    done
  done
  export PATH="$O_BIN:$PATH"
  echo "contained: $* (under $OMARCHY_HOME/runtime)"
}

SWIFT_VERSION=6.4.2
case "$(uname -m)" in
  x86_64) SWIFT_URL="https://download.swift.org/swift-6.4.2-release/ubi10/swift-6.4.2-RELEASE/swift-6.4.2-RELEASE-ubi10.tar.gz"; SWIFT_SHA=d2663c735fd2a5a6d2a004a5701f77df14ff93b9e5ea54815e8616832058bfbf ;;
  aarch64|arm64) SWIFT_URL="https://download.swift.org/swift-6.4.2-release/ubi10-aarch64/swift-6.4.2-RELEASE/swift-6.4.2-RELEASE-ubi10-aarch64.tar.gz"; SWIFT_SHA=236a49a0e848a6359937044ec125896f76a4f5284c99a954468e3bb93429c258 ;;
  *) SWIFT_URL=""; SWIFT_SHA="" ;;
esac

install_swift_contained() {
  local dest="$OMARCHY_HOME/toolchains/swift-$SWIFT_VERSION"
  if [ -x "$dest/usr/bin/swift" ]; then
    export PATH="$dest/usr/bin:$PATH"
    return 0
  fi
  [ -n "$SWIFT_URL" ] || { echo "swift: no pinned tarball for $(uname -m); bring your own Swift on PATH" >&2; exit 1; }
  mkdir -p "$OMARCHY_HOME/cache" "$(dirname "$dest")"
  local tmp; tmp=$(mktemp -d "$OMARCHY_HOME/cache/.swift-dl.XXXXXX")
  curl -fsSL -o "$tmp/swift.tar.gz" "$SWIFT_URL"
  echo "$SWIFT_SHA  $tmp/swift.tar.gz" | sha256sum -c --quiet
  mkdir -p "$tmp/out"
  tar -xzf "$tmp/swift.tar.gz" -C "$tmp/out" --strip-components=1
  [ -x "$tmp/out/usr/bin/swift" ] || { echo "swift: archive has no usr/bin/swift" >&2; rm -rf "$tmp"; exit 1; }
  rm -rf "$dest"; mv "$tmp/out" "$dest"; rm -rf "$tmp"
  mkdir -p "$O_BIN"
  local b
  for b in "$dest/usr/bin"/*; do ln -sfn "$b" "$O_BIN/$(basename "$b")"; done
  export PATH="$dest/usr/bin:$PATH"
  echo "swift $SWIFT_VERSION: $dest"
}

PYTHON_VERSION=3.12.16
case "$(uname -m)" in
  x86_64) PYTHON_URL="https://github.com/astral-sh/python-build-standalone/releases/download/20261201/cpython-3.12.16%2B20261201-x86_64-unknown-linux-gnu-install_only_stripped.tar.gz"; PYTHON_SHA=9c494efad4224aa6f6ed2e0083ff26abd2a743c6698451fd99758974b453a617 ;;
  aarch64|arm64) PYTHON_URL="https://github.com/astral-sh/python-build-standalone/releases/download/20261201/cpython-3.12.16%2B20261201-aarch64-unknown-linux-gnu-install_only_stripped.tar.gz"; PYTHON_SHA=75e8448caee1ad84d8ed3b923e7f48046da746b5f944acc9ff0834b5d27d4f67 ;;
  *) PYTHON_URL=""; PYTHON_SHA="" ;;
esac

install_python_contained() {
  local dest="$OMARCHY_HOME/python"
  [ -x "$dest/bin/python3" ] && return 0
  [ -n "$PYTHON_URL" ] || { echo "python: no pinned portable build for $(uname -m)" >&2; exit 1; }
  mkdir -p "$OMARCHY_HOME/cache"
  local tmp; tmp=$(mktemp -d "$OMARCHY_HOME/cache/.python-dl.XXXXXX")
  curl -fsSL -o "$tmp/python.tar.gz" "$PYTHON_URL"
  echo "$PYTHON_SHA  $tmp/python.tar.gz" | sha256sum -c --quiet
  mkdir -p "$tmp/out"
  tar -xzf "$tmp/python.tar.gz" -C "$tmp/out"
  [ -x "$tmp/out/python/bin/python3" ] || { echo "python: archive has no python/bin/python3" >&2; rm -rf "$tmp"; exit 1; }
  rm -rf "$dest"; mv "$tmp/out/python" "$dest"; rm -rf "$tmp"
  echo "python $PYTHON_VERSION (portable): $dest"
}

if [ "${1:-}" = "--dry-run" ]; then
  echo "== dry-run: contained root $OMARCHY_HOME"
  probe_system_packages
  echo "contained selection: ${OMARCHY_CONTAIN:-<none>}"
  echo "stages: swift (pinned tarball), python (host >=3.10 or pinned portable), pymobiledevice3 venv,"
  echo "        xtool (pinned source), rcodesign, ipsw, darwin SDK, darwin tools, cocoapods, expo engine, rust targets"
  exit 0
fi

if [ "${1:-}" = "--user-only" ]; then
  echo "== 1-2. User-only install: using $(command -v swift || echo 'no swift on PATH')"
  swift --version | head -n1
  warn_user_tools
else
  echo "== 1. System packages (host-first; contained only where selected) =="
  probe_system_packages
  sel=""
  if [ -n "${OMARCHY_CONTAIN:-}" ]; then
    sel="$OMARCHY_CONTAIN"
  elif [ -t 0 ] && [ -n "$MISSING_PKGS" ]; then
    printf "Contain which missing packages (space-separated, empty for none): " >&2
    read -r sel || sel=""
  fi
  # shellcheck disable=SC2086
  [ -n "$sel" ] && contained_install $sel
  echo "== 2. Swift and Python (pinned self-contained installs) =="
  install_swift_contained
  toolchain_first_on_path
  swift --version | head -n1
  install_python_contained
  warn_user_tools
fi

echo "== 3. xtool (built from source) and rcodesign (aarch64 and x86_64 releases) =="
toolchain_first_on_path
install_xtool
"$O_BIN/xtool" --version
# rcodesign (apple-codesign) signs App Store builds for ship.sh; pinned + checksummed.
RCODESIGN_VERSION=0.29.0
case "$(uname -m)" in
  aarch64) rcs_sha=4af92c87ddf52f5f2d1258a3b4e56c7dcb8f1b2468df744976c5f139e031961f ;;
  x86_64) rcs_sha=dbe85cedd8ee4217b64e9a0e4c2aef92ab8bcaaa41f20bde99781ff02e600002 ;;
esac
if ! "$O_BIN/rcodesign" --version 2>/dev/null | grep -q "$RCODESIGN_VERSION"; then
  rcs=apple-codesign-$RCODESIGN_VERSION-$(uname -m)-unknown-linux-musl
  rcs_tmp=$(mktemp -d)
  curl -fsSL "https://github.com/indygreg/apple-platform-rs/releases/download/apple-codesign%2F$RCODESIGN_VERSION/$rcs.tar.gz" \
    -o "$rcs_tmp/rcs.tar.gz"
  echo "$rcs_sha  $rcs_tmp/rcs.tar.gz" | sha256sum -c --quiet
  tar -xzf "$rcs_tmp/rcs.tar.gz" -C "$rcs_tmp"
  install -m755 "$rcs_tmp/$rcs/rcodesign" "$O_BIN/rcodesign"
  rm -rf "$rcs_tmp"
fi
"$O_BIN/rcodesign" --version
# ipsw extracts the Swift runtime dylibs from an iPhone's shared cache for LLDB (device-run.sh
# --lldb, FINDINGS.md 56); pinned + checksummed.
IPSW_VERSION=3.1.743
case "$(uname -m)" in
  aarch64) ipsw_arch=arm64 ipsw_sha=c7976f40d648ede62bc2d8bb80b5e57ab6365d5ba531a917a3515466a753c21e ;;
  x86_64) ipsw_arch=x86_64 ipsw_sha=56e9ba754781dfeaa3b84f733ad25e63ef8e2683214a321e06b31a0d85f95e4c ;;
esac
if ! "$O_BIN/ipsw" version 2>/dev/null | grep -q "$IPSW_VERSION"; then
  ipsw_tmp=$(mktemp -d)
  curl -fsSL "https://github.com/blacktop/ipsw/releases/download/v$IPSW_VERSION/ipsw_${IPSW_VERSION}_linux_$ipsw_arch.tar.gz" \
    -o "$ipsw_tmp/ipsw.tar.gz"
  echo "$ipsw_sha  $ipsw_tmp/ipsw.tar.gz" | sha256sum -c --quiet
  tar -xzf "$ipsw_tmp/ipsw.tar.gz" -C "$ipsw_tmp" ipsw
  install -m755 "$ipsw_tmp/ipsw" "$O_BIN/ipsw"
  rm -rf "$ipsw_tmp"
fi
"$O_BIN/ipsw" version | head -n1

echo "== 4. pymobiledevice3 in a venv =="
venv_ensure
# Optional viewer registration: run tools/ipad-screen.sh install explicitly.

if [ "$MODE" = no-xcode ]; then
  echo "== 5. Build files, no Xcode download (iPhone or Apple's public iOS update)"
  "$REPO_DIR/sdk-free/setup.sh"
  echo "== 5b. Swift standard library for iOS, built from source (about 4 minutes)"
  toolchain_first_on_path
  "$REPO_DIR/sdk-free/swift/build-stdlib.sh"
  echo "== 5c. Swift framework overlays for iOS"
  "$REPO_DIR/sdk-free/swift/overlays.sh"
  echo "== 6. Apple ID sign-in (interactive, needed before device deploys)"
  echo "Run: $O_BIN/xtool auth"
  echo "Done. Next: sdk-free/README.md (Flutter: flutter/setup.sh, then sdk-free/flutter-build.sh <app dir>)"
  exit 0
fi

echo "== 5. iOS SDK source =="
# The SDK artifacts exist only inside Apple's Xcode distribution; there is no
# standalone iOS SDK download. The public route needs no Mac and no macOS
# anywhere: download Xcode.xip from Apple on any OS, hand the file to this
# script. (An already-extracted Xcode.app tree also works via SDK_SRC.)
echo "-- Route A (default): Xcode.xip downloaded from Apple --"
# 1. Sign in at https://developer.apple.com/download/all/?q=Xcode (free Apple ID)
# 2. Download the Xcode .xip whose Swift matches swift-bin: Xcode 27 for 6.4,
#    Xcode 26 for 6.3 (FINDINGS.md items 16 and 22)
# 3. Re-run:  XCODE_XIP=/path/to/Xcode.xip $0

echo "-- Route B (optional): an extracted Xcode.app tree --"
# If you already have a Mac with a matching Xcode, only these pieces are
# needed (about 3 GB) in $SDK_SRC/Xcode.app/Contents (xtool 1.20 SDKBuilder).
# COPYFILE_DISABLE=1 keeps macOS tar from adding an AppleDouble ._ file per
# file with extended attributes; the SDK registration fails on them.
#   ssh MAC_HOST 'cd /Applications/Xcode.app/Contents && COPYFILE_DISABLE=1 tar -cf - \
#     Info.plist version.plist \
#     Developer/Toolchains/XcodeDefault.xctoolchain/usr/lib/swift \
#     Developer/Toolchains/XcodeDefault.xctoolchain/usr/lib/swift_static \
#     Developer/Toolchains/XcodeDefault.xctoolchain/usr/lib/clang \
#     Developer/Platforms/iPhoneOS.platform/Info.plist \
#     Developer/Platforms/iPhoneOS.platform/Developer/SDKs \
#     Developer/Platforms/iPhoneOS.platform/Developer/Library \
#     Developer/Platforms/iPhoneOS.platform/Developer/usr/lib \
#     Developer/Platforms/MacOSX.platform/Info.plist \
#     Developer/Platforms/MacOSX.platform/Developer/SDKs \
#     Developer/Platforms/MacOSX.platform/Developer/Library \
#     Developer/Platforms/MacOSX.platform/Developer/usr/lib \
#     Developer/Platforms/iPhoneSimulator.platform/Info.plist \
#     Developer/Platforms/iPhoneSimulator.platform/Developer/SDKs \
#     Developer/Platforms/iPhoneSimulator.platform/Developer/Library \
#     Developer/Platforms/iPhoneSimulator.platform/Developer/usr/lib' \
#   | tar -xf - -C "$SDK_SRC/Xcode.app/Contents"

echo "== 6. Darwin SDK registration =="
toolchain_first_on_path
# Exact match: a broken bundle makes `swift sdk list` print a warning that also
# contains "darwin" (darwin.artifactbundle).
sdk_reg=none
if swift sdk list 2>/dev/null | grep -qx darwin; then
  sdk_reg=$(sdk_state "$DARWIN_SDK_BUNDLE" "$XTOOL_SDK_VERSION")
fi
# A registered SDK from an older xtool is not "done": xtool dev refuses it. Rebuild it below.
if [ "$sdk_reg" = stale ]; then
  sdk_stale_note "$(sdk_bundle_version "$DARWIN_SDK_BUNDLE")" "$XTOOL_SDK_VERSION"
fi
if [ "$sdk_reg" = current ]; then
  echo "Darwin SDK already registered and current ($XTOOL_SDK_VERSION); skipping install."
elif [ -n "${XCODE_XIP:-}" ] && [ -f "$XCODE_XIP" ]; then
  sdk_build_and_install "$XCODE_XIP"
elif [ -d "$SDK_SRC/Xcode.app" ]; then
  sdk_build_and_install "$SDK_SRC/Xcode.app"
else
  echo
  echo "==================================================================="
  echo " One download left: the iOS SDK comes from Apple, inside Xcode.xip."
  echo " No Mac needed — the download works from any OS with a browser."
  echo
  echo " 1. Sign in (free Apple ID):"
  echo "      https://developer.apple.com/download/all/?q=Xcode"
  echo " 2. Download Xcode $(matching_xcode) (.xip). The SDK's Swift must match"
  echo "      swift-bin's (FINDINGS.md items 16 and 22)."
  echo " 3. Re-run:"
  echo "      XCODE_XIP=/path/to/Xcode.xip $0"
  echo
  echo " Already installed before with this script? The SDK cache in"
  echo " $SDK_CACHE may still have the bundle — try: $0 --repair"
  echo "==================================================================="
  exit 1
fi
swift sdk list   # must print: darwin
install_darwin_tools
install_oam

echo "== 6b. CocoaPods (React Native, Expo, Flutter plugins with a Podfile) =="
# User-local and pinned; OMARCHY_APPLE_COCOAPODS=0 skips it, --cocoapods installs it alone later
if [ "${OMARCHY_APPLE_COCOAPODS:-1}" != 0 ]; then
  bash "$(dirname "$0")/cocoapods/install.sh" || echo "WARNING: CocoaPods did not install; retry with $0 --cocoapods"
fi

# Expo/React Native engine (react-native/): only when Node is available (the
# Expo CLI runs on it); OMARCHY_APPLE_EXPO=0 skips it, like CocoaPods above.
if [ "${OMARCHY_APPLE_EXPO:-1}" != 0 ] && command -v node >/dev/null; then
  echo "== 6c. Expo/React Native engine (react-native/setup.sh) =="
  "$(dirname "$0")/react-native/setup.sh" || echo "Expo engine setup failed; re-run react-native/setup.sh after fixing it." >&2
fi

# Rust for iOS (rust/README.md): only when a rustup toolchain is installed; a failure leaves the rest usable
if command -v rustup >/dev/null; then
  echo "== 6d. Rust iOS targets (rust/setup.sh) =="
  "$(dirname "$0")/rust/setup.sh" || echo "Rust iOS setup failed; re-run rust/setup.sh after fixing it." >&2
fi

# If an app that failed against an earlier or broken SDK still fails now, the
# stale module cache is the cause: delete that project's .build directory (or
# build in a fresh copy of the project) and rebuild.

echo "== 7. Apple ID sign-in (interactive, needed before device deploys) =="
echo "Run: $O_BIN/xtool auth"
echo "Done. Next: plug in the iPhone and run ./device-run.sh"

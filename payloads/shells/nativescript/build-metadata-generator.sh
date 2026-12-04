#!/usr/bin/env bash
# NativeScript's iOS metadata generator, built on Linux from the pinned
# NativeScript/ios source. The iOS runtime ships objc-metadata-generator only
# as a macOS binary; an app's link step (internal/nsld.sh) runs it to turn the
# SDK's headers into the metadata JavaScript calls native code through.
#
#   build-metadata-generator.sh            build once (idempotent); print the bin directory
#   build-metadata-generator.sh --check    exit 0 when it is built
#
# The build needs a clang/LLVM development tree (clang's C++ tooling headers,
# libclang-cpp, LLVM) and libxml2 headers. The private Swift toolchain is tried
# first; today it ships libclang.so but not the C++ tooling libraries, so the
# script fails closed with the exact missing files instead of using an
# unpinned toolchain. Point NATIVESCRIPT_LLVM_ROOT at a private LLVM tree, or
# put one at $IDEV_HOME/nativescript/llvm, to keep the build self-contained.
# Otherwise an explicit host clang++ with those development files is the
# documented external prerequisite. No package manager and no sudo.
#
# The source pin is the NativeScript/ios commit in
# internal/platform/config/sources.lock. IDEV_NATIVESCRIPT_COMMIT overrides it
# for a pin bump; the built tree records the compiler in provenance.txt.
set -euo pipefail
here=$(cd "$(dirname "$(readlink -f "$0")")" && pwd)
IDEV_HOME=${IDEV_HOME:-$(dirname "$(dirname "$here")")}
COMMIT=${IDEV_NATIVESCRIPT_COMMIT:-1947334ef7400d05eba37982ac21c50cda5e1688}
root=${IDEV_NATIVESCRIPT_DIR:-$IDEV_HOME/shells/nativescript}
dest=$root/metadata-generator-${COMMIT:0:12}
if [ -x "$dest/bin/objc-metadata-generator" ] && [ -f "$dest/bin/build-step-metadata-generator.py" ]; then
  echo "$dest/bin"
  exit 0
fi
[ "${1:-}" = --check ] && { echo "nativescript: the metadata generator is not built at $dest; run idev nativescript setup --generator" >&2; exit 1; }

fail_missing() {
  echo "nativescript: $* " >&2
  echo "nativescript: set NATIVESCRIPT_LLVM_ROOT to a clang/LLVM development tree (include/, lib/, bin/clang++)" >&2
  echo "nativescript: or install one at $root/llvm; the private Swift toolchain lacks clang's C++ tooling headers and libclang-cpp today" >&2
  exit 1
}

# find_llvm prints "<cxx> <includedir> <libdir> <resource-dir>" for one tree.
find_llvm() {
  local prefix=$1 cxx inc lib res
  [ -x "$prefix/bin/clang++" ] || return 1
  cxx=$prefix/bin/clang++
  inc=$prefix/include
  lib=$prefix/lib
  if [ -x "$prefix/bin/llvm-config" ]; then
    inc=$("$prefix/bin/llvm-config" --includedir 2>/dev/null || echo "$inc")
    lib=$("$prefix/bin/llvm-config" --libdir 2>/dev/null || echo "$lib")
  fi
  res=$("$cxx" -print-resource-dir 2>/dev/null || true)
  [ -f "$inc/clang/Tooling/Tooling.h" ] || return 1
  compgen -G "$lib/libclang-cpp.so*" >/dev/null || compgen -G "$lib/libclang-cpp.a" >/dev/null || return 1
  compgen -G "$lib/libLLVM*.so*" >/dev/null || compgen -G "$lib/libLLVM*.a" >/dev/null || return 1
  [ -n "$res" ] || return 1
  printf '%s\t%s\t%s\t%s\n' "$cxx" "$inc" "$lib" "$res"
}

spec=
for prefix in "${NATIVESCRIPT_LLVM_ROOT:-}" "$root/llvm" "$IDEV_HOME"/toolchains/swift-*/usr; do
  [ -n "$prefix" ] || continue
  if spec=$(find_llvm "$prefix"); then break; fi
  spec=
done
if [ -z "$spec" ]; then
  cxx=${CXX:-clang++}
  if command -v "$cxx" >/dev/null 2>&1; then
    inc=$(llvm-config --includedir 2>/dev/null || echo /usr/include)
    lib=$(llvm-config --libdir 2>/dev/null || echo /usr/lib)
    res=$("$cxx" -print-resource-dir 2>/dev/null || true)
    [ -f "$inc/clang/Tooling/Tooling.h" ] && [ -n "$res" ] && spec=$(printf '%s\t%s\t%s\t%s\n' "$cxx" "$inc" "$lib" "$res")
  fi
fi
[ -n "$spec" ] || fail_missing "no clang/LLVM development tree with clang/Tooling/Tooling.h, libclang-cpp and LLVM was found"
IFS=$'\t' read -r cxx inc libdir resource <<< "$spec"
xml=
for flag in $(xml2-config --cflags 2>/dev/null || pkg-config --cflags libxml-2.0 2>/dev/null || true); do
  case $flag in -I*) xml=${flag#-I} ;; esac
done
[ -n "$xml" ] || xml=/usr/include/libxml2
[ -f "$xml/libxml/xpath.h" ] || fail_missing "libxml2 headers are missing ($xml/libxml/xpath.h)"

git=$(command -v git || true)
[ -n "$git" ] || git=$IDEV_HOME/runtime/bin/git
[ -x "$git" ] || fail_missing "git is missing; run idev setup --runtime"

mkdir -p "$root"
src=$root/.src-$COMMIT
if [ ! -d "$src/.git" ] || [ "$("$git" -C "$src" rev-parse HEAD 2>/dev/null || true)" != "$COMMIT" ]; then
  rm -rf "$src"
  mkdir -p "$src"
  echo "== NativeScript/ios ${COMMIT:0:12}: source"
  "$git" -C "$src" init -q
  "$git" -C "$src" remote add origin https://github.com/NativeScript/ios.git
  "$git" -C "$src" sparse-checkout set metadata-generator
  "$git" -C "$src" fetch -q --depth 1 --filter=blob:none origin "$COMMIT"
  "$git" -C "$src" checkout -q FETCH_HEAD
fi
if "$git" -C "$src" apply --check "$here/metadata-generator-clang22.patch" 2>/dev/null; then
  "$git" -C "$src" apply "$here/metadata-generator-clang22.patch"
elif ! "$git" -C "$src" apply --reverse --check "$here/metadata-generator-clang22.patch" 2>/dev/null; then
  fail_missing "the clang 22 patch does not apply to NativeScript/ios $COMMIT"
fi

jobs=${JOBS:-$(nproc 2>/dev/null || echo 4)}
echo "== NativeScript/ios ${COMMIT:0:12}: metadata generator ($cxx)"
work=$(mktemp -d "$root/.build.XXXXXX")
trap 'rm -rf "$work"' EXIT
mkdir -p "$work/obj" "$work/out/bin"
export cxx inc src work xml
find "$src/metadata-generator/src" -name '*.cpp' | sort | xargs -P "$jobs" -I{} bash -c '
  o="$work/obj/$(echo "${1#$src/metadata-generator/src/}" | tr / _).o"
  exec nice "$cxx" -std=c++17 -O2 -fno-rtti -c "$1" -I"$src/metadata-generator/src" -I"$inc" -I"$xml" -o "$o"' _ {}
"$cxx" "$work"/obj/*.o -o "$work/out/bin/objc-metadata-generator" \
  -L"$libdir" -Wl,-rpath,"$libdir" -lclang-cpp -lLLVM -lxml2
cp "$src/metadata-generator/build-step-metadata-generator.py" "$work/out/bin/"
mkdir -p "$work/out/lib/clang" "$work/out/bin/lib/clang"
ln -s "$resource" "$work/out/lib/clang/$(basename "$resource")"
ln -s "$resource" "$work/out/bin/lib/clang/$(basename "$resource")"
{
  echo "nativescript/ios $COMMIT"
  echo "compiler $cxx"
  echo "includes $inc"
  echo "libraries $libdir"
  "$cxx" --version 2>/dev/null | head -n1 || true
} >"$work/out/provenance.txt"
rm -rf "$dest"
mv "$work/out" "$dest"
echo "$dest/bin"

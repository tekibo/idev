#!/usr/bin/env bash
# Build a .NET for iOS app on Linux with the private SDK (idev dotnet setup first).
#   build.sh [--simulator | --device] [-c Debug|Release] [PROJECT dir or .csproj] [-- msbuild args...]
# --simulator (default): iossimulator-arm64, ad-hoc signed, for the iOS Simulator.
# --device: ios-arm64, unsigned: sign it with your identity and install it.
# The app is compiled with NativeAOT (PublishAot): Mono's AOT compiler is macOS-only.
# The last line names the app: simulator app ready: <path>.app
set -euo pipefail

here=$(dirname "$(readlink -f "$0")")
IDEV_HOME=${IDEV_HOME:?IDEV_HOME is not set}
root=$IDEV_HOME/dotnet
dotnet=$root/sdk/dotnet
mode=simulator config=Debug project=. extra=()
while [ $# -gt 0 ]; do
  case "$1" in
  --simulator) mode=simulator; shift ;;
  --device) mode=device; shift ;;
  -c | --configuration) config=$2; shift 2 ;;
  --) shift; extra=("$@"); break ;;
  -h | --help) sed -n '2,8p' "$0" | sed 's/^# \{0,1\}//'; exit 0 ;;
  -*) echo "dotnet: unknown option $1 (msbuild arguments go after --)" >&2; exit 2 ;;
  *) project=$1; shift ;;
  esac
done
[ -x "$dotnet" ] && [ -f "$root/linuxhost/LinuxHostHook.dll" ] && [ -d "$root/Xcode.app" ] ||
  { echo "dotnet: not set up: run idev dotnet setup" >&2; exit 1; }

if [ -d "$project" ]; then
  csproj=$(find "$project" -maxdepth 1 -name '*.csproj' | sort | head -n 1)
  [ -n "$csproj" ] || { echo "dotnet: no .csproj in $project" >&2; exit 1; }
else
  csproj=$project
fi
dir=$(cd "$(dirname "$csproj")" && pwd)
csproj="$dir/$(basename "$csproj")"

swift_bin=${IDEV_SWIFT_BIN:-$IDEV_HOME/toolchains/swift-6.4.2/usr/bin}
python_bin=${IDEV_PYTHON:-$IDEV_HOME/python/bin/python3}
export DOTNET_ROOT="$root/sdk"
export DOTNET_CLI_HOME="${DOTNET_CLI_HOME:-$root/home}"
export NUGET_PACKAGES="${NUGET_PACKAGES:-$IDEV_HOME/cache/nuget}"
export TMPDIR="${TMPDIR:-$IDEV_HOME/cache/tmp}"
mkdir -p "$TMPDIR" "$DOTNET_CLI_HOME" "$NUGET_PACKAGES"
export DOTNET_CLI_TELEMETRY_OPTOUT=1 DOTNET_NOLOGO=1 DOTNET_SKIP_FIRST_TIME_EXPERIENCE=1
export DOTNET_MULTILEVEL_LOOKUP=0
export PATH="$here/bin:$DOTNET_ROOT:$(dirname "$python_bin"):$swift_bin:$IDEV_HOME/bin:$PATH"
export IDEV_HOME IDEV_PYTHON="$python_bin" IDEV_CLANG="${IDEV_CLANG:-$swift_bin/clang}"
export IDEV_APPLE_TOOLS="${IDEV_APPLE_TOOLS:-$IDEV_HOME/apple-tools}"
# The MSBuild tasks P/Invoke macOS's libc/libSystem (hook/); every MSBuild node gets the hook.
export DOTNET_STARTUP_HOOKS="$root/linuxhost/LinuxHostHook.dll" MSBUILDDISABLENODEREUSE=1

if [ "$mode" = simulator ]; then rid=iossimulator-arm64; else rid=ios-arm64; fi
# NativeAOT is the publish path of the iOS SDK (_IsPublishing); a simulator build takes it the same way.
args=(build "$csproj" -c "$config" -r "$rid" -nodeReuse:false
  -p:PublishAot=true -p:_IsPublishing=true -p:XcodeLocation="$root/Xcode.app")
[ "$mode" = device ] && args+=(-p:EnableCodeSigning=false)
stamp="$dir/obj/.idev-build-stamp"
mkdir -p "$dir/obj" && : >"$stamp"
"$dotnet" "${args[@]}" "${extra[@]}"

app=$(find "$dir/bin/$config" -path "*/$rid/*.app" -prune -newer "$stamp" -print 2>/dev/null | head -n 1)
[ -n "$app" ] || app=$(find "$dir/bin/$config" -path "*/$rid/*.app" -prune -print 2>/dev/null | head -n 1)
[ -n "$app" ] || { echo "dotnet: the build wrote no .app under $dir/bin/$config" >&2; exit 1; }
echo "$mode app ready: $app"

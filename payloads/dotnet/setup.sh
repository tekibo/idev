#!/usr/bin/env bash
# Compatibility entry point for the .NET arm setup. idev owns the pinned SDK,
# workload manifest, and NuGet checks, so this delegates to `idev dotnet setup`
# instead of running Microsoft's unpinned dotnet-install.sh.
set -euo pipefail
here=$(dirname "$(readlink -f "$0")")
if [ -z "${IDEV_HOME:-}" ]; then
  IDEV_HOME=$(dirname "$(dirname "$(dirname "$here")")")
  export IDEV_HOME
fi
idev=${IDEV_BIN:-$IDEV_HOME/bin/idev}
if [ ! -x "$idev" ]; then
  idev=$(command -v idev || true)
fi
[ -n "$idev" ] && [ -x "$idev" ] || {
  echo "dotnet: idev is not installed; run idev dotnet setup from the idev binary" >&2
  exit 1
}
exec "$idev" dotnet setup "$@"

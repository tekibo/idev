# Sourced by the idev Rust arm scripts: where the Darwin SDK and its linker are.
# ios_sdk_paths sim|device sets IOS_BUNDLE, IOS_SDK (the iPhoneSimulator / iPhoneOS SDK), IOS_LD (the bundle's
# ld64.lld, which records the SDK version as Xcode does), IOS_TRIPLE (clang's) and IOS_RUST_TARGET (rustc's).
# DARWIN_SDK_BUNDLE, IOS_SIM_SDK / IOS_DEVICE_SDK and IPHONEOS_DEPLOYMENT_TARGET override. The defaults are the
# idev private root; the SDK is user-supplied from Xcode.xip and is never written by this arm.

ios_sdk_bundle() {
  _ios_b=${DARWIN_SDK_BUNDLE:-${IDEV_HOME:-$HOME/.local/share/idev}/.config/swiftpm/swift-sdks/darwin.artifactbundle}
  [ -d "$_ios_b" ] || { echo "rust/ios: no Darwin SDK at $_ios_b; run idev sdk install <Xcode.xip>" >&2; return 1; }
  IOS_BUNDLE=$_ios_b
}

ios_sdk_paths() {
  ios_sdk_bundle || return 1
  _ios_min=${IPHONEOS_DEPLOYMENT_TARGET:-17.0}
  case "$1" in
    sim)
      IOS_SDK=${IOS_SIM_SDK:-$IOS_BUNDLE/Developer/Platforms/iPhoneSimulator.platform/Developer/SDKs/iPhoneSimulator.sdk}
      IOS_TRIPLE=arm64-apple-ios$_ios_min-simulator
      IOS_RUST_TARGET=aarch64-apple-ios-sim ;;
    device)
      IOS_SDK=${IOS_DEVICE_SDK:-$IOS_BUNDLE/Developer/Platforms/iPhoneOS.platform/Developer/SDKs/iPhoneOS.sdk}
      IOS_TRIPLE=arm64-apple-ios$_ios_min
      IOS_RUST_TARGET=aarch64-apple-ios ;;
    *) echo "ios_sdk_paths: sim or device, not $1" >&2; return 1 ;;
  esac
  [ -d "$IOS_SDK" ] || { echo "rust/ios: $IOS_SDK is missing; run idev sdk install <Xcode.xip>" >&2; return 1; }
  IOS_LD=$IOS_BUNDLE/toolset/bin/ld64.lld
  _ios_swift=${IDEV_SWIFT_BIN:-}
  if [ -z "$_ios_swift" ]; then
    for d in "${IDEV_HOME:-$HOME/.local/share/idev}"/toolchains/swift-*/usr/bin; do
      if [ -x "$d/clang" ]; then _ios_swift=$d; break; fi
    done
  fi
  [ -x "$IOS_LD" ] || IOS_LD=${_ios_swift:+$_ios_swift/ld64.lld}
  [ -x "$IOS_LD" ] ||
    { echo "rust/ios: no ld64.lld in $IOS_BUNDLE or the private Swift; run idev setup --swift" >&2; return 1; }
  IOS_CLANG=${IDEV_CLANG:-${_ios_swift:+$_ios_swift/clang}}
  [ -x "$IOS_CLANG" ] ||
    { echo "rust/ios: no clang in the private Swift toolchain; run idev setup --swift" >&2; return 1; }
  [ -n "$_ios_swift" ] && export IDEV_SWIFT_BIN=$_ios_swift
  unset _ios_swift
  export IPHONEOS_DEPLOYMENT_TARGET=$_ios_min
}

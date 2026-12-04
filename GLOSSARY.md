# idev

The private toolchain that builds and ships iOS-family apps on Linux without Xcode or a Mac.

## Language

### Structure

**idev**:
The CLI and the private root it owns.
_Avoid_: manager, installer, wrapper

**Component**:
One installable part of idev with its own pin, payload and doctor check.
_Avoid_: package, module, plugin

**Payload**:
The files idev installs for one component.
_Avoid_: vendor tree, assets

**Arm**:
A self-contained build system for one app family. Each arm has its own root, engine and environment.
_Avoid_: pipeline, backend, toolchain

**Shared layer**:
The components every arm can use: apple-tools, xtool, pymobiledevice3, rcodesign and ipsw.
_Avoid_: core, common

**Pin**:
The exact upstream commit, version and checksum idev installs.
_Avoid_: lock, version

**Port**:
Copy an upstream feature into idev and adapt it to the idev contract.
_Avoid_: sync, import, merge

**Upstream**:
The `omarchy-apple-dev` project.
_Avoid_: source, vendor

**Phase**:
One independently shippable slice of a release.
_Avoid_: stage, milestone, sprint

### Build

**Engine**:
The program that compiles and links an app.
_Avoid_: compiler, backend

**Front end**:
The program that reads a project and sends the build model to the engine.
_Avoid_: driver, adapter

**PIF**:
The project model Swift Build reads.
_Avoid_: project file, build graph

**RN arm**:
idev's own React Native and Expo build system, built on PIF and Swift Build.
_Avoid_: Expo arm, RN engine

**Xcode arm**:
The generic Xcode, CocoaPods, Carthage, XcodeGen and Tuist build system, built on Swift Build and `xcbuild`.
_Avoid_: iOS arm, native arm

**Flutter arm**, **KMP arm**, **external toolchain arm**:
The Flutter, Kotlin Multiplatform, and .NET/Rust/shell build systems.
_Avoid_: language modules

**CocoaPods layer**:
The shared portable Ruby, CocoaPods gems and Linux shims that all arms use for `pod install`.
_Avoid_: pod tree, gem tree

### Self-contained

**Self-contained**:
Every runtime dependency lives under `$IDEV_HOME`; idev never installs a system package and never runs `sudo`.
_Avoid_: portable, hermetic, bundled

**Host floor**:
The only host requirements: Linux, glibc, `/bin/sh` and coreutils, and USB access already granted.
_Avoid_: prerequisites, dependencies

**Bind mount shim**:
A host mount that keeps a hardcoded path valid when `$IDEV_HOME` lives on external storage.
_Avoid_: symlink, workaround, hack

**Fail closed**:
Stop with a clear message when a required path is absent. Never continue with an empty state.
_Avoid_: fallback, degrade

**Auth state**:
The xtool Apple ID token and the device pairing records.
_Avoid_: credentials, session, login

**Token**:
The xtool Apple ID file at `~/.config/xtool/data/XTLAuthToken`.
_Avoid_: key, secret

**Pairing record**:
The device trust data in the pymobiledevice3 directories.
_Avoid_: trust file, certificate

### Delivery

**Ship**:
Build, sign, validate and optionally upload an app.
_Avoid_: release, deploy

**Device run**:
Install, launch and optionally debug an app on a physical device.
_Avoid_: deploy, flash

**Verification matrix**:
The public record of what each feature has passed: `device-verified`, `build-only` or `refused`.
_Avoid_: test plan, checklist

**Gate**:
A check that blocks a phase or a pin bump.
_Avoid_: criterion, threshold

**Receipt**:
Upstream evidence for a run. idev records the result, not the receipt.
_Avoid_: proof, log

**Refusal**:
A feature upstream does not support on Linux, recorded with its reason.
_Avoid_: gap, limitation

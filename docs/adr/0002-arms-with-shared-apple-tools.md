# Arms with one shared layer

Upstream now covers generic Xcode and CocoaPods builds, but it does not have idev's RN arm. idev keeps separate arms — RN, xcode, Flutter, KMP, and the external toolchains — each with its own root, engine and environment. All arms share apple-tools, xtool, pymobiledevice3, rcodesign and ipsw. `idev build` routes a project to its arm; `idev xcodebuild` refuses RN and Expo projects. The RN arm and the xcode arm are not unified until upstream's RN-on-Swift-Build path is complete and parity is proven.

## Consequences

- Some shims exist in more than one arm until the shared layer absorbs them.
- An upstream change to `flutter/`, `swiftbuild/` or `cocoapods/` lands in one arm, not across the tree.
- RN cannot regress because a generic Xcode feature changed the shared environment.

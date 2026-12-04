# CocoaPods layer provenance

The Linux hooks and shims are ported from `omarchy-apple-dev` at the port target
`32ec8dcbdf4c91f8145fa3cf987e0aed4e2bb1f8`:

- `cocoapods/linux.rb` and `cocoapods/node-linux.js`
- `cocoapods/shims/{codesign,command,ditto,plutil}`
- `cocoapods/gems.lock`

`cocoapods/install.sh` and `cocoapods/pod.in` are the pin and wrapper reference;
idev keeps its own installer, wrapper and Expo autolinking patch. The portable
Ruby URL and SHA-256 live in `internal/platform/config/sources.lock`. Each gem
is pinned by name and version in `gems.lock`; RubyGems verifies the downloaded
package checksums.

Upstream is MIT-licensed. idev changes: relative private-root paths, the
`IDEV_HOME` codesign lookup, the one-preload choice in the wrapper, and the
idev-owned Expo patch call.

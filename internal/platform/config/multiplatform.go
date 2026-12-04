package config

import "path/filepath"

// MultiPlatformLock is the x86sim fork pin set for the multi-platform phase.
// The base xtool pin and SDK stamp stay untouched.
type MultiPlatformLock struct {
	XtoolRepo   string         `json:"xtool_repo"`
	XtoolSHA    string         `json:"xtool_sha"`
	XtoolURL    string         `json:"xtool_url"`
	XtoolSHA256 string         `json:"xtool_sha256"`
	SDKStamp    string         `json:"sdk_stamp"`
	DarwinTools DarwinToolsPin `json:"darwin_tools"`
	AssetKit    AssetKitPin    `json:"assetkit"`
	OAMRuntime  OAMRuntimePin  `json:"oam_runtime"`
	Xcode       XcodePin       `json:"xcode"`
}

// DarwinToolsPin is the full-SDK toolset release.
type DarwinToolsPin struct {
	Version    string     `json:"version"`
	Repo       string     `json:"repo"`
	Commit     string     `json:"commit"`
	LLVMRepo   string     `json:"llvm_repo"`
	LLVMCommit string     `json:"llvm_commit"`
	AMD64      ArchivePin `json:"amd64"`
	ARM64      ArchivePin `json:"arm64"`
}

// AssetKitPin is the actool AssetKit fork.
type AssetKitPin struct {
	Repo           string `json:"repo"`
	Commit         string `json:"commit"`
	SwiftPNGCommit string `json:"swift_png_commit"`
	HCommit        string `json:"h_commit"`
}

// OAMRuntimePin is the OpenAppleMacros runtime archive xtool downloads.
type OAMRuntimePin struct {
	Version string     `json:"version"`
	AMD64   ArchivePin `json:"amd64"`
	ARM64   ArchivePin `json:"arm64"`
}

// XcodePin records the user-supplied Xcode range.
type XcodePin struct {
	MinVersion string `json:"min_version"`
	Verified   string `json:"verified"`
}

// MultiPlatform returns the multi-platform pin set.
func (c Config) MultiPlatform() MultiPlatformLock {
	return c.Lock.AppleDev.MultiPlatform
}

// MultiPlatformActive reports the multi-platform xtool should front the base.
func (c Config) MultiPlatformActive() bool {
	return c.MultiPlatformXtoolReady() && c.SDKStamp() == c.MultiPlatform().SDKStamp
}

// MultiPlatformXtoolRoot returns the separate multi-platform xtool root.
func (c Config) MultiPlatformXtoolRoot() string {
	return c.Path("lib", "xtool-mp", c.Lock.AppleDev.MultiPlatform.XtoolSHA)
}

// MultiPlatformXtoolBin returns the multi-platform xtool binary.
func (c Config) MultiPlatformXtoolBin() string {
	return filepath.Join(c.MultiPlatformXtoolRoot(), "xtool")
}

// MultiPlatformXtoolSource returns the cached multi-platform xtool source.
func (c Config) MultiPlatformXtoolSource() string {
	return c.Path("cache", "src", "xtool-mp-"+c.Lock.AppleDev.MultiPlatform.XtoolSHA)
}

// MultiPlatformXtoolReady reports an installed multi-platform xtool.
func (c Config) MultiPlatformXtoolReady() bool {
	return IsExec(c.MultiPlatformXtoolBin())
}

// MultiPlatformToolset returns the toolset archive for this host arch.
func (c Config) MultiPlatformToolset() (ArchivePin, bool) {
	pin := c.Lock.AppleDev.MultiPlatform.DarwinTools
	switch c.RuntimePackageArch() {
	case "amd64":
		return pin.AMD64, pin.AMD64.URL != ""
	case "arm64":
		return pin.ARM64, pin.ARM64.URL != ""
	default:
		return ArchivePin{}, false
	}
}

// MultiPlatformOAM returns the OAM runtime archive for this host arch.
func (c Config) MultiPlatformOAM() (ArchivePin, bool) {
	pin := c.Lock.AppleDev.MultiPlatform.OAMRuntime
	switch c.RuntimePackageArch() {
	case "amd64":
		return pin.AMD64, pin.AMD64.URL != ""
	case "arm64":
		return pin.ARM64, pin.ARM64.URL != ""
	default:
		return ArchivePin{}, false
	}
}

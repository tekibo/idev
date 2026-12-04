package config

import (
	_ "embed"
	"encoding/json"
)

//go:embed sources.lock
var defaultLock []byte

// ArchivePin is one downloaded archive.
type ArchivePin struct {
	URL    string `json:"url"`
	SHA256 string `json:"sha256"`
}

// BinaryPin is one per-arch official binary pin.
type BinaryPin struct {
	Version string     `json:"version"`
	AMD64   ArchivePin `json:"amd64"`
	ARM64   ArchivePin `json:"arm64"`
}

// SwiftBuildPin is the idev Swift Build source pin.
type SwiftBuildPin struct {
	Repo string `json:"repo"`
	SHA  string `json:"sha"`
}

// NodePin is the official Node runtime pin plus its checksum list.
type NodePin struct {
	Version string     `json:"version"`
	Shasums ArchivePin `json:"shasums"`
	AMD64   ArchivePin `json:"amd64"`
	ARM64   ArchivePin `json:"arm64"`
}

// RustPin is the private rustup bootstrap and toolchain pin.
type RustPin struct {
	Version       string     `json:"version"`
	RustupVersion string     `json:"rustup_version"`
	Targets       []string   `json:"targets"`
	AMD64         ArchivePin `json:"amd64"`
	ARM64         ArchivePin `json:"arm64"`
}

// NativescriptPin is the pinned NativeScript/ios metadata-generator source.
type NativescriptPin struct {
	Repo   string `json:"repo"`
	Commit string `json:"commit"`
}

// SourcePin is one pinned source build: the repository, release tag and commit.
type SourcePin struct {
	Repo    string `json:"repo"`
	Version string `json:"version"`
	Commit  string `json:"commit"`
}

// XcodeToolsPin is the Carthage, XcodeGen and Tuist source pins.
type XcodeToolsPin struct {
	Carthage SourcePin `json:"carthage"`
	Xcodegen SourcePin `json:"xcodegen"`
	Tuist    SourcePin `json:"tuist"`
}

// ShellsPin is the npm CLI version pin for the JavaScript shells.
type ShellsPin struct {
	Registry     string `json:"registry"`
	CapacitorCLI string `json:"capacitor_cli"`
	CordovaCLI   string `json:"cordova_cli"`
}

// AppleDevLock is the maintainer provenance lock.
type AppleDevLock struct {
	Repo          string            `json:"repo"`
	Commit        string            `json:"commit"`
	XtoolRepo     string            `json:"xtool_repo"`
	XtoolSHA      string            `json:"xtool_sha"`
	OamRepo       string            `json:"oam_repo"`
	OamSHA        string            `json:"oam_sha"`
	SDKStamp      string            `json:"sdk_stamp"`
	MultiPlatform MultiPlatformLock `json:"multi_platform"`
	Rcodesign     BinaryPin         `json:"rcodesign"`
	Ipsw          BinaryPin         `json:"ipsw"`
}

// IdevLock is the maintainer pin for the React Native and Expo stack.
type IdevLock struct {
	Python          BinaryPin       `json:"python"`
	Pymobiledevice3 string          `json:"pymobiledevice3"`
	Cocoapods       string          `json:"cocoapods"`
	Ruby            BinaryPin       `json:"ruby"`
	SwiftBuild      SwiftBuildPin   `json:"swift_build"`
	Node            NodePin         `json:"node"`
	Sweetpad        BinaryPin       `json:"sweetpad"`
	Dotnet          DotnetPin       `json:"dotnet"`
	Rust            RustPin         `json:"rust"`
	Nativescript    NativescriptPin `json:"nativescript"`
	Games           GamesPin        `json:"games"`
	XcodeTools      XcodeToolsPin   `json:"xcode_tools"`
	Shells          ShellsPin       `json:"shells"`
	Glibc           GlibcPin        `json:"glibc"`
}

// Lock is the pinned upstream provenance and idev stack.
type Lock struct {
	AppleDev AppleDevLock `json:"apple_dev"`
	Idev     IdevLock     `json:"idev"`
	Runtime  RuntimeLock  `json:"runtime"`
}

// LoadLock reads the embedded maintainer lock.
func LoadLock() (Lock, error) {
	var lock Lock
	if err := json.Unmarshal(defaultLock, &lock); err != nil {
		return Lock{}, err
	}
	return lock, validateLock(lock)
}

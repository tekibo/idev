package config

import (
	"encoding/hex"
	"fmt"
	"strings"
)

// MultiPlatformSDKStamp is the x86sim SDK stamp for this phase.
const MultiPlatformSDKStamp = "epoch=6,darwinTools=1.2.0-x86sim.1,oam=1.4.1"

func validateMultiPlatform(mp MultiPlatformLock) error {
	if !validHex(mp.XtoolSHA, 40) {
		return fmt.Errorf("lock: multi-platform xtool SHA %q is not a commit", mp.XtoolSHA)
	}
	if !validHex(mp.XtoolSHA256, 64) {
		return fmt.Errorf("lock: multi-platform xtool archive SHA-256 is invalid")
	}
	if err := validateURL("multi-platform xtool source", mp.XtoolURL); err != nil {
		return err
	}
	if mp.SDKStamp != MultiPlatformSDKStamp {
		return fmt.Errorf("lock: multi-platform SDK stamp %q is not %q", mp.SDKStamp, MultiPlatformSDKStamp)
	}
	tools := mp.DarwinTools
	if tools.Version == "" || !validHex(tools.Commit, 40) || !validHex(tools.LLVMCommit, 40) {
		return fmt.Errorf("lock: multi-platform Darwin tools pin is incomplete")
	}
	if err := validateURL("Darwin tools repo", tools.Repo); err != nil {
		return err
	}
	if err := validateURL("LLVM repo", tools.LLVMRepo); err != nil {
		return err
	}
	if err := validateArchives("Darwin tools", tools.AMD64, tools.ARM64); err != nil {
		return err
	}
	assets := mp.AssetKit
	if !validHex(assets.Commit, 40) || !validHex(assets.SwiftPNGCommit, 40) || !validHex(assets.HCommit, 40) {
		return fmt.Errorf("lock: multi-platform AssetKit pin is incomplete")
	}
	if err := validateURL("AssetKit repo", assets.Repo); err != nil {
		return err
	}
	if mp.OAMRuntime.Version == "" {
		return fmt.Errorf("lock: multi-platform OAM runtime version is empty")
	}
	if err := validateArchives("OAM runtime", mp.OAMRuntime.AMD64, mp.OAMRuntime.ARM64); err != nil {
		return err
	}
	if mp.Xcode.MinVersion == "" || mp.Xcode.Verified == "" {
		return fmt.Errorf("lock: multi-platform Xcode range is empty")
	}
	return nil
}

func validateArchives(label string, pins ...ArchivePin) error {
	for index, pin := range pins {
		arch := []string{"amd64", "arm64"}[index]
		if err := validateURL(label+" "+arch, pin.URL); err != nil {
			return err
		}
		if !validHex(pin.SHA256, 64) {
			return fmt.Errorf("lock: %s %s SHA-256 is invalid", label, arch)
		}
	}
	return nil
}

func validateURL(label, value string) error {
	if !strings.HasPrefix(value, "https://") || len(value) <= len("https://") {
		return fmt.Errorf("lock: %s URL %q is not https", label, value)
	}
	return nil
}

func validHex(value string, size int) bool {
	if len(value) != size {
		return false
	}
	_, err := hex.DecodeString(value)
	return err == nil
}

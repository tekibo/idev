package config

import (
	"encoding/hex"
	"errors"
	"fmt"
)

// validateIdevPins checks the private runtime pins owned by idev.
func validateIdevPins(idev IdevLock) error {
	node := idev.Node
	if node.Version == "" || node.Shasums.URL == "" || node.Shasums.SHA256 == "" ||
		node.AMD64.URL == "" || node.AMD64.SHA256 == "" ||
		node.ARM64.URL == "" || node.ARM64.SHA256 == "" {
		return errors.New("lock: Node pin is empty")
	}
	dotnet := idev.Dotnet
	if dotnet.Channel == "" || dotnet.Version == "" ||
		dotnet.AMD64.URL == "" || dotnet.AMD64.SHA256 == "" ||
		dotnet.ARM64.URL == "" || dotnet.ARM64.SHA256 == "" {
		return errors.New("lock: .NET SDK pin is empty")
	}
	workload := dotnet.Workload
	if workload.IOSVersion == "" || workload.ManifestID == "" || workload.Version == "" ||
		workload.URL == "" || workload.SHA256 == "" || workload.SHA512 == "" {
		return errors.New("lock: .NET iOS workload pin is empty")
	}
	nativescript := idev.Nativescript
	if nativescript.Repo == "" || nativescript.Commit == "" {
		return errors.New("lock: NativeScript/ios pin is empty")
	}
	for _, item := range []struct {
		name string
		pin  SourcePin
	}{
		{"carthage", idev.XcodeTools.Carthage},
		{"xcodegen", idev.XcodeTools.Xcodegen},
		{"tuist", idev.XcodeTools.Tuist},
	} {
		if err := validateSourcePin(item.name, item.pin); err != nil {
			return err
		}
	}
	return nil
}

func validateSourcePin(name string, pin SourcePin) error {
	if pin.Repo == "" || pin.Version == "" || len(pin.Commit) != 40 {
		return fmt.Errorf("lock: xcode-tools %s source pin is incomplete", name)
	}
	if _, err := hex.DecodeString(pin.Commit); err != nil {
		return fmt.Errorf("lock: xcode-tools %s commit is not hexadecimal", name)
	}
	return nil
}

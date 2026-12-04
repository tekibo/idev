package config

import "errors"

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
	return nil
}

package config

// DotnetWorkloadPin is the pinned default .NET for iOS workload manifest.
type DotnetWorkloadPin struct {
	IOSVersion string `json:"ios_version"`
	ManifestID string `json:"manifest_id"`
	Version    string `json:"version"`
	URL        string `json:"url"`
	SHA256     string `json:"sha256"`
	SHA512     string `json:"sha512"`
	Source     string `json:"source"`
}

// DotnetPin is the private .NET SDK and iOS workload pin.
type DotnetPin struct {
	Channel  string            `json:"channel"`
	Version  string            `json:"version"`
	AMD64    ArchivePin        `json:"amd64"`
	ARM64    ArchivePin        `json:"arm64"`
	Workload DotnetWorkloadPin `json:"workload"`
}

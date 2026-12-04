package config

// RuntimePackage is one pinned prebuilt package in the native runtime.
type RuntimePackage struct {
	Name    string `json:"name"`
	Version string `json:"version"`
	Repo    string `json:"repo"`
	URL     string `json:"url"`
	SHA256  string `json:"sha256"`
}

// RuntimeArch is the package set and musl loader for one host architecture.
type RuntimeArch struct {
	Loader   string           `json:"loader"`
	Packages []RuntimePackage `json:"packages"`
}

// RuntimeComponent is one logical component inside the native runtime.
type RuntimeComponent struct {
	Version string   `json:"version"`
	Bins    []string `json:"bins"`
}

// RuntimeLock is the pinned prebuilt native runtime.
type RuntimeLock struct {
	Base       string                      `json:"base"`
	Arch       map[string]RuntimeArch      `json:"arch"`
	Components map[string]RuntimeComponent `json:"components"`
}

package config

import "errors"

// GlibcArchPin is the libc development package, GCC runtime package, C++
// development package and sqlite3 development package for one architecture.
// The release ships their headers, crt objects and link stubs so a clean host
// can compile host tools without system development packages.
type GlibcArchPin struct {
	Libc   ArchivePin `json:"libc"`
	GCC    ArchivePin `json:"gcc"`
	CXX    ArchivePin `json:"cxx"`
	SQLite ArchivePin `json:"sqlite"`
}

// GlibcPin is the private glibc development sysroot pin.
type GlibcPin struct {
	Version             string       `json:"version"`
	LinuxHeadersVersion string       `json:"linux_headers_version"`
	GCCVersion          string       `json:"gcc_version"`
	LinuxHeaders        ArchivePin   `json:"linux_headers"`
	AMD64               GlibcArchPin `json:"amd64"`
	ARM64               GlibcArchPin `json:"arm64"`
}

func validateGlibc(pin GlibcPin) error {
	if pin.Version == "" || pin.GCCVersion == "" || pin.LinuxHeadersVersion == "" {
		return errors.New("lock: glibc development pin is empty")
	}
	for label, arch := range map[string]GlibcArchPin{"amd64": pin.AMD64, "arm64": pin.ARM64} {
		if arch.Libc.URL == "" || arch.Libc.SHA256 == "" || arch.GCC.URL == "" || arch.GCC.SHA256 == "" ||
			arch.CXX.URL == "" || arch.CXX.SHA256 == "" || arch.SQLite.URL == "" || arch.SQLite.SHA256 == "" {
			return errors.New("lock: glibc " + label + " pin is empty")
		}
	}
	if pin.LinuxHeaders.URL == "" || pin.LinuxHeaders.SHA256 == "" {
		return errors.New("lock: glibc linux headers pin is empty")
	}
	return nil
}

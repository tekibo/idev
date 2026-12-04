package dotnet

import (
	"context"
	"crypto/sha512"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/tekibo/idev/internal/platform/download"
)

// packageIndex is NuGet's flat-container version list.
type packageIndex struct {
	Versions []string `json:"versions"`
}

// catalogEntry is NuGet's registration entry.
type catalogEntry struct {
	CatalogEntry string `json:"catalogEntry"`
}

// catalog is the catalog document's package hash.
type catalog struct {
	PackageHash string `json:"packageHash"`
}

// resolveWorkloadVersion picks the newest stable manifest for one iOS version.
func resolveWorkloadVersion(ctx context.Context, id, iosVersion string) (string, error) {
	data, err := download.Bytes(ctx, "https://api.nuget.org/v3-flatcontainer/"+id+"/index.json")
	if err != nil {
		return "", err
	}
	var index packageIndex
	if err := json.Unmarshal(data, &index); err != nil {
		return "", err
	}
	picked := ""
	for _, version := range index.Versions {
		cut := strings.LastIndex(version, ".")
		if strings.Contains(version, "-") || cut < 0 {
			continue
		}
		if version[:cut] == iosVersion && newer(version, picked) {
			picked = version
		}
	}
	if picked == "" {
		return "", fmt.Errorf("no iOS workload for iOS %s in NuGet's %s", iosVersion, id)
	}
	return picked, nil
}

func newer(candidate, current string) bool {
	return current == "" || versionLess(current, candidate)
}

// nugetHash returns the catalog SHA-512 for one package.
func nugetHash(ctx context.Context, source string) (string, error) {
	data, err := download.Bytes(ctx, source)
	if err != nil {
		return "", err
	}
	var entry catalogEntry
	if err := json.Unmarshal(data, &entry); err != nil {
		return "", err
	}
	if entry.CatalogEntry == "" {
		return "", fmt.Errorf("NuGet registration has no catalog entry: %s", source)
	}
	data, err = download.Bytes(ctx, entry.CatalogEntry)
	if err != nil {
		return "", err
	}
	var hash catalog
	if err := json.Unmarshal(data, &hash); err != nil {
		return "", err
	}
	return hash.PackageHash, nil
}

// verifySHA512 checks a NuGet package against the catalog's base64 SHA-512.
func verifySHA512(data []byte, expected string) error {
	sum := sha512.Sum512(data)
	actual := base64.StdEncoding.EncodeToString(sum[:])
	if actual != expected {
		return fmt.Errorf("NuGet package SHA-512 does not match the catalog")
	}
	return nil
}

package pymobile

import (
	_ "embed"
	"fmt"
	"runtime"
	"strings"
)

//go:embed requirements-amd64.lock
var requirementsAMD64 []byte

//go:embed requirements-arm64.lock
var requirementsARM64 []byte

// requirements returns the hash-locked wheel set for this host architecture.
func requirements(version string) ([]byte, error) {
	var data []byte
	switch runtime.GOARCH {
	case "amd64":
		data = requirementsAMD64
	case "arm64":
		data = requirementsARM64
	default:
		return nil, fmt.Errorf("pymobiledevice3: no hash lock for %s", runtime.GOARCH)
	}
	pin := "pymobiledevice3==" + version
	if !strings.Contains(string(data), pin) {
		return nil, fmt.Errorf("pymobiledevice3: hash lock does not pin %s", pin)
	}
	return data, nil
}

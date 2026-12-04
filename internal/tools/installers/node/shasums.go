package node

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// verifyShasum checks the official checksum list for one tarball.
func verifyShasum(file, name, expected string) error {
	handle, err := os.Open(file)
	if err != nil {
		return err
	}
	defer func() { _ = handle.Close() }()
	scanner := bufio.NewScanner(handle)
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) != 2 || fields[1] != name {
			continue
		}
		actual := strings.ToLower(fields[0])
		if actual != strings.ToLower(expected) {
			return fmt.Errorf("node: %s is %s in %s, pinned %s", name, actual, file, expected)
		}
		return nil
	}
	if err := scanner.Err(); err != nil {
		return err
	}
	return fmt.Errorf("node: %s is not listed in %s", name, file)
}

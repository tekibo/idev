package cocoapods

import (
	"bufio"
	_ "embed"
	"errors"
	"fmt"
	"strings"
)

//go:embed gems.lock
var gemsLock string

// Gem is one pinned gem.
type Gem struct {
	Name    string
	Version string
}

// Gems returns the pinned gem set from the upstream lock.
func Gems() ([]Gem, error) {
	var gems []Gem
	scanner := bufio.NewScanner(strings.NewReader(gemsLock))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) != 2 {
			return nil, fmt.Errorf("gems.lock: malformed line %q", line)
		}
		gems = append(gems, Gem{Name: fields[0], Version: fields[1]})
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	if len(gems) == 0 {
		return nil, errors.New("gems.lock: no gems")
	}
	return gems, nil
}

package core

import "github.com/tekibo/idev/internal/tools/xtool"

// ConnectedDevices lists the devices the private transport can see.
func (s *Services) ConnectedDevices() ([]xtool.Device, error) {
	return s.Device.ConnectedDevices()
}

// +build !windows

package internal

import (
	ser "github.com/mikepb/go-serial"
)

func (s SPMKConnection) GetAvailablePorts() []string {
	info, err := ser.ListPorts()
	if err != nil {
		s.log.Errorf("SPMKConnection.GetAvailablePorts: %v", err)
		return nil
	}

	ports := make([]string, 0, len(info))
	for _, p := range info {
		ports = append(ports, p.Name())
	}

	return ports
}

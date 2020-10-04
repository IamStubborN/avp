// +build !windows

package repository

import (
	ser "github.com/mikepb/go-serial"
	"github.com/pkg/errors"
)

func (s SPMK) GetAvailablePorts() ([]string, error) {
	info, err := ser.ListPorts()
	if err != nil {
		return nil, errors.Errorf("SPMK.GetAvailablePorts: %v", err)
	}

	ports := make([]string, 0, len(info))
	for _, p := range info {
		ports = append(ports, p.Name())
	}

	return ports, nil
}

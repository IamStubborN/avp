// +build windows

package repository

import (
	"github.com/pkg/errors"
	"golang.org/x/sys/windows/registry"
)

func (s Settings) GetAvailablePorts() ([]string, error) {
	// Open the key
	k, err := registry.OpenKey(registry.LOCAL_MACHINE, `HARDWARE\\DEVICEMAP\\SERIALCOMM`, registry.QUERY_VALUE)
	if err != nil {
		return nil, errors.Errorf("failed open registry: %v", err)
	}
	defer k.Close()

	// Get the key info
	ki, err := k.Stat()
	if err != nil {
		return nil, errors.Errorf("failed get stat from registry: %v", err)
	}

	s.logger.Infof("SubkeyCount: %d ValueCount: %d", ki.SubKeyCount, ki.ValueCount)

	// Get the value count
	q, err := k.ReadValueNames(int(ki.ValueCount))
	if err != nil {
		return nil, errors.Errorf("failed to ReadValueNames: %v", err)
	}
	ports := make([]string, ki.ValueCount)

	// List all the string value
	for i, test := range q {
		q, _, err := k.GetStringValue(test)
		if err != nil {
			return nil, errors.Errorf("failed to GetStringValue: %v", err)
		}
		ports[i] = q
	}

	return ports, nil
}

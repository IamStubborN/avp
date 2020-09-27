// +build windows

package internal

import (
	"golang.org/x/sys/windows/registry"
)

func (s SPMKConnection) GetAvailablePorts() []string {
	// Open the key
	k, err := registry.OpenKey(registry.LOCAL_MACHINE, `HARDWARE\\DEVICEMAP\\SERIALCOMM`, registry.QUERY_VALUE)
	if err != nil {
		s.log.Errorf("can't open registry: %v", err)
		return nil
	}
	defer k.Close()

	// Get the key info
	ki, err := k.Stat()
	if err != nil {
		s.log.Errorf("can't get stat from registry: %v", err)
		return nil
	}

	s.log.Infof("SubkeyCount: %d ValueCount: %d\n", ki.SubKeyCount, ki.ValueCount)

	// Get the value count
	q, err := k.ReadValueNames(int(ki.ValueCount))
	if err != nil {
		s.log.Errorf("can't ReadValueNames: %v", err)
		return nil
	}
	kvalue := make([]string, ki.ValueCount)

	// List all the string value
	for i, test := range q {
		q, _, err := k.GetStringValue(test)
		if err != nil {
			s.log.Errorf("can't GetStringValue: %v", err)
			return nil
		}
		kvalue[i] = q
	}

	s.log.Infof("kvalues: %v", kvalue)

	return kvalue
}

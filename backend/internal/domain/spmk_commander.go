package domain

import (
	"bytes"
	"encoding/binary"

	"github.com/pkg/errors"
	"github.com/sirupsen/logrus"
)

const (
	mmh2o unit = iota
	mmhg  unit = iota
	mbar  unit = iota
	bar   unit = iota
	psi   unit = iota
	pa    unit = iota
	mpa   unit = iota
	kpa   unit = iota
	inhg  unit = iota + 2
	inh2o unit = iota + 2
	kgcm2 unit = iota + 2
)

var (
	confirmCommand    = []byte{0x10, 0x01}
	pressureCommand   = []byte{0x30, 0x60}
	setZeroCommand    = []byte{0x20, 0x0C}
	changeUnitCommand = []byte{0x20, 0x06}
)

type (
	unit uint8

	SPMKCommander struct {
		address byte
		logger  *logrus.Entry
	}

	confirmResponse struct {
		Prefix  [2]byte
		Address uint8
		Len     uint8
	}

	pressureResponse struct {
		Prefix      [2]byte
		Address     uint8
		Len         uint8
		Command     [2]uint8
		TypeCommand uint8
		Pressure    float32
		Unit        uint8
	}

	PressureResult struct {
		Pressure float32 `json:"pressure"`
		Unit     string  `json:"unit"`
	}
)

func (pr PressureResult) Map() map[string]interface{} {
	return map[string]interface{}{
		"pressure": pr.Pressure,
		"unit":     pr.Unit,
	}
}

func (u unit) String() string {
	switch u {
	case mmh2o:
		return "mmH₂O"
	case mmhg:
		return "mmHg"
	case mbar:
		return "mbar"
	case bar:
		return "bar"
	case psi:
		return "psi"
	case pa:
		return "pa"
	case mpa:
		return "MPa"
	case kpa:
		return "KPa"
	case inhg:
		return "inHg"
	case inh2o:
		return "inH₂O"
	case kgcm2:
		return "kg/cm²"
	}

	return ""
}

func NewSPMKCommander(logger *logrus.Logger) *SPMKCommander {
	return &SPMKCommander{logger: logger.WithFields(logrus.Fields{"component": "spmk_commander"})}
}

func (c SPMKCommander) ConfirmRequest() []byte {
	return c.CreateRequest(c.address, 0x03, confirmCommand, 0x01)
}

func (c SPMKCommander) PressureRequest() []byte {
	return c.CreateRequest(c.address, 0x03, pressureCommand, 0x01)
}

func (c SPMKCommander) SetZeroRequest() []byte {
	return c.CreateRequest(c.address, 0x03, setZeroCommand, 0x00)
}

func (c SPMKCommander) ChangeUnitRequest(unit string) []byte {
	return c.CreateRequest(c.address, 0x04, changeUnitCommand, 0x00, byte(toByte(unit)))
}

func (c SPMKCommander) ChangeUnitResponse(data []byte) error {
	var resp confirmResponse
	if err := binary.Read(bytes.NewBuffer(data), binary.BigEndian, &resp); err != nil {
		return errors.WithMessage(err, "can't binary read to struct")
	}

	if resp.Len == 0 || resp.Address == 0 {
		return errors.Errorf("validation error: resp.Len = %v, resp.Address = %v", resp.Len, resp.Address)
	}

	c.logger.Debugf("change unit response: %+v", resp)

	return nil
}

func (c SPMKCommander) ConfirmResponse(data []byte) error {
	var resp confirmResponse
	if err := binary.Read(bytes.NewBuffer(data), binary.BigEndian, &resp); err != nil {
		return errors.WithMessage(err, "can't binary read to struct")
	}

	if resp.Len == 0 || resp.Address == 0 {
		return errors.Errorf("validation error: resp.Len = %v, resp.Address = %v", resp.Len, resp.Address)
	}

	c.logger.Debugf("confirm response: %+v", resp)

	return nil
}

func (c SPMKCommander) SetZeroResponse(data []byte) error {
	var resp confirmResponse
	if err := binary.Read(bytes.NewBuffer(data), binary.BigEndian, &resp); err != nil {
		return errors.WithMessage(err, "can't binary read to struct")
	}

	if resp.Len == 0 || resp.Address == 0 {
		return errors.Errorf("validation error: resp.Len = %v, resp.Address = %v", resp.Len, resp.Address)
	}

	c.logger.Debugf("setZero response: %+v", resp)

	return nil
}

func (c SPMKCommander) PressureResponse(data []byte) (*PressureResult, error) {
	var resp pressureResponse
	if err := binary.Read(bytes.NewBuffer(data), binary.BigEndian, &resp); err != nil {
		return nil, errors.WithMessage(err, "can't binary read to struct")
	}

	c.logger.Infof("%+v", resp)

	if resp.Address != c.address || resp.Len != 8 || resp.Pressure == 0 {
		c.logger.Warnf("%+v", resp)
		return nil, errors.Errorf("validation error: resp.Len = %v, resp.Address = %v", resp.Len, resp.Address)
	}

	c.logger.Debugf("pressure response: %+v", resp)

	return &PressureResult{
		Pressure: resp.Pressure,
		Unit:     unit(resp.Unit).String(),
	}, nil
}

func (c SPMKCommander) CreateRequest(address, length byte, command []byte, typ ...byte) []byte {
	result := []byte{0x55, 0x55}

	args := []byte{address, length}
	args = append(args, command...)
	args = append(args, typ...)

	var xor uint8

	for _, b := range args {
		xor ^= b
	}

	result = append(result, args...)
	result = append(result, xor, 0xaa, 0xaa)

	return result
}

func (c *SPMKCommander) SetAddress(address byte) {
	c.address = address
}

func toByte(unit string) unit {
	switch unit {
	case "mmH₂O":
		return mmh2o
	case "mmHg":
		return mmhg
	case "mbar":
		return mbar
	case "bar":
		return bar
	case "psi":
		return psi
	case "pa":
		return pa
	case "MPa":
		return mpa
	case "KPa":
		return kpa
	case "inHg":
		return inhg - 2
	case "inH₂O":
		return inh2o - 2
	case "kg/cm²":
		return kgcm2 - 2
	}

	return 0
}

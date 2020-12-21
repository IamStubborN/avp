package repository

import (
	"bytes"
	"encoding/binary"
	"sync"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/goburrow/modbus"
	"github.com/pkg/errors"
	"github.com/sirupsen/logrus"

	"avp/backend/internal/domain"
)

const (
	vpgParity   = "N"
	vpgDataBits = 8
	vpgStopBits = 1
	vpgTimeout  = time.Second * 2
)

type VPG struct {
	mutex     sync.Mutex
	client    modbus.Client
	handler   *modbus.RTUClientHandler
	validator *validator.Validate
	logger    *logrus.Entry
}

func NewVPGRepository(l *logrus.Logger) *VPG {
	return &VPG{
		mutex:     sync.Mutex{},
		validator: validator.New(),
		logger:    l.WithFields(logrus.Fields{"component": "repository.VPG"}),
	}
}

func (v *VPG) CheckConnection(address byte, port string, baud int) error {
	v.mutex.Lock()
	defer v.mutex.Unlock()

	if v.handler != nil {
		if err := v.handler.Close(); err != nil {
			return errors.WithMessage(err, "failed to close opened connection")
		}
	}

	handler := modbus.NewRTUClientHandler(port)
	handler.BaudRate = baud
	handler.DataBits = vpgDataBits
	handler.Parity = vpgParity
	handler.StopBits = vpgStopBits
	handler.SlaveId = address
	handler.Timeout = vpgTimeout

	if err := handler.Connect(); err != nil {
		errClose := handler.Close()
		if errClose != nil {
			err = errors.WithMessage(errClose, "failed to close connection")
		}

		return err
	}

	client := modbus.NewClient(handler)

	data, err := client.ReadInputRegisters(0, 5)
	if err != nil {
		errClose := handler.Close()
		if errClose != nil {
			err = errors.WithMessage(errClose, "failed to close connection")
		}

		return errors.WithMessage(err, "failed read from modbus")
	}

	var resp VPGResponse
	if err := binary.Read(bytes.NewBuffer(data), binary.BigEndian, &resp); err != nil {
		errClose := handler.Close()
		if errClose != nil {
			err = errors.WithMessage(errClose, "failed to close connection")
		}

		return errors.WithMessage(err, "failed to binary read response")
	}

	if err := v.validator.Struct(resp); err != nil {
		errClose := handler.Close()
		if errClose != nil {
			err = errors.WithMessage(errClose, "failed to close connection")
		}

		return errors.WithMessage(err, "failed to validate response")
	}

	v.client = client
	v.handler = handler
	return nil
}

func (v *VPG) Connected() bool {
	v.mutex.Lock()
	defer v.mutex.Unlock()

	return v.client != nil && v.handler != nil
}

func (v *VPG) Disconnect() error {
	err := v.handler.Close()
	v.client = nil
	v.handler = nil

	if err != nil {
		return errors.WithMessage(err, "failed to disconnect from vpg")
	}

	return nil
}

func (v *VPG) GetParameters() (domain.VPGResult, error) {
	v.mutex.Lock()
	defer v.mutex.Unlock()

	data, err := v.client.ReadInputRegisters(0, 5)
	if err != nil {
		return domain.VPGResult{}, errors.WithMessage(err, "failed read from modbus")
	}

	var resp VPGResponse
	if err := binary.Read(bytes.NewBuffer(data), binary.BigEndian, &resp); err != nil {
		return domain.VPGResult{}, errors.WithMessage(err, "failed to binary read response")
	}

	if err := v.validator.Struct(resp); err != nil {
		return domain.VPGResult{}, errors.WithMessage(err, "failed to validate response")
	}

	result, err := resp.toResult()
	if err != nil {
		return domain.VPGResult{}, err
	}

	return result, nil
}

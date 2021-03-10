package repository

import (
	"io"
	"sync"
	"time"

	"github.com/pkg/errors"
	"github.com/sirupsen/logrus"
	"github.com/tarm/serial"

	"avp/backend/internal/config"
	"avp/backend/internal/domain"
)

type (
	Additel struct {
		mutex     *sync.Mutex
		timeout   time.Duration
		commander *domain.AdditelCommander
		conn      io.ReadWriteCloser
		logger    *logrus.Entry
	}
)

func NewAdditelRepository(cfg config.SPMKConfig, commander *domain.AdditelCommander, logger *logrus.Logger) *Additel {
	return &Additel{
		mutex:     &sync.Mutex{},
		timeout:   cfg.Timeout,
		commander: commander,
		logger:    logger.WithFields(logrus.Fields{"component": "repository.Additel"}),
	}
}

func (a *Additel) CheckConnection(port string, baud int) error {
	a.mutex.Lock()
	defer a.mutex.Unlock()

	if a.conn != nil {
		_ = a.conn.Close()
	}

	conn, err := serial.OpenPort(&serial.Config{
		Name:        port,
		Baud:        baud,
		ReadTimeout: a.timeout,
	})
	if err != nil {
		return errors.WithMessage(err, "failed to open conn")
	}

	for count := 0; count < 5; count++ {
		_, err = conn.Write(a.commander.CheckProductRequest())
		if err != nil {
			err = errors.WithMessage(err, "failed write to serial conn")
			continue
		}
		time.Sleep(time.Millisecond * 100)

		b := make([]byte, 30)
		_, err = conn.Read(b)
		if err != nil {
			if err == io.EOF {
				err = errors.WithMessage(err, "no connection")
				continue
			}

			err = errors.WithMessage(err, "failed read from serial conn")
			continue
		}

		if _, err = a.commander.CheckProductResponse(b); err != nil {
			err = errors.WithMessage(err, "failed validation confirm response from serial conn")
			continue
		}

		break
	}

	if err != nil {
		errClose := conn.Close()
		if errClose != nil {
			err = errors.WithMessage(errClose, "failed to close connection")
		}

		return errors.WithMessage(err, "Не удалось подключиться к Additel ADT780")
	}

	a.conn = conn

	return nil
}

func (a *Additel) GetCurrentPressure(typ int64) (*domain.AdditelPressure, error) {
	a.mutex.Lock()
	defer a.mutex.Unlock()

	var err error
	var result *domain.AdditelPressure
	for count := 0; count < 3; count++ {
		_, err = a.conn.Write(a.commander.GetPressureRequest(typ))
		if err != nil {
			err = errors.WithMessage(err, "failed write to serial conn")
			continue
		}

		time.Sleep(time.Millisecond * 100)

		b := make([]byte, 50)
		_, err = a.conn.Read(b)
		if err != nil {
			if err == io.EOF {
				err = errors.WithMessage(err, "no connection")
				continue
			}

			err = errors.WithMessage(err, "failed read from serial conn")
			continue
		}

		result, err = a.commander.GetPressureResponse(b)
		if err != nil {
			err = errors.WithMessage(err, "failed validation pressure response from serial conn")
			continue
		}

		if result != nil {
			return result, nil
		}
	}

	return result, err
}

func (a *Additel) GetPressureStable() (*domain.AdditelStable, error) {
	a.mutex.Lock()
	defer a.mutex.Unlock()

	var result *domain.AdditelStable
	var err error
	for count := 0; count < 3; count++ {
		_, err = a.conn.Write(a.commander.GetPressureStableRequest())
		if err != nil {
			err = errors.WithMessage(err, "failed write to serial conn")
			continue
		}

		time.Sleep(time.Millisecond * 100)

		b := make([]byte, 50)
		_, err = a.conn.Read(b)
		if err != nil {
			if err == io.EOF {
				err = errors.WithMessage(err, "no connection")
				continue
			}

			err = errors.WithMessage(err, "failed read from serial conn")
			continue
		}

		result, err = a.commander.GetPressureStableResponse(b)
		if err != nil {
			err = errors.WithMessage(err, "failed validation pressure response from serial conn")
			continue
		}

		if result != nil {
			return result, nil
		}
	}

	return result, err
}

func (a *Additel) GetReferenceLowerLimit() (*domain.AdditelPressure, error) {
	a.mutex.Lock()
	defer a.mutex.Unlock()

	var result *domain.AdditelPressure
	var err error
	for count := 0; count < 3; count++ {
		_, err = a.conn.Write(a.commander.GetReferenceLowerLimitRequest())
		if err != nil {
			err = errors.WithMessage(err, "failed write to serial conn")
			continue
		}

		time.Sleep(time.Millisecond * 100)

		b := make([]byte, 50)
		_, err = a.conn.Read(b)
		if err != nil {
			if err == io.EOF {
				err = errors.WithMessage(err, "no connection")
				continue
			}

			err = errors.WithMessage(err, "failed read from serial conn")
			continue
		}

		result, err = a.commander.GetReferenceLowerLimitResponse(b)
		if err != nil {
			err = errors.WithMessage(err, "failed validation pressure response from serial conn")
			continue
		}

		if result != nil {
			return result, nil
		}
	}

	return result, err
}

func (a *Additel) GetReferenceUpperLimit() (*domain.AdditelPressure, error) {
	a.mutex.Lock()
	defer a.mutex.Unlock()

	var result *domain.AdditelPressure
	var err error
	for count := 0; count < 3; count++ {
		_, err = a.conn.Write(a.commander.GetReferenceUpperLimitRequest())
		if err != nil {
			err = errors.WithMessage(err, "failed write to serial conn")
			continue
		}

		time.Sleep(time.Millisecond * 100)

		b := make([]byte, 50)
		_, err = a.conn.Read(b)
		if err != nil {
			if err == io.EOF {
				err = errors.WithMessage(err, "no connection")
				continue
			}

			err = errors.WithMessage(err, "failed read from serial conn")
			continue
		}

		result, err = a.commander.GetReferenceUpperLimitResponse(b)
		if err != nil {
			err = errors.WithMessage(err, "failed validation pressure response from serial conn")
			continue
		}

		if result != nil {
			return result, nil
		}
	}

	return result, err
}

func (a *Additel) GetUpperLimit() (*domain.AdditelPressure, error) {
	a.mutex.Lock()
	defer a.mutex.Unlock()

	var result *domain.AdditelPressure
	var err error
	for count := 0; count < 3; count++ {
		_, err = a.conn.Write(a.commander.GetUpperLimitRequest())
		if err != nil {
			err = errors.WithMessage(err, "failed write to serial conn")
			continue
		}

		time.Sleep(time.Millisecond * 100)

		b := make([]byte, 50)
		_, err = a.conn.Read(b)
		if err != nil {
			if err == io.EOF {
				err = errors.WithMessage(err, "no connection")
				continue
			}

			err = errors.WithMessage(err, "failed read from serial conn")
			continue
		}

		result, err = a.commander.GetUpperLimitResponse(b)
		if err != nil {
			err = errors.WithMessage(err, "failed validation pressure response from serial conn")
			continue
		}

		if result != nil {
			return result, nil
		}
	}

	return result, err
}

func (a *Additel) GetLowerLimit() (*domain.AdditelPressure, error) {
	a.mutex.Lock()
	defer a.mutex.Unlock()

	var result *domain.AdditelPressure
	var err error
	for count := 0; count < 3; count++ {
		_, err = a.conn.Write(a.commander.GetLowerLimitRequest())
		if err != nil {
			err = errors.WithMessage(err, "failed write to serial conn")
			continue
		}

		time.Sleep(time.Millisecond * 100)

		b := make([]byte, 50)
		_, err = a.conn.Read(b)
		if err != nil {
			if err == io.EOF {
				err = errors.WithMessage(err, "no connection")
				continue
			}

			err = errors.WithMessage(err, "failed read from serial conn")
			continue
		}

		result, err = a.commander.GetLowerLimitResponse(b)
		if err != nil {
			err = errors.WithMessage(err, "failed validation pressure response from serial conn")
			continue
		}

		if result != nil {
			return result, nil
		}
	}

	return result, err
}

func (a *Additel) GetUnit() (domain.AdditelUnit, error) {
	a.mutex.Lock()
	defer a.mutex.Unlock()

	var result domain.AdditelUnit
	var err error
	for count := 0; count < 3; count++ {
		_, err = a.conn.Write(a.commander.GetUnitRequest())
		if err != nil {
			err = errors.WithMessage(err, "failed write to serial conn")
			continue
		}

		time.Sleep(time.Millisecond * 100)

		b := make([]byte, 50)
		_, err = a.conn.Read(b)
		if err != nil {
			if err == io.EOF {
				err = errors.WithMessage(err, "no connection")
				continue
			}

			err = errors.WithMessage(err, "failed read from serial conn")
			continue
		}

		result, err = a.commander.GetUnitResponse(b)
		if err != nil {
			err = errors.WithMessage(err, "failed validation pressure response from serial conn")
			continue
		}

		if result != "" {
			return result, nil
		}
	}

	return result, err
}

func (a *Additel) SetZero() error {
	a.mutex.Lock()
	defer a.mutex.Unlock()

	if _, err := a.conn.Write(a.commander.SetZeroRequest()); err != nil {
		return errors.WithMessage(err, "failed write to serial conn")
	}

	time.Sleep(time.Millisecond * 100)

	if _, err := a.conn.Write(a.commander.CheckErrorRequest()); err != nil {
		return errors.WithMessage(err, "failed write to serial conn")
	}

	time.Sleep(time.Millisecond * 100)

	b := make([]byte, 50)
	_, err := a.conn.Read(b)
	if err != nil {
		if err == io.EOF {
			return nil
		}

		return errors.WithMessage(err, "failed read from serial conn")
	}

	result, err := a.commander.CheckErrorResponse(b)
	if err != nil {
		err = errors.WithMessage(err, "failed validation pressure response from serial conn")
		return err
	}

	if result.Code == "0" {
		return nil
	}

	return result
}

func (a *Additel) SetPressurePoint(value float64) error {
	a.mutex.Lock()
	defer a.mutex.Unlock()

	if _, err := a.conn.Write(a.commander.SetPressurePoint(value)); err != nil {
		return errors.WithMessage(err, "failed write to serial conn")
	}

	time.Sleep(time.Millisecond * 100)

	if _, err := a.conn.Write(a.commander.CheckErrorRequest()); err != nil {
		return errors.WithMessage(err, "failed write to serial conn")
	}

	time.Sleep(time.Millisecond * 100)

	b := make([]byte, 50)
	_, err := a.conn.Read(b)
	if err != nil {
		if err == io.EOF {
			return nil
		}

		return errors.WithMessage(err, "failed read from serial conn")
	}

	result, err := a.commander.CheckErrorResponse(b)
	if err != nil {
		err = errors.WithMessage(err, "failed validation pressure response from serial conn")
		return err
	}

	if result.Code == "0" {
		return nil
	}

	return result
}

func (a *Additel) Clear() error {
	a.mutex.Lock()
	defer a.mutex.Unlock()

	if _, err := a.conn.Write(a.commander.Clear()); err != nil {
		return errors.WithMessage(err, "failed write to serial conn")
	}

	return nil
}

func (a *Additel) SetUpperLimit(value float64) error {
	a.mutex.Lock()
	defer a.mutex.Unlock()

	if _, err := a.conn.Write(a.commander.SetUpperLimit(value)); err != nil {
		return errors.WithMessage(err, "failed write to serial conn")
	}

	return nil
}

func (a *Additel) SetLowerLimit(value float64) error {
	a.mutex.Lock()
	defer a.mutex.Unlock()

	if _, err := a.conn.Write(a.commander.SetLowerLimit(value)); err != nil {
		return errors.WithMessage(err, "failed write to serial conn")
	}

	return nil
}

func (a *Additel) SetUnit(unitID int) error {
	a.mutex.Lock()
	defer a.mutex.Unlock()

	if _, err := a.conn.Write(a.commander.SetUnit(unitID)); err != nil {
		return errors.WithMessage(err, "failed write to serial conn")
	}

	return nil
}

func (a *Additel) Connected() bool {
	a.mutex.Lock()
	defer a.mutex.Unlock()

	return a.conn != nil
}

func (a *Additel) Disconnect() error {
	a.mutex.Lock()
	defer a.mutex.Unlock()

	if err := a.conn.Close(); err != nil {
		return errors.WithMessage(err, "failed write close serial conn")
	}

	a.conn = nil
	return nil
}

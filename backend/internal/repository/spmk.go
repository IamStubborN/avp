package repository

import (
	"io"
	"sync"
	"time"

	"github.com/sirupsen/logrus"
	serial "github.com/tarm/goserial"

	"github.com/pkg/errors"

	"avp/backend/internal/config"
	"avp/backend/internal/domain"
)

type (
	SPMK struct {
		mutex     sync.Mutex
		timeout   time.Duration
		commander *domain.Commander
		conn      io.ReadWriteCloser
		logger    *logrus.Entry
	}
)

func NewSPMKRepository(cfg config.SPMKConfig, commander *domain.Commander, logger *logrus.Logger) *SPMK {
	return &SPMK{
		mutex:     sync.Mutex{},
		timeout:   cfg.Timeout,
		commander: commander,
		logger:    logger.WithFields(logrus.Fields{"component": "repository.SPMK"}),
	}
}

func (s *SPMK) CheckConnection(address byte, port string, baud int) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if s.conn != nil {
		if err := s.conn.Close(); err != nil {
			return errors.WithMessage(err, "failed to close opened connection")
		}
	}

	conn, err := serial.OpenPort(&serial.Config{
		Name:        port,
		Baud:        baud,
		ReadTimeout: s.timeout,
	})
	if err != nil {
		return errors.WithMessage(err, "failed to open conn")
	}

	s.commander.SetAddress(address)

	for count := 0; count < 5; count++ {
		time.Sleep(time.Millisecond * 50)
		_, err = conn.Write(s.commander.ConfirmRequest())
		if err != nil {
			err = errors.WithMessage(err, "failed write to serial conn")
			continue
		}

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

		if err = s.commander.ConfirmResponse(b); err != nil {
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

		return errors.WithMessage(err, "Не удалось подключиться к SPMK-700")
	}

	s.conn = conn

	return nil
}

func (s *SPMK) Connected() bool {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	return s.conn != nil
}

func (s *SPMK) Disconnect() error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if err := s.conn.Close(); err != nil {
		return errors.WithMessage(err, "failed write close serial conn")
	}

	s.conn = nil
	return nil
}

func (s *SPMK) ChangeUnit(unit string) (err error) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	for count := 0; count < 15; count++ {
		time.Sleep(time.Millisecond * 50)
		_, err = s.conn.Write(s.commander.ChangeUnitRequest(unit))
		if err != nil {
			err = errors.WithMessage(err, "failed write to serial conn")
			continue
		}

		b := make([]byte, 30)
		_, err = s.conn.Read(b)
		if err != nil {
			if err == io.EOF {
				err = errors.WithMessage(err, "no connection")
				continue
			}

			err = errors.WithMessage(err, "failed read from serial conn")
			continue
		}

		if err = s.commander.ChangeUnitResponse(b); err != nil {
			err = errors.WithMessage(err, "failed validation SetZero response from serial conn")
			continue
		}

		return
	}

	return
}

func (s *SPMK) SetZero() (err error) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	for count := 0; count < 15; count++ {
		time.Sleep(time.Millisecond * 50)
		_, err = s.conn.Write(s.commander.SetZeroRequest())
		if err != nil {
			err = errors.WithMessage(err, "failed write to serial conn")
			continue
		}

		b := make([]byte, 30)
		_, err = s.conn.Read(b)
		if err != nil {
			if err == io.EOF {
				err = errors.WithMessage(err, "no connection")
				continue
			}

			err = errors.WithMessage(err, "failed read from serial conn")
			continue
		}

		if err = s.commander.SetZeroResponse(b); err != nil {
			err = errors.WithMessage(err, "failed validation SetZero response from serial conn")
			continue
		}

		return
	}

	return
}

func (s *SPMK) GetPressure() (*domain.PressureResult, error) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	var err error
	var result *domain.PressureResult
	for count := 0; count < 15; count++ {
		time.Sleep(time.Millisecond * 50)
		_, err = s.conn.Write(s.commander.PressureRequest())
		if err != nil {
			err = errors.WithMessage(err, "failed write to serial conn")
			continue
		}

		b := make([]byte, 30)
		_, err = s.conn.Read(b)
		if err != nil {
			if err == io.EOF {
				err = errors.WithMessage(err, "no connection")
				continue
			}

			err = errors.WithMessage(err, "failed read from serial conn")
			continue
		}

		result, err = s.commander.PressureResponse(b)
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

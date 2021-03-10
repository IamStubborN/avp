package repository

import (
	"bufio"
	"bytes"
	"encoding/binary"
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
	EK struct {
		mutex   sync.Mutex
		timeout time.Duration
		conn    io.ReadWriteCloser
		reader  *bufio.Reader
		logger  *logrus.Entry
	}
)

func NewEKRepository(cfg config.SPMKConfig, logger *logrus.Logger) *EK {
	return &EK{
		mutex:   sync.Mutex{},
		timeout: cfg.Timeout,
		logger:  logger.WithFields(logrus.Fields{"component": "repository.EK"}),
	}
}

func (e *EK) CheckConnection(port string, baud int) error {
	e.mutex.Lock()
	defer e.mutex.Unlock()

	if e.conn != nil {
		e.reader = nil
		_ = e.conn.Close()
	}

	conn, err := serial.OpenPort(&serial.Config{
		Name:        port,
		Baud:        baud,
		ReadTimeout: e.timeout,
	})
	if err != nil {
		return errors.WithMessage(err, "failed to open conn")
	}

	reader := bufio.NewReader(conn)

	var resp domain.EKDevices
	var b []byte
	for count := 0; count < 10; count++ {
		b, _, err = reader.ReadLine()
		if err != nil {
			if err == io.EOF {
				err = errors.WithMessage(err, "no connection")
				continue
			}

			err = errors.WithMessage(err, "failed read from serial conn")
			continue
		}

		if len(b) > 10 {
			b = b[len(b)-10:]
		}

		if err = binary.Read(bytes.NewBuffer(b), binary.BigEndian, &resp); err != nil {
			continue
		}

		if resp.Code != [2]byte{0xFF, 0xFF} {
			continue
		}

		break
	}

	if err != nil {
		errClose := conn.Close()
		if errClose != nil {
			err = errors.WithMessage(errClose, "failed to close connection")
		}

		return errors.WithMessage(err, "Не удалось подключиться к EK-04-USB")
	}

	e.conn = conn
	e.reader = reader

	return nil
}

func (e *EK) GetMeasures() (domain.EKDevices, error) {
	e.mutex.Lock()
	defer e.mutex.Unlock()

	var resp domain.EKDevices
	var b []byte
	var err error
	for count := 0; count < 10; count++ {
		b, _, err = e.reader.ReadLine()
		if err != nil {
			if err == io.EOF {
				err = errors.WithMessage(err, "no connection")
				continue
			}

			err = errors.WithMessage(err, "failed read from serial conn")
			continue
		}

		if len(b) > 10 {
			b = b[len(b)-10:]
		}

		if err = binary.Read(bytes.NewBuffer(b), binary.BigEndian, &resp); err != nil {
			continue
		}

		if resp.Code != [2]byte{0xFF, 0xFF} {
			continue
		}

		break
	}

	if resp.Code != [2]byte{0xFF, 0xFF} {
		return domain.EKDevices{}, errors.New("failed read from serial conn: not valid response")
	}

	return resp, nil
}

func (e *EK) Connected() bool {
	e.mutex.Lock()
	defer e.mutex.Unlock()

	return e.conn != nil && e.reader != nil
}

func (e *EK) Disconnect() error {
	e.mutex.Lock()
	defer e.mutex.Unlock()

	if err := e.conn.Close(); err != nil {
		return errors.WithMessage(err, "failed write close serial conn")
	}

	e.conn = nil
	e.reader = nil
	return nil
}

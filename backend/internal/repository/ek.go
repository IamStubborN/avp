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
	n := reader.Buffered()
	if n >= 10 {
		_, err := reader.Discard(n - (n - 10))
		if err != nil {
			return errors.WithMessage(err, "failed to discard bytes")
		}
	}

	var resp domain.EKDevices
	var arr []byte
	for {
		b, err := reader.ReadByte()
		if err != nil {
			if err == io.EOF {
				break
			}

			return errors.WithMessage(err, "Не удалось подключиться к EK-04-USB")
		}

		arr = append(arr, b)

		if len(arr) == 10 {
			break
		}
	}

	if err = binary.Read(bytes.NewBuffer(arr), binary.BigEndian, &resp); err != nil {
		return errors.WithMessage(err, "Не удалось подключиться к EK-04-USB")
	}

	if resp.Code != [2]byte{0xFF, 0xFF} {
		return errors.WithMessage(errors.New("invalid response"),
			"Не удалось подключиться к EK-04-USB")
	}

	e.conn = conn
	e.reader = reader

	return nil
}

func (e *EK) GetMeasures() (*domain.EKDevices, error) {
	e.mutex.Lock()
	defer e.mutex.Unlock()

	n := e.reader.Buffered()
	if n >= 10 {
		_, err := e.reader.Discard(n - (n - 10))
		if err != nil {
			return nil, errors.WithMessage(err, "failed to discard bytes")
		}
	}

	var resp domain.EKDevices
	var arr []byte
	for {
		b, err := e.reader.ReadByte()
		if err != nil {
			if err == io.EOF {
				break
			}

			return nil, errors.WithMessage(err, "Не удалось подключиться к EK-04-USB")
		}

		arr = append(arr, b)

		if len(arr) == 10 {
			break
		}
	}

	if err := binary.Read(bytes.NewBuffer(arr), binary.BigEndian, &resp); err != nil {
		return nil, errors.WithMessage(err, "Не удалось подключиться к EK-04-USB")
	}

	if resp.Code != [2]byte{0xFF, 0xFF} {
		return nil, errors.WithMessage(errors.New("invalid response"),
			"Не удалось подключиться к EK-04-USB")
	}

	if resp.Code != [2]byte{0xFF, 0xFF} {
		return nil, errors.New("failed read from serial conn: not valid response")
	}

	return &resp, nil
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

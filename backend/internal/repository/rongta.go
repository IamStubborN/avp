package repository

import (
	"io"
	"time"

	"github.com/pkg/errors"
	"github.com/sirupsen/logrus"
	"github.com/tarm/serial"

	"avp/backend/internal/config"
)

const (
	connectionRequest = "SOUND 1,200\n~!T\n"
)

type (
	Rongta struct {
		timeout time.Duration
		conn    io.ReadWriteCloser
		logger  *logrus.Entry
	}
)

func NewRongtaRepository(cfg config.SPMKConfig, logger *logrus.Logger) *Rongta {
	return &Rongta{
		timeout: cfg.Timeout,
		logger:  logger.WithFields(logrus.Fields{"component": "repository.Rongta"}),
	}
}

func (r *Rongta) CheckConnection(_ byte, port string, baud int) error {
	conn, err := serial.OpenPort(&serial.Config{
		Name:        port,
		Baud:        baud,
		Parity:      serial.ParityNone,
		StopBits:    serial.Stop1,
		ReadTimeout: 1500 * time.Millisecond,
	})
	if err != nil {
		return errors.WithMessage(err, "failed to open port")
	}

	for count := 0; count < 3; count++ {
		time.Sleep(time.Millisecond * 50)
		if _, err = conn.Write([]byte(rongtaConnectRequest)); err != nil {
			err = errors.WithMessage(err, "failed to write to port")
			continue
		}

		buf := make([]byte, 5)
		_, err := conn.Read(buf)
		if err != nil {
			if err == io.EOF {
				err = errors.WithMessage(err, "no connection")
				continue
			}

			err = errors.WithMessage(err, "failed read from serial conn")
			continue
		}

		if string(buf) != rongtaConnectResponse {
			err = errors.New("wrong response from serial port")
			continue
		}

		break
	}

	if err != nil {
		return errors.WithMessage(err, "Не удалось подключиться к Rongta RP500")
	}

	r.conn = conn

	return nil
}

func (r Rongta) Connected() bool {
	return r.conn != nil
}

func (r *Rongta) Disconnect() error {
	err := r.conn.Close()
	r.conn = nil

	if err != nil {
		return errors.WithMessage(err, "failed to disconnect from rongta")
	}

	return nil
}

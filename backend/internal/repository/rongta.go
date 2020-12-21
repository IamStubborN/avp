package repository

import (
	"bytes"
	"io"
	"sync"
	"text/template"
	"time"

	"github.com/pkg/errors"
	"github.com/sirupsen/logrus"
	"github.com/tarm/serial"

	"avp/backend/internal/config"
	"avp/backend/internal/domain"
)

type (
	Rongta struct {
		mutex        sync.Mutex
		timeout      time.Duration
		conn         io.ReadWriteCloser
		template4025 *template.Template
		logger       *logrus.Entry
	}
)

func NewRongtaRepository(cfg config.SPMKConfig, t4025 string, logger *logrus.Logger) *Rongta {
	template4025 := template.Must(template.New("template4025").Parse(t4025))
	return &Rongta{
		mutex:        sync.Mutex{},
		timeout:      cfg.Timeout,
		template4025: template4025,
		logger:       logger.WithFields(logrus.Fields{"component": "repository.Rongta"}),
	}
}

func (r *Rongta) CheckConnection(_ byte, port string, baud int) error {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	if r.conn != nil {
		if err := r.conn.Close(); err != nil {
			return errors.WithMessage(err, "failed to close opened connection")
		}
	}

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
		_, err = conn.Read(buf)
		if err != nil {
			if err == io.EOF {
				err = errors.WithMessage(err, "no connection")
				continue
			}

			err = errors.WithMessage(err, "failed read from serial conn")
			continue
		}

		var resp string

		for _, b := range buf {
			if b != 0 {
				resp = resp + string(b)
			}
		}

		if len(resp) == 0 {
			err = errors.New("wrong response from serial port")
			continue
		}

		break
	}

	if err != nil {
		errClose := conn.Close()
		if errClose != nil {
			err = errors.WithMessage(errClose, "failed to close connection")
		}

		return errors.WithMessage(err, "Не удалось подключиться к Rongta RP500")
	}

	r.conn = conn

	return nil
}

func (r *Rongta) Print(protocols ...domain.Protocol) error {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	prints := toPrintProtocols(protocols...)
	payload := bytes.NewBuffer([]byte{})

	for _, p := range prints {
		if err := r.template4025.Execute(payload, p); err != nil {
			return err
		}
	}

	if _, err := r.conn.Write(payload.Bytes()); err != nil {
		return err
	}

	return nil
}

func (r *Rongta) Connected() bool {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	return r.conn != nil
}

func (r *Rongta) Disconnect() error {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	err := r.conn.Close()
	r.conn = nil

	if err != nil {
		return errors.WithMessage(err, "failed to disconnect from rongta")
	}

	return nil
}

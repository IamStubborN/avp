package repository

import (
	"io"
	"time"

	"github.com/sirupsen/logrus"
	serial "github.com/tarm/goserial"

	"github.com/pkg/errors"

	"avp/backend/internal/config"
	"avp/backend/internal/domain"
)

type (
	SPMK struct {
		timeout   time.Duration
		commander *domain.Commander
		conn      io.ReadWriteCloser
		logger    *logrus.Entry
	}
)

func NewSPMKRepository(cfg config.SPMKConfig, commander *domain.Commander, logger *logrus.Logger) *SPMK {
	return &SPMK{
		timeout:   cfg.Timeout,
		commander: commander,
		logger:    logger.WithFields(logrus.Fields{"component": "repository.SPMK"}),
	}
}

// func (s SPMK) Run() {
// 	go s.realTime()
// }

func (s SPMK) CheckConnection(address byte, port string, baud int) error {
	conn, err := serial.OpenPort(&serial.Config{
		Name:        port,
		Baud:        baud,
		ReadTimeout: s.timeout,
	})
	if err != nil {
		err := errors.WithMessage(err, "failed to open conn")
		return err
	}

	s.commander.SetAddress(address)

	for count := 0; count < 5; count++ {
		_, err = conn.Write(s.commander.ConfirmRequest())
		if err != nil {
			err = errors.WithMessage(err, "failed write to serial conn")
			continue
		}

		b := make([]byte, 30)
		_, err = conn.Read(b)
		if err != nil {
			err = errors.WithMessage(err, "failed read from serial conn")
			continue
		}

		if err = s.commander.ConfirmResponse(b); err != nil {
			err = errors.WithMessage(err, "failed validation confirm response from serial conn")
			continue
		}
	}

	if err != nil {
		err := errors.WithMessage(err, "Не удалось подключиться к SPMK-700")
		return err
	}

	s.conn = conn

	return nil
}

// func (s SPMK) realTime() {
// 	var count int
// 	for {
// 		select {
// 		case <-time.After(3000 * time.Millisecond):
// 			if count > 10 {
// 				s.emitter.toSend <- s.emitter.AlertNotification(
// 					"Не удается считать данные с SPMK-700",
// 					internal.alertError,
// 				)
// 				s.isRunning = false
// 				return
// 			}
//
// 			_, err := s.conn.Write(s.commander.pressureRequest())
// 			if err != nil {
// 				s.log.Errorf("can't write to serial conn: %v", err)
// 				continue
// 			}
//
// 			b := make([]byte, 30)
// 			_, err = s.conn.Read(b)
// 			if err != nil {
// 				if err == io.EOF {
// 					count++
// 				}
// 				s.log.Errorf("can't read from serial conn: %v", err)
// 				continue
// 			}
//
// 			result, err := s.commander.pressureResponse(b)
// 			if err != nil {
// 				s.log.Errorf("can't validate pressure response from serial conn: %v", err)
// 				continue
// 			}
//
// 			s.log.Infof("result: %+v", result)
//
// 			count = 0
//
// 			s.emitter.toSend <- internal.event{
// 				name: "spmk:pressure_result",
// 				data: result.Map(),
// 			}
// 		}
// 	}
// }

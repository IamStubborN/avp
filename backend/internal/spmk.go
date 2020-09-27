package internal

import (
	"io"
	"strconv"
	"time"

	serial "github.com/tarm/goserial"

	"github.com/pkg/errors"
	"github.com/wailsapp/wails/lib/logger"
)

type (
	SPMKConnection struct {
		isRunning bool
		timeout   time.Duration
		commander *commander
		emitter   *emitter
		port      io.ReadWriteCloser
		log       *logger.CustomLogger
	}
)

func NewSPMKConnection(cfg SPMKConfig, commander *commander, emitter *emitter) *SPMKConnection {
	return &SPMKConnection{
		timeout:   cfg.Timeout,
		emitter:   emitter,
		commander: commander,
		log:       logger.NewCustomLogger("SPMK"),
	}
}

func (s SPMKConnection) Run() {
	if !s.isRunning {
		s.isRunning = true
		go s.realTime()
	}
}

func (s SPMKConnection) CheckConnection(data map[string]interface{}) error {
	baud, err := strconv.ParseInt(data["baudRate"].(string), 10, 64)
	if err != nil {
		return errors.WithMessage(err, "can't parse baudRate"+data["baudRate"].(string))
	}

	port, err := serial.OpenPort(&serial.Config{
		Name:        data["comPort"].(string),
		Baud:        int(baud),
		ReadTimeout: s.timeout,
	})
	if err != nil {
		return errors.Errorf("can't open port: %v: %v", data["comPort"].(string), err)
	}

	for count := 0; count < 5; count++ {
		_, err = port.Write(s.commander.confirmRequest())
		if err != nil {
			err = errors.WithMessage(err, "can't write to serial port")
			continue
		}

		b := make([]byte, 30)
		_, err = port.Read(b)
		if err != nil {
			err = errors.WithMessage(err, "can't read from serial port")
			continue
		}

		if err = s.commander.confirmResponse(b); err != nil {
			err = errors.WithMessage(err, "can't validate confirm response from serial port")
			continue
		}
	}

	if err != nil {
		s.emitter.toSend <- s.emitter.AlertNotification("Не удалось подключиться к SPMK-700", "error")
		return err
	}

	s.port = port

	s.emitter.toSend <- s.emitter.AlertNotification("Соединение успешно установлено", "success")
	return nil
}

func (s SPMKConnection) realTime() {
	var count int
	for {
		select {
		case <-time.After(3000 * time.Millisecond):
			if count > 10 {
				s.emitter.toSend <- s.emitter.AlertNotification(
					"Не удается считать данные с SPMK-700",
					alertError,
				)
				s.isRunning = false
				return
			}

			_, err := s.port.Write(s.commander.pressureRequest())
			if err != nil {
				s.log.Errorf("can't write to serial port: %v", err)
				continue
			}

			b := make([]byte, 30)
			_, err = s.port.Read(b)
			if err != nil {
				if err == io.EOF {
					count++
				}
				s.log.Errorf("can't read from serial port: %v", err)
				continue
			}

			result, err := s.commander.pressureResponse(b)
			if err != nil {
				s.log.Errorf("can't validate pressure response from serial port: %v", err)
				continue
			}

			s.log.Infof("result: %+v", result)

			count = 0

			s.emitter.toSend <- event{
				name: "spmk:pressure_result",
				data: result.Map(),
			}
		}
	}
}

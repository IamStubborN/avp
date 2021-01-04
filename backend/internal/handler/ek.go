package handler

import (
	"net/http"

	"github.com/go-playground/validator/v10"
	"github.com/pkg/errors"
	"github.com/sirupsen/logrus"

	"avp/backend/internal/domain"
	"avp/backend/internal/repository"

	"github.com/gin-gonic/gin"
)

type (
	EK struct {
		ek        *repository.EK
		settings  *repository.Settings
		validator *validator.Validate
		logger    *logrus.Entry
	}
)

func NewEKHandler(ek *repository.EK, settings *repository.Settings, logger *logrus.Logger) *EK {
	return &EK{
		ek:        ek,
		settings:  settings,
		validator: validator.New(),
		logger:    logger.WithFields(logrus.Fields{"component": "handler.EK"}),
	}
}

func (s EK) CheckConnection(c *gin.Context) {
	var req serialPortConnectionRequest
	if err := c.BindJSON(&req); err != nil {
		err := errors.WithMessage(err, "handler.EK.CheckConnection: Bind")
		s.logger.Error(err)
		c.JSON(http.StatusBadRequest,
			domain.NewDeliveryError(
				"Не удалось подключиться к прибору",
				err,
			))
		return
	}

	if err := s.validator.Struct(req); err != nil {
		err := errors.WithMessage(err, "handler.EK.CheckConnection: Validate")
		s.logger.Error(err)
		c.JSON(http.StatusBadRequest,
			domain.NewDeliveryError(
				"Не удалось подключиться к прибору",
				err,
			))
		return
	}

	if err := s.ek.CheckConnection(req.Port, req.BaudRate); err != nil {
		err := errors.WithMessage(err, "handler.EK.CheckConnection")
		s.logger.Error(err)
		c.JSON(http.StatusBadRequest,
			domain.NewDeliveryError(
				"Не удалось подключиться к прибору",
				err,
			))
		return
	}

	s.logger.Info("connection with EK-04-USB established")

	c.Status(http.StatusOK)
}

func (s EK) GetMeasures(c *gin.Context) {
	if err := s.safe(); err != nil {
		c.JSON(http.StatusInternalServerError, err)
		return
	}

	pressure, err := s.ek.GetMeasures()
	if err != nil {
		err := errors.WithMessage(err, "handler.EK.GetPressure: GetPressure")
		s.logger.Error(err)
		c.JSON(http.StatusInternalServerError,
			domain.NewDeliveryError("Нет соединения с EK-04-USB", err))
		return
	}

	c.JSON(http.StatusOK, pressure)
}

func (s EK) Disconnect(c *gin.Context) {
	if !s.ek.Connected() {
		c.Status(http.StatusOK)
		return
	}

	if err := s.ek.Disconnect(); err != nil {
		err := errors.WithMessage(err, "handler.EK.Disconnect: Disconnect")
		s.logger.Error(err)
		c.JSON(http.StatusInternalServerError,
			domain.NewDeliveryError(
				"Нет соединения с прибором",
				err,
			))
		return
	}

	s.logger.Info("disconnected from " + domain.TypeEK04)
	c.Status(http.StatusOK)
}

func (s EK) safe() *domain.DeliveryError {
	if !s.ek.Connected() {
		settings, err := s.settings.RestoreSettings(domain.TypeEK04)
		if err != nil {
			err := errors.WithMessage(err, "handler.EK.safe: RestoreSettings")
			s.logger.Error(err)
			return domain.NewDeliveryError(
				"Нет соединения с "+domain.TypeEK04,
				err,
			)
		}

		if settings == nil {
			err := errors.New("handler.EK.safe: empty settings")
			s.logger.Error(err)
			return domain.NewDeliveryError(
				"Нет соединения с "+domain.TypeEK04,
				err,
			)
		}

		if err := s.ek.CheckConnection(settings.Port, settings.BaudRate); err != nil {
			err := errors.WithMessage(err, "handler.EK.safe: CheckConnection")
			s.logger.Error(err)
			return domain.NewDeliveryError(
				"Нет соединения с "+domain.TypeEK04,
				err,
			)
		}
	}

	return nil
}

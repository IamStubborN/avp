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

func (ek EK) CheckConnection(c *gin.Context) {
	var req serialPortConnectionRequest
	if err := c.BindJSON(&req); err != nil {
		err := errors.WithMessage(err, "handler.EK.CheckConnection: Bind")
		ek.logger.Error(err)
		c.JSON(http.StatusBadRequest,
			domain.NewDeliveryError(
				"Не удалось подключиться к прибору",
				err,
			))
		return
	}

	if err := ek.validator.Struct(req); err != nil {
		err := errors.WithMessage(err, "handler.EK.CheckConnection: Validate")
		ek.logger.Error(err)
		c.JSON(http.StatusBadRequest,
			domain.NewDeliveryError(
				"Не удалось подключиться к прибору",
				err,
			))
		return
	}

	if err := ek.ek.CheckConnection(req.Port, req.BaudRate); err != nil {
		err := errors.WithMessage(err, "handler.EK.CheckConnection")
		ek.logger.Error(err)
		c.JSON(http.StatusBadRequest,
			domain.NewDeliveryError(
				"Не удалось подключиться к прибору",
				err,
			))
		return
	}

	ek.logger.Info("connection with EK-04-USB established")

	c.Status(http.StatusOK)
}

func (ek EK) GetMeasures(c *gin.Context) {
	if err := ek.safe(); err != nil {
		c.JSON(http.StatusInternalServerError, err)
		return
	}

	data, err := ek.ek.GetMeasures()
	if err != nil {
		err := errors.WithMessage(err, "handler.EK.GetMeasures: GetMeasures")
		ek.logger.Error(err)
		c.JSON(http.StatusInternalServerError,
			domain.NewDeliveryError("Нет соединения с EK-04-USB", err))
		return
	}

	c.JSON(http.StatusOK, []uint16{data.Device1, data.Device2, data.Device3, data.Device4})
}

func (ek EK) Disconnect(c *gin.Context) {
	if !ek.ek.Connected() {
		c.Status(http.StatusOK)
		return
	}

	if err := ek.ek.Disconnect(); err != nil {
		err := errors.WithMessage(err, "handler.EK.Disconnect: Disconnect")
		ek.logger.Error(err)
		c.JSON(http.StatusInternalServerError,
			domain.NewDeliveryError(
				"Нет соединения с прибором",
				err,
			))
		return
	}

	ek.logger.Info("disconnected from " + domain.TypeEK04)
	c.Status(http.StatusOK)
}

func (ek EK) safe() *domain.DeliveryError {
	if !ek.ek.Connected() {
		settings, err := ek.settings.RestoreSettings(domain.TypeEK04)
		if err != nil {
			err := errors.WithMessage(err, "handler.EK.safe: RestoreSettings")
			ek.logger.Error(err)
			return domain.NewDeliveryError(
				"Нет соединения с "+domain.TypeEK04,
				err,
			)
		}

		if settings == nil {
			err := errors.New("handler.EK.safe: empty settings")
			ek.logger.Error(err)
			return domain.NewDeliveryError(
				"Нет соединения с "+domain.TypeEK04,
				err,
			)
		}

		if err := ek.ek.CheckConnection(settings.Port, settings.BaudRate); err != nil {
			err := errors.WithMessage(err, "handler.EK.safe: CheckConnection")
			ek.logger.Error(err)
			return domain.NewDeliveryError(
				"Нет соединения с "+domain.TypeEK04,
				err,
			)
		}
	}

	return nil
}

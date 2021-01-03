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
	Additel struct {
		additel   *repository.Additel
		settings  *repository.Settings
		validator *validator.Validate
		logger    *logrus.Entry
	}
)

func NewAdditelHandler(additel *repository.Additel, settings *repository.Settings, logger *logrus.Logger) *Additel {
	return &Additel{
		additel:   additel,
		settings:  settings,
		validator: validator.New(),
		logger:    logger.WithFields(logrus.Fields{"component": "handler.Additel"}),
	}
}

func (s Additel) CheckConnection(c *gin.Context) {
	var req serialPortConnectionRequest
	if err := c.BindJSON(&req); err != nil {
		err := errors.WithMessage(err, "handler.Additel.CheckConnection: Bind")
		s.logger.Error(err)
		c.JSON(http.StatusBadRequest,
			domain.NewDeliveryError(
				"Не удалось подключиться к прибору",
				err,
			))
		return
	}

	if err := s.validator.Struct(req); err != nil {
		err := errors.WithMessage(err, "handler.Additel.CheckConnection: Validate")
		s.logger.Error(err)
		c.JSON(http.StatusBadRequest,
			domain.NewDeliveryError(
				"Не удалось подключиться к прибору",
				err,
			))
		return
	}

	if err := s.additel.CheckConnection(req.Port, req.BaudRate); err != nil {
		err := errors.WithMessage(err, "handler.Additel.CheckConnection")
		s.logger.Error(err)
		c.JSON(http.StatusBadRequest,
			domain.NewDeliveryError(
				"Не удалось подключиться к прибору",
				err,
			))
		return
	}

	s.logger.Info("connection with Additel ADT780 established")

	c.Status(http.StatusOK)
}

func (s Additel) Disconnect(c *gin.Context) {
	if !s.additel.Connected() {
		c.Status(http.StatusOK)
		return
	}

	if err := s.additel.Disconnect(); err != nil {
		err := errors.WithMessage(err, "handler.Additel.Disconnect: Disconnect")
		s.logger.Error(err)
		c.JSON(http.StatusInternalServerError,
			domain.NewDeliveryError(
				"Нет соединения с прибором",
				err,
			))
		return
	}

	s.logger.Info("disconnected from Additel ADT780")
	c.Status(http.StatusOK)
}

func (s Additel) safe() *domain.DeliveryError {
	if !s.additel.Connected() {
		settings, err := s.settings.RestoreSettings(domain.TypeSPMK700)
		if err != nil {
			err := errors.WithMessage(err, "handler.Additel.safe: RestoreSettings")
			s.logger.Error(err)
			return domain.NewDeliveryError(
				"Нет соединения с Additel ADT780",
				err,
			)
		}

		if settings == nil {
			err := errors.New("handler.Additel.safe: empty settings")
			s.logger.Error(err)
			return domain.NewDeliveryError(
				"Нет соединения с Additel ADT780",
				err,
			)
		}

		if err := s.additel.CheckConnection(settings.Port, settings.BaudRate); err != nil {
			err := errors.WithMessage(err, "handler.Additel.safe: CheckConnection")
			s.logger.Error(err)
			return domain.NewDeliveryError(
				"Нет соединения с Additel ADT780",
				err,
			)
		}
	}

	return nil
}

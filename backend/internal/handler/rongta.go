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
	Rongta struct {
		rongta    *repository.Rongta
		settings  *repository.Settings
		validator *validator.Validate
		logger    *logrus.Entry
	}
)

func NewRongtaHandler(rongta *repository.Rongta, settings *repository.Settings, logger *logrus.Logger) *Rongta {
	return &Rongta{
		rongta:    rongta,
		settings:  settings,
		validator: validator.New(),
		logger:    logger.WithFields(logrus.Fields{"component": "handler.Rongta"}),
	}
}

func (s Rongta) CheckConnection(c *gin.Context) {
	var req serialPortConnectionRequest
	if err := c.BindJSON(&req); err != nil {
		err := errors.WithMessage(err, "handler.Rongta.CheckConnection: Bind")
		s.logger.Error(err)
		c.JSON(http.StatusBadRequest,
			domain.NewError(
				"Не удалось подключиться к прибору",
				err,
			))
		return
	}

	if err := s.validator.Struct(req); err != nil {
		err := errors.WithMessage(err, "handler.Rongta.CheckConnection: Validate")
		s.logger.Error(err)
		c.JSON(http.StatusBadRequest,
			domain.NewError(
				"Не удалось подключиться к прибору",
				err,
			))
		return
	}

	if err := s.rongta.CheckConnection(req.Address, req.Port, req.BaudRate); err != nil {
		err := errors.WithMessage(err, "handler.Rongta.CheckConnection")
		s.logger.Error(err)
		c.JSON(http.StatusBadRequest,
			domain.NewError(
				"Не удалось подключиться к прибору",
				err,
			))
		return
	}

	s.logger.Info("connection with Rongta established")

	c.Status(http.StatusOK)
}

func (s Rongta) Disconnect(c *gin.Context) {
	if !s.rongta.Connected() {
		c.Status(http.StatusOK)
		return
	}

	if err := s.rongta.Disconnect(); err != nil {
		err := errors.WithMessage(err, "handler.Rongta.Disconnect: Disconnect")
		s.logger.Error(err)
		c.JSON(http.StatusInternalServerError,
			domain.NewError(
				"Нет соединения с прибором",
				err,
			))
		return
	}

	s.logger.Info("disconnected from SPMK-700")
	c.Status(http.StatusOK)
}

func (s Rongta) safe() *domain.Error {
	if !s.rongta.Connected() {
		settings, err := s.settings.RestoreSettings(domain.TypeRongta)
		if err != nil {
			err := errors.WithMessage(err, "handler.Rongta.safe: RestoreSettings")
			s.logger.Error(err)
			return domain.NewError(
				"Нет соединения с Rongta RP500",
				err,
			)
		}

		if settings == nil {
			err := errors.New("handler.SPMK.safe: empty settings")
			s.logger.Error(err)
			return domain.NewError(
				"Нет соединения с Rongta RP500",
				err,
			)
		}

		if err := s.rongta.CheckConnection(settings.Address, settings.Port, settings.BaudRate); err != nil {
			err := errors.WithMessage(err, "handler.SPMK.safe: CheckConnection")
			s.logger.Error(err)
			return domain.NewError(
				"Нет соединения с Rongta RP500",
				err,
			)
		}
	}

	return nil
}

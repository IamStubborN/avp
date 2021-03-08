package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/pkg/errors"
	"github.com/sirupsen/logrus"

	"avp/backend/internal/domain"
	"avp/backend/internal/repository"
)

type (
	VPG struct {
		VPGRepo      *repository.VPG
		settingsRepo *repository.Settings
		validator    *validator.Validate
		logger       *logrus.Entry
	}
)

func NewVPGHandler(vpg *repository.VPG, settings *repository.Settings, logger *logrus.Logger) *VPG {
	return &VPG{
		VPGRepo:      vpg,
		settingsRepo: settings,
		validator:    validator.New(),
		logger:       logger.WithFields(logrus.Fields{"component": "handler.VPG"}),
	}
}

func (s VPG) CheckConnection(c *gin.Context) {
	var req serialPortConnectionRequest
	if err := c.BindJSON(&req); err != nil {
		err := errors.WithMessage(err, "handler.VPG.CheckConnection: Bind")
		s.logger.Error(err)
		c.JSON(http.StatusBadRequest,
			domain.NewDeliveryError(
				"Не удалось подключиться к прибору",
				err,
			))
		return
	}

	if err := s.validator.Struct(req); err != nil {
		err := errors.WithMessage(err, "handler.VPG.CheckConnection: Validate")
		s.logger.Error(err)
		c.JSON(http.StatusBadRequest,
			domain.NewDeliveryError(
				"Не удалось подключиться к прибору",
				err,
			))
		return
	}

	if err := s.VPGRepo.CheckConnection(req.Address, req.Port, req.BaudRate); err != nil {
		err := errors.WithMessage(err, "handler.VPG.CheckConnection")
		s.logger.Error(err)
		c.JSON(http.StatusBadRequest,
			domain.NewDeliveryError(
				"Не удалось подключиться к прибору",
				err,
			))
		return
	}

	s.logger.Info("connection with VPG established")

	c.Status(http.StatusOK)
}

func (s VPG) Disconnect(c *gin.Context) {
	if !s.VPGRepo.Connected() {
		c.Status(http.StatusOK)
		return
	}

	if err := s.VPGRepo.Disconnect(); err != nil {
		err := errors.WithMessage(err, "handler.VPG.Disconnect: Disconnect")
		s.logger.Error(err)
		c.JSON(http.StatusInternalServerError,
			domain.NewDeliveryError(
				"Нет соединения с прибором",
				err,
			))
		return
	}

	s.logger.Info("disconnected from VPG-117")
	c.Status(http.StatusOK)
}

func (s VPG) GetParameters(c *gin.Context) {
	if err := s.safe(); err != nil {
		c.JSON(http.StatusInternalServerError, err)
		return
	}

	parameters, err := s.VPGRepo.GetParameters()
	if err != nil {
		err := errors.WithMessage(err, "handler.VPG.GetMeasures: GetMeasures")
		s.logger.Error(err)
		c.JSON(http.StatusInternalServerError,
			domain.NewDeliveryError("Нет соединения с ВПЖ-117", err))
		return
	}

	s.logger.Infof("parameters: %+v", parameters)

	c.JSON(http.StatusOK, parameters)
}

func (s VPG) safe() *domain.DeliveryError {
	if !s.VPGRepo.Connected() {
		settings, err := s.settingsRepo.RestoreSettings(domain.TypeVPG117)
		if err != nil {
			err := errors.WithMessage(err, "handler.VPG.safe: RestoreSettings")
			s.logger.Error(err)
			return domain.NewDeliveryError(
				"Нет соединения с ВПЖ-117",
				err,
			)
		}

		if settings == nil {
			err := errors.New("handler.VPG.safe: empty settings")
			s.logger.Error(err)
			return domain.NewDeliveryError(
				"Нет соединения с ВПЖ-117",
				err,
			)
		}

		if err := s.VPGRepo.CheckConnection(settings.Address, settings.Port, settings.BaudRate); err != nil {
			err := errors.WithMessage(err, "handler.VPG.safe: CheckConnection")
			s.logger.Error(err)
			return domain.NewDeliveryError(
				"Нет соединения с ВПЖ-117",
				err,
			)
		}
	}

	return nil
}

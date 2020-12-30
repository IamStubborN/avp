package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/pkg/errors"

	"avp/backend/internal/domain"
	"avp/backend/internal/repository"

	"github.com/go-playground/validator/v10"
	"github.com/sirupsen/logrus"
)

type (
	Settings struct {
		settings  *repository.Settings
		validator *validator.Validate
		logger    *logrus.Entry
	}
)

func NewSettingsHandler(settings *repository.Settings, logger *logrus.Logger) *Settings {
	return &Settings{
		settings:  settings,
		validator: validator.New(),
		logger:    logger.WithFields(map[string]interface{}{"component": "handler.Settings"}),
	}
}

func (s Settings) AvailablePorts(c *gin.Context) {
	ports, err := s.settings.GetAvailablePorts()
	if err != nil {
		err := errors.WithMessage(err, "handler.Settings.AvailablePorts: GetAvailablePorts")
		s.logger.Error(err)
		c.JSON(http.StatusInternalServerError,
			domain.NewDeliveryError(
				"Внутренняя ошибка: не удалось найти порты",
				err,
			))
		return
	}

	s.logger.Infof("ports: %v", ports)

	c.JSON(http.StatusOK, gin.H{
		"ports": ports,
	})
}

func (s Settings) Load(c *gin.Context) {
	settings, err := s.settings.RestoreSettings(domain.ParseType(c.Query("type")))
	if err != nil {
		err := errors.WithMessage(err, "handler.Settings.RestoreSettings")
		s.logger.Error(err)
		c.JSON(http.StatusInternalServerError,
			domain.NewDeliveryError(
				"Внутренняя ошибка: не удалось загрузить данные настроек",
				err,
			))
		return
	}

	if settings == nil {
		c.Status(http.StatusNoContent)
		return
	}

	c.JSON(http.StatusOK, settings)
}

func (s Settings) Save(c *gin.Context) {
	var req serialPortConnectionRequest

	if err := c.BindJSON(&req); err != nil {
		err := errors.WithMessage(err, "handler.Settings.Save: Bind")
		s.logger.Error(err)
		c.JSON(http.StatusBadRequest,
			domain.NewDeliveryError(
				"Внутренняя ошибка: не правильный формат запроса на сохранение настроек",
				err,
			))
		return
	}

	s.logger.Infof("settings request: %+v", req)

	if err := s.validator.Struct(req); err != nil {
		err := errors.WithMessage(err, "handler.Settings.Save: Validate")
		s.logger.Error(err)
		c.JSON(http.StatusBadRequest,
			domain.NewDeliveryError(
				"Внутренняя ошибка: не валидные данные для сохранения настроек "+domain.ParseType(req.Type),
				err,
			))
		return
	}

	if err := s.settings.SaveSettings(
		req.Address,
		req.Port,
		req.BaudRate,
		domain.ParseType(req.Type),
		req.Paper,
	); err != nil {
		err := errors.WithMessage(err, "handler.Settings.Save: SaveSettings")
		s.logger.Error(err)
		c.JSON(http.StatusInternalServerError,
			domain.NewDeliveryError(
				"Внутренняя ошибка: невозможно сохранить настройки",
				err,
			))
		return
	}

	s.logger.Infof("settings saved: %+v", req)
}

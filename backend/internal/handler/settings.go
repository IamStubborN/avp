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
		settings  *repository.SettingsRepository
		validator *validator.Validate
		logger    *logrus.Entry
	}
)

func NewSettingsHandler(settings *repository.SettingsRepository, logger *logrus.Logger) *Settings {
	return &Settings{
		settings:  settings,
		validator: validator.New(),
		logger:    logger.WithFields(logrus.Fields{"component": "handler.Settings"}),
	}
}

func (s Settings) Load(c *gin.Context) {
	settings, err := s.settings.RestoreSPMKSettings()
	if err != nil {
		err := errors.WithMessage(err, "handler.Settings.RestoreSPMKSettings")
		s.logger.Error(err)
		c.JSON(http.StatusInternalServerError,
			domain.NewError(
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
	var req saveSettingsRequest
	if err := c.BindJSON(&req); err != nil {
		err := errors.WithMessage(err, "handler.Settings.Save: Bind")
		s.logger.Error(err)
		c.JSON(http.StatusBadRequest,
			domain.NewError(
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
			domain.NewError(
				"Внутренняя ошибка: не валидные данные для сохранения настроек SPMK-700",
				err,
			))
		return
	}

	if err := s.settings.SaveSPMKSettings(req.Address, req.Port, req.BaudRate); err != nil {
		err := errors.WithMessage(err, "handler.Settings.Save: SaveSPMKSettings")
		s.logger.Error(err)
		c.JSON(http.StatusInternalServerError,
			domain.NewError(
				"Внутренняя ошибка: невозможно сохранить настройки",
				err,
			))
		return
	}

	s.logger.Infof("settings saved: %+v", req)
}

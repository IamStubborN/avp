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
	Calibration struct {
		calibration *repository.Calibration
		validator   *validator.Validate
		logger      *logrus.Entry
	}
)

func NewCalibrationHandler(calibration *repository.Calibration, logger *logrus.Logger) *Calibration {
	return &Calibration{
		calibration: calibration,
		validator:   validator.New(),
		logger:      logger.WithFields(map[string]interface{}{"component": "handler.Calibration"}),
	}
}

func (h Calibration) Save(c *gin.Context) {
	var req domain.Calibration
	if err := c.BindJSON(&req); err != nil {
		err := errors.WithMessage(err, "handler.Calibration.Save: Bind")
		h.logger.Error(err)
		c.JSON(http.StatusBadRequest,
			domain.NewError(
				"Не правильный формат запроса на сохранение протоколов калибровки",
				err,
			))
		return
	}

	if err := h.validator.Struct(req); err != nil {
		err := errors.WithMessage(err, "handler.Calibration.Save: validate")
		h.logger.Error(err)
		c.JSON(http.StatusBadRequest,
			domain.NewError(
				"Не правильный формат запроса на сохранение протоколов калибровки",
				err,
			))
		return
	}

	if err := h.calibration.Save(c, req); err != nil {
		err := errors.WithMessage(err, "handler.Calibration.Save: Save")
		h.logger.Error(err)
		c.JSON(http.StatusInternalServerError,
			domain.NewError(
				"Не удалось сохранить протоколы калибровки",
				err,
			))
		return
	}

	c.Status(http.StatusOK)
}

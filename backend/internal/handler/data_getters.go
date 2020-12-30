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
	Data struct {
		data      *repository.Data
		validator *validator.Validate
		logger    *logrus.Entry
	}
)

func NewDataHandler(data *repository.Data, logger *logrus.Logger) *Data {
	return &Data{
		data:      data,
		validator: validator.New(),
		logger:    logger.WithFields(logrus.Fields{"component": "handler.Data"}),
	}
}

func (d Data) GetAll(c *gin.Context) {
	accuracies, err := d.data.GetAccuracies(c)
	if err != nil {
		err := errors.WithMessage(err, "handler.Data.GetAll")
		d.logger.Error(err)
		c.JSON(http.StatusInternalServerError,
			domain.NewDeliveryError(
				"Внутренняя ошибка: не загрузить классы точности",
				err,
			))
		return
	}

	limits, err := d.data.GetLimits(c)
	if err != nil {
		err := errors.WithMessage(err, "handler.Data.GetAll")
		d.logger.Error(err)
		c.JSON(http.StatusInternalServerError,
			domain.NewDeliveryError(
				"Внутренняя ошибка: не загрузить пределы измерений",
				err,
			))
		return
	}

	owners, err := d.data.GetOwners(c)
	if err != nil {
		err := errors.WithMessage(err, "handler.Data.GetAll")
		d.logger.Error(err)
		c.JSON(http.StatusInternalServerError,
			domain.NewDeliveryError(
				"Внутренняя ошибка: не загрузить владельцев",
				err,
			))
		return
	}

	operators, err := d.data.GetOperators(c)
	if err != nil {
		err := errors.WithMessage(err, "handler.Data.GetAll")
		d.logger.Error(err)
		c.JSON(http.StatusInternalServerError,
			domain.NewDeliveryError(
				"Внутренняя ошибка: не загрузить операторов",
				err,
			))
		return
	}

	references, err := d.data.GetReferences(c)
	if err != nil {
		err := errors.WithMessage(err, "handler.Data.GetAll")
		d.logger.Error(err)
		c.JSON(http.StatusInternalServerError,
			domain.NewDeliveryError(
				"Внутренняя ошибка: не загрузить образовые приборы",
				err,
			))
		return
	}

	devices, err := d.data.GetDevices(c)
	if err != nil {
		err := errors.WithMessage(err, "handler.Data.GetAll")
		d.logger.Error(err)
		c.JSON(http.StatusInternalServerError,
			domain.NewDeliveryError(
				"Внутренняя ошибка: не загрузить наименования приборов",
				err,
			))
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"devices":    devices,
		"accuracies": accuracies,
		"limits":     limits,
		"references": references,
		"owners":     owners,
		"operators":  operators,
	})
}

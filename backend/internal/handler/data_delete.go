package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/pkg/errors"

	"avp/backend/internal/domain"
)

func (d Data) DeleteAccuracies(c *gin.Context) {
	var req domain.Accuracy
	var err error
	if req.ID, err = strconv.Atoi(c.Param("id")); err != nil {
		err := errors.WithMessage(err, "handler.Data.DeleteDevices: Bind")
		d.logger.Error(err)
		c.JSON(http.StatusBadRequest,
			domain.NewDeliveryError(
				"Внутренняя ошибка: не правильный формат запроса на удаление класса точности",
				err,
			))
		return
	}

	if err := d.data.DeleteAccuracy(c, req); err != nil {
		err := errors.WithMessage(err, "handler.Data.DeleteAccuracies: DeleteAccuracy")
		d.logger.Error(err)
		c.JSON(http.StatusInternalServerError,
			domain.NewDeliveryError(
				"Внутренняя ошибка: невозможно удалить класс точности",
				err,
			))
		return
	}

	accuracies, err := d.data.GetAccuracies(c)
	if err != nil {
		err := errors.WithMessage(err, "handler.Data.DeleteAccuracies: GetAccuracies")
		d.logger.Error(err)
		c.JSON(http.StatusInternalServerError,
			domain.NewDeliveryError(
				"Внутренняя ошибка: не удалось получить список классов точности",
				err,
			))
		return
	}

	c.JSON(http.StatusOK, accuracies)
}

func (d Data) DeleteDevices(c *gin.Context) {
	var req domain.Device
	var err error
	if req.ID, err = strconv.Atoi(c.Param("id")); err != nil {
		err := errors.WithMessage(err, "handler.Data.DeleteDevices: Bind")
		d.logger.Error(err)
		c.JSON(http.StatusBadRequest,
			domain.NewDeliveryError(
				"Внутренняя ошибка: не правильный формат запроса на удаление наименования прибора",
				err,
			))
		return
	}

	if err := d.data.DeleteDevice(c, req); err != nil {
		err := errors.WithMessage(err, "handler.Data.DeleteDevices: DeleteDevice")
		d.logger.Error(err)
		c.JSON(http.StatusInternalServerError,
			domain.NewDeliveryError(
				"Внутренняя ошибка: невозможно удалить наименование прибора",
				err,
			))
		return
	}

	devices, err := d.data.GetDevices(c)
	if err != nil {
		err := errors.WithMessage(err, "handler.Data.DeleteDevices: GetDevices")
		d.logger.Error(err)
		c.JSON(http.StatusInternalServerError,
			domain.NewDeliveryError(
				"Внутренняя ошибка: не удалось получить список наименований приборов",
				err,
			))
		return
	}

	c.JSON(http.StatusOK, devices)
}

func (d Data) DeleteLimits(c *gin.Context) {
	var req domain.Limit
	var err error
	if req.ID, err = strconv.Atoi(c.Param("id")); err != nil {
		err := errors.WithMessage(err, "handler.Data.DeleteLimits: Bind")
		d.logger.Error(err)
		c.JSON(http.StatusBadRequest,
			domain.NewDeliveryError(
				"Внутренняя ошибка: не правильный формат запроса на удаление предела измерений",
				err,
			))
		return
	}

	if err := d.data.DeleteLimit(c, req); err != nil {
		err := errors.WithMessage(err, "handler.Data.DeleteLimits: DeleteLimit")
		d.logger.Error(err)
		c.JSON(http.StatusInternalServerError,
			domain.NewDeliveryError(
				"Внутренняя ошибка: невозможно удалить предел измерений",
				err,
			))
		return
	}

	limits, err := d.data.GetLimits(c)
	if err != nil {
		err := errors.WithMessage(err, "handler.Data.DeleteLimits: GetLimits")
		d.logger.Error(err)
		c.JSON(http.StatusInternalServerError,
			domain.NewDeliveryError(
				"Внутренняя ошибка: не удалось получить список пределов измерений",
				err,
			))
		return
	}

	c.JSON(http.StatusOK, limits)
}

func (d Data) DeleteOperators(c *gin.Context) {
	var req domain.Operator
	var err error
	if req.ID, err = strconv.Atoi(c.Param("id")); err != nil {
		err := errors.WithMessage(err, "handler.Data.DeleteOperators: Bind")
		d.logger.Error(err)
		c.JSON(http.StatusBadRequest,
			domain.NewDeliveryError(
				"Внутренняя ошибка: не правильный формат запроса на удаление оператора",
				err,
			))
		return
	}

	if err := d.data.DeleteOperator(c, req); err != nil {
		err := errors.WithMessage(err, "handler.Data.DeleteOperators: DeleteOperator")
		d.logger.Error(err)
		c.JSON(http.StatusInternalServerError,
			domain.NewDeliveryError(
				"Внутренняя ошибка: невозможно удалить оператора",
				err,
			))
		return
	}

	operators, err := d.data.GetOperators(c)
	if err != nil {
		err := errors.WithMessage(err, "handler.Data.DeleteOperators: GetOperators")
		d.logger.Error(err)
		c.JSON(http.StatusInternalServerError,
			domain.NewDeliveryError(
				"Внутренняя ошибка: не удалось получить список операторов",
				err,
			))
		return
	}

	c.JSON(http.StatusOK, operators)
}

func (d Data) DeleteOwners(c *gin.Context) {
	var req domain.Owner
	var err error
	if req.ID, err = strconv.Atoi(c.Param("id")); err != nil {
		err := errors.WithMessage(err, "handler.Data.DeleteOwners: Bind")
		d.logger.Error(err)
		c.JSON(http.StatusBadRequest,
			domain.NewDeliveryError(
				"Внутренняя ошибка: не правильный формат запроса на удаление владельца",
				err,
			))
		return
	}

	if err := d.data.DeleteOwner(c, req); err != nil {
		err := errors.WithMessage(err, "handler.Data.DeleteOwners: DeleteOwner")
		d.logger.Error(err)
		c.JSON(http.StatusInternalServerError,
			domain.NewDeliveryError(
				"Внутренняя ошибка: невозможно удалить владельца",
				err,
			))
		return
	}

	owners, err := d.data.GetOwners(c)
	if err != nil {
		err := errors.WithMessage(err, "handler.Data.DeleteOwners: GetOwners")
		d.logger.Error(err)
		c.JSON(http.StatusInternalServerError,
			domain.NewDeliveryError(
				"Внутренняя ошибка: не удалось получить список владельцев",
				err,
			))
		return
	}

	c.JSON(http.StatusOK, owners)
}

func (d Data) DeleteReference(c *gin.Context) {
	var req domain.Reference
	var err error
	if req.ID, err = strconv.Atoi(c.Param("id")); err != nil {
		err := errors.WithMessage(err, "handler.Data.DeleteReference: Bind")
		d.logger.Error(err)
		c.JSON(http.StatusBadRequest,
			domain.NewDeliveryError(
				"Внутренняя ошибка: не правильный формат запроса на удаление образцового прибора",
				err,
			))
		return
	}
	if err := d.data.DeleteReference(c, req); err != nil {
		err := errors.WithMessage(err, "handler.Data.DeleteReference: DeleteReference")
		d.logger.Error(err)
		c.JSON(http.StatusInternalServerError,
			domain.NewDeliveryError(
				"Внутренняя ошибка: невозможно удалить образцовый прибор",
				err,
			))
		return
	}

	references, err := d.data.GetReferences(c)
	if err != nil {
		err := errors.WithMessage(err, "handler.Data.DeleteReference: GetOwners")
		d.logger.Error(err)
		c.JSON(http.StatusInternalServerError,
			domain.NewDeliveryError(
				"Внутренняя ошибка: не удалось получить список образцовых приборов",
				err,
			))
		return
	}

	c.JSON(http.StatusOK, references)
}

package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/pkg/errors"

	"avp/backend/internal/domain"
)

func (d Data) InsertAccuracies(c *gin.Context) {
	var req domain.Accuracy
	if err := c.BindJSON(&req); err != nil {
		err := errors.WithMessage(err, "handler.Data.InsertAccuracies: Bind")
		d.logger.Error(err)
		c.JSON(http.StatusBadRequest,
			domain.NewDeliveryError(
				"Внутренняя ошибка: не правильный формат запроса на сохранение класса точности",
				err,
			))
		return
	}

	if err := d.data.InsertAccuracy(c, req); err != nil {
		err := errors.WithMessage(err, "handler.Data.InsertAccuracies: UpdateAccuracy")
		d.logger.Error(err)
		c.JSON(http.StatusInternalServerError,
			domain.NewDeliveryError(
				"Внутренняя ошибка: невозможно сохранить класс точности",
				err,
			))
		return
	}

	accuracies, err := d.data.GetAccuracies(c)
	if err != nil {
		err := errors.WithMessage(err, "handler.Data.InsertAccuracies: GetAccuracies")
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

func (d Data) InsertDevices(c *gin.Context) {
	var req domain.Device
	if err := c.BindJSON(&req); err != nil {
		err := errors.WithMessage(err, "handler.Data.InsertDevices: Bind")
		d.logger.Error(err)
		c.JSON(http.StatusBadRequest,
			domain.NewDeliveryError(
				"Внутренняя ошибка: не правильный формат запроса на сохранение наименования прибора",
				err,
			))
		return
	}

	req.Type = domain.DeviceTypeManometer

	if err := d.data.InsertDevice(c, req); err != nil {
		err := errors.WithMessage(err, "handler.Data.InsertDevices: UpdateDevice")
		d.logger.Error(err)
		c.JSON(http.StatusInternalServerError,
			domain.NewDeliveryError(
				"Внутренняя ошибка: невозможно сохранить наименование прибора",
				err,
			))
		return
	}

	devices, err := d.data.GetDevices(c)
	if err != nil {
		err := errors.WithMessage(err, "handler.Data.InsertDevices: GetDevices")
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

func (d Data) InsertSapphires(c *gin.Context) {
	var req domain.Device
	if err := c.BindJSON(&req); err != nil {
		err := errors.WithMessage(err, "handler.Data.InsertSapphires: Bind")
		d.logger.Error(err)
		c.JSON(http.StatusBadRequest,
			domain.NewDeliveryError(
				"Внутренняя ошибка: не правильный формат запроса на сохранение наименования прибора",
				err,
			))
		return
	}

	req.Type = domain.DeviceTypeSapphire

	if err := d.data.InsertDevice(c, req); err != nil {
		err := errors.WithMessage(err, "handler.Data.InsertSapphires: UpdateDevice")
		d.logger.Error(err)
		c.JSON(http.StatusInternalServerError,
			domain.NewDeliveryError(
				"Внутренняя ошибка: невозможно сохранить наименование прибора",
				err,
			))
		return
	}

	devices, err := d.data.GetDevices(c)
	if err != nil {
		err := errors.WithMessage(err, "handler.Data.InsertSapphires: GetDevices")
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

func (d Data) InsertLimits(c *gin.Context) {
	var req domain.Limit
	if err := c.BindJSON(&req); err != nil {
		err := errors.WithMessage(err, "handler.Data.InsertLimits: Bind")
		d.logger.Error(err)
		c.JSON(http.StatusBadRequest,
			domain.NewDeliveryError(
				"Внутренняя ошибка: не правильный формат запроса на сохранение предела измерений",
				err,
			))
		return
	}

	if err := d.data.InsertLimit(c, req); err != nil {
		err := errors.WithMessage(err, "handler.Data.InsertLimits: UpdateLimit")
		d.logger.Error(err)
		c.JSON(http.StatusInternalServerError,
			domain.NewDeliveryError(
				"Внутренняя ошибка: невозможно сохранить предел измерений",
				err,
			))
		return
	}

	limits, err := d.data.GetLimits(c)
	if err != nil {
		err := errors.WithMessage(err, "handler.Data.InsertLimits: GetLimits")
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

func (d Data) InsertOperators(c *gin.Context) {
	var req domain.Operator
	if err := c.BindJSON(&req); err != nil {
		err := errors.WithMessage(err, "handler.Data.InsertOperators: Bind")
		d.logger.Error(err)
		c.JSON(http.StatusBadRequest,
			domain.NewDeliveryError(
				"Внутренняя ошибка: не правильный формат запроса на сохранение оператора",
				err,
			))
		return
	}

	operator, err := d.data.GetOperatorByName(c.Request.Context(), req.Name)
	if err != nil {
		err := errors.WithMessage(err, "handler.Data.InsertOperators: GetOperatorByName")
		d.logger.Error(err)
		c.JSON(http.StatusInternalServerError,
			domain.NewDeliveryError(
				"Внутренняя ошибка: невозможно сохранить оператора",
				err,
			))
		return
	}

	if operator != nil {
		err := errors.WithMessage(
			errors.Errorf("mark %v already exists", req.Mark),
			"handler.Data.InsertOperators: InsertOperator",
		)
		d.logger.Error(err)
		c.JSON(http.StatusBadRequest,
			domain.NewDeliveryError(
				"Указанное имя оператора уже существует",
				err,
			))
		return
	}

	operator, err = d.data.GetOperatorByMark(c.Request.Context(), req.Mark)
	if err != nil {
		err := errors.WithMessage(err, "handler.Data.InsertOperators: GetOperatorByMark")
		d.logger.Error(err)
		c.JSON(http.StatusInternalServerError,
			domain.NewDeliveryError(
				"Внутренняя ошибка: невозможно сохранить оператора",
				err,
			))
		return
	}

	if operator != nil {
		err := errors.WithMessage(
			errors.Errorf("name %v already exists", req.Name),
			"handler.Data.InsertOperators: InsertOperator",
		)
		d.logger.Error(err)
		c.JSON(http.StatusBadRequest,
			domain.NewDeliveryError(
				"Указанный номер клейма уже существует",
				err,
			))
		return
	}

	if err := d.data.InsertOperator(c, req); err != nil {
		err := errors.WithMessage(err, "handler.Data.InsertOperators: InsertOperator")
		d.logger.Error(err)
		c.JSON(http.StatusInternalServerError,
			domain.NewDeliveryError(
				"Внутренняя ошибка: невозможно сохранить оператора",
				err,
			))
		return
	}

	operators, err := d.data.GetOperators(c)
	if err != nil {
		err := errors.WithMessage(err, "handler.Data.InsertOperators: GetOperators")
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

func (d Data) InsertOwners(c *gin.Context) {
	var req domain.Owner
	if err := c.BindJSON(&req); err != nil {
		err := errors.WithMessage(err, "handler.Data.InsertOwners: Bind")
		d.logger.Error(err)
		c.JSON(http.StatusBadRequest,
			domain.NewDeliveryError(
				"Внутренняя ошибка: не правильный формат запроса на сохранение владельца",
				err,
			))
		return
	}

	if err := d.data.InsertOwner(c, req); err != nil {
		err := errors.WithMessage(err, "handler.Data.InsertOwners: UpdateOwner")
		d.logger.Error(err)
		c.JSON(http.StatusInternalServerError,
			domain.NewDeliveryError(
				"Внутренняя ошибка: невозможно сохранить владельца",
				err,
			))
		return
	}

	owners, err := d.data.GetOwners(c)
	if err != nil {
		err := errors.WithMessage(err, "handler.Data.InsertOwners: GetOwners")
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

func (d Data) InsertReference(c *gin.Context) {
	var req domain.Reference
	if err := c.BindJSON(&req); err != nil {
		err := errors.WithMessage(err, "handler.Data.UpdateReference: Bind")
		d.logger.Error(err)
		c.JSON(http.StatusBadRequest,
			domain.NewDeliveryError(
				"Внутренняя ошибка: не правильный формат запроса на сохранение образцового прибора",
				err,
			))
		return
	}

	if err := d.data.InsertReference(c, req); err != nil {
		err := errors.WithMessage(err, "handler.Data.UpdateReference: UpdateReference")
		d.logger.Error(err)
		c.JSON(http.StatusInternalServerError,
			domain.NewDeliveryError(
				"Внутренняя ошибка: невозможно сохранить образцовый прибор",
				err,
			))
		return
	}

	references, err := d.data.GetReferences(c)
	if err != nil {
		err := errors.WithMessage(err, "handler.Data.UpdateReference: GetOwners")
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

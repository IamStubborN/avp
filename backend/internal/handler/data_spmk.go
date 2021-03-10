package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/pkg/errors"

	"avp/backend/internal/domain"
)

func (d Data) SaveLatest(c *gin.Context) {
	var req domain.LatestData
	if err := c.BindJSON(&req); err != nil {
		err := errors.WithMessage(err, "handler.Data.SaveSPMKLatest: Bind")
		d.logger.Error(err)
		c.JSON(http.StatusBadRequest,
			domain.NewDeliveryError(
				"Не правильный формат запроса на сохранение значений окружающей среды",
				err,
			))
		return
	}

	req.Type = domain.ParseType(c.Param("type"))

	if err := d.validator.Struct(req); err != nil {
		err := errors.WithMessage(err, "handler.Data.SaveSPMKLatest: Validate")
		d.logger.Error(err)
		c.JSON(http.StatusBadRequest,
			domain.NewDeliveryError(
				"Не удалось сохранить значения окружающей среды",
				err,
			))
		return
	}

	if err := d.data.SaveLatest(c, req); err != nil {
		err := errors.WithMessage(err, "handler.Data.SaveSPMKLatest: SaveSPMKLatest")
		d.logger.Error(err)
		c.JSON(http.StatusInternalServerError,
			domain.NewDeliveryError(
				"Внутренняя ошибка: невозможно сохранить значения окружающей среды",
				err,
			))
		return
	}

	c.Status(http.StatusOK)
}

func (d Data) GetLatest(c *gin.Context) {
	latest, err := d.data.GetLatest(c, domain.ParseType(c.Param("type")))
	if err != nil {
		err := errors.WithMessage(err, "handler.SPMK.GetSPMKLatest: GetSPMKLatest")
		d.logger.Error(err)
		c.JSON(http.StatusInternalServerError,
			domain.NewDeliveryError(
				"Не удалось загрузить последние значения окружающей среды",
				err,
			))
		return
	}

	if latest == nil {
		c.Status(http.StatusNoContent)
		return
	}

	d.logger.Infof("latest: %v", latest)

	c.JSON(http.StatusOK, latest)
}

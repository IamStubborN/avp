package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/pkg/errors"

	"avp/backend/internal/domain"
	"avp/backend/internal/repository"

	"github.com/go-playground/validator/v10"
	"github.com/sirupsen/logrus"
)

type (
	Protocols struct {
		protocols *repository.Protocols
		data      *repository.Data
		excel     *repository.Excel
		validator *validator.Validate
		logger    *logrus.Entry
	}
)

func NewProtocolsHandler(
	protocols *repository.Protocols,
	data *repository.Data,
	excel *repository.Excel,
	logger *logrus.Logger,
) *Protocols {
	return &Protocols{
		protocols: protocols,
		data:      data,
		excel:     excel,
		validator: validator.New(),
		logger:    logger.WithFields(map[string]interface{}{"component": "handler.Protocols"}),
	}
}

func (h Protocols) Autocompletes(c *gin.Context) {
	manometers, err := h.protocols.Autocompletes(c, domain.DeviceTypeManometer)
	if err != nil {
		err := errors.WithMessage(err, "handler.Protocols.Autocompletes: Autocompletes")
		h.logger.Error(err)
		c.JSON(http.StatusInternalServerError,
			domain.NewDeliveryError(
				"Не удалось получить данный для автоподстановки",
				err,
			))
		return
	}

	sapphires, err := h.protocols.Autocompletes(c, domain.DeviceTypeSapphire)
	if err != nil {
		err := errors.WithMessage(err, "handler.Protocols.Autocompletes: Autocompletes")
		h.logger.Error(err)
		c.JSON(http.StatusInternalServerError,
			domain.NewDeliveryError(
				"Не удалось получить данный для автоподстановки",
				err,
			))
		return
	}

	c.JSON(http.StatusOK, gin.H{
		domain.DeviceTypeSapphire:  sapphires,
		domain.DeviceTypeManometer: manometers,
	})
}

func (h Protocols) Counts(c *gin.Context) {
	results, err := h.protocols.Counts(c)
	if err != nil {
		err := errors.WithMessage(err, "handler.Protocols.Counts: Counts")
		h.logger.Error(err)
		c.JSON(http.StatusInternalServerError,
			domain.NewDeliveryError(
				"Не удалось получить количество протоколов",
				err,
			))
		return
	}

	if len(results) == 0 {
		c.Status(http.StatusNoContent)
		return
	}

	c.JSON(http.StatusOK, results)
}

func (h Protocols) Save(c *gin.Context) {
	var req domain.Protocol
	if err := c.BindJSON(&req); err != nil {
		err := errors.WithMessage(err, "handler.Protocols.SaveSPMK: Bind")
		h.logger.Error(err)
		c.JSON(http.StatusBadRequest,
			domain.NewDeliveryError(
				"Не правильный формат запроса на сохранение протоколов калибровки",
				err,
			))
		return
	}

	if err := h.validator.Struct(req); err != nil {
		err := errors.WithMessage(err, "handler.Protocols.SaveSPMK: validate")
		h.logger.Error(err)
		c.JSON(http.StatusBadRequest,
			domain.NewDeliveryError(
				"Не правильный формат запроса на сохранение протоколов калибровки",
				err,
			))
		return
	}

	operators, err := h.data.GetOperators(c)
	if err != nil {
		err := errors.WithMessage(err, "handler.Protocols.SaveSPMK: GetOperators")
		h.logger.Error(err)
		c.JSON(http.StatusBadRequest,
			domain.NewDeliveryError(
				"Невозможно получить список операторов",
				err,
			))
		return
	}

	req.FillOperatorMark(operators...)

	ids, err := h.protocols.Save(c, req)
	if err != nil {
		err := errors.WithMessage(err, "handler.Protocols.SaveSPMK: SaveSPMK")
		h.logger.Error(err)
		c.JSON(http.StatusInternalServerError,
			domain.NewDeliveryError(
				"Не удалось сохранить протоколы калибровки",
				err,
			))
		return
	}

	c.JSON(http.StatusOK, gin.H{"ids": ids})
}

func (h Protocols) GetAll(c *gin.Context) {
	var req domain.Filter
	if err := c.BindJSON(&req); err != nil {
		err := errors.WithMessage(err, "handler.Protocols.GetAll: Bind")
		h.logger.Error(err)
		c.JSON(http.StatusBadRequest,
			domain.NewDeliveryError(
				"Не правильный формат запроса на получение протоколов",
				err,
			))
		return
	}

	if err := h.validator.Struct(req); err != nil {
		err := errors.WithMessage(err, "handler.Protocols.GetAll: validate")
		h.logger.Error(err)
		c.JSON(http.StatusBadRequest,
			domain.NewDeliveryError(
				"Не правильный формат запроса на получение протоколов",
				err,
			))
		return
	}

	protocols, count, err := h.protocols.GetAll(c, req)
	if err != nil {
		err := errors.WithMessage(err, "handler.Protocols.GetAll: validate")
		h.logger.Error(err)
		c.JSON(http.StatusBadRequest,
			domain.NewDeliveryError(
				"Не удалось получить протоколы",
				err,
			))
		return
	}

	if len(protocols) == 0 {
		c.Status(http.StatusNoContent)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"count":     count,
		"protocols": protocols,
	})
}

func (h Protocols) ExcelFull(c *gin.Context) {
	var req FormExcelRequest
	var err error
	req.ID, err = strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		err := errors.WithMessage(err, "handler.Protocols.ExcelFull: Param")
		h.logger.Error(err)
		c.JSON(http.StatusBadRequest,
			domain.NewDeliveryError(
				"Не правильный формат запроса на формирование протокола в Excel",
				err,
			))
		return
	}

	protocol, err := h.protocols.ByID(c, req.ID)
	if err != nil {
		err := errors.WithMessage(err, "handler.Protocols.ExcelFull: validate")
		h.logger.Error(err)
		c.JSON(http.StatusBadRequest,
			domain.NewDeliveryError(
				"Не правильный формат запроса на формирование протокола в Excel",
				err,
			))
		return
	}

	if protocol == nil {
		err := errors.New("handler.Protocols.ExcelFull: protocol not found")
		h.logger.Error(err)
		c.JSON(http.StatusBadRequest,
			domain.NewDeliveryError(
				"Не удалось сформировать протокол",
				err,
			))
		return
	}

	if err := h.excel.FullProtocol(protocol); err != nil {
		err := errors.WithMessage(err, "handler.Protocols.ExcelFull: FullProtocol")
		h.logger.Error(err)
		c.JSON(http.StatusBadRequest,
			domain.NewDeliveryError(
				"Не удалось сформировать протокол",
				err,
			))
		return
	}

	c.Status(http.StatusOK)
}

func (h Protocols) Find(c *gin.Context) {
	req := byNumberRequest{Number: c.Param("number"), Type: c.Query("type")}
	if err := h.validator.Struct(req); err != nil {
		err := errors.WithMessage(err, "handler.Protocols.Find: validate")
		h.logger.Error(err)
		c.JSON(http.StatusBadRequest,
			domain.NewDeliveryError(
				"Не правильный формат запроса на получение протоколов",
				err,
			))
		return
	}

	protocol, err := h.protocols.ByNumberAndType(c, req.Number, req.Type)
	if err != nil {
		err := errors.WithMessage(err, "handler.Protocols.Find: validate")
		h.logger.Error(err)
		c.JSON(http.StatusBadRequest,
			domain.NewDeliveryError(
				"Не правильный формат запроса на получение данных протокола",
				err,
			))
		return
	}

	if protocol == nil {
		c.Status(http.StatusNoContent)
		return
	}

	c.JSON(http.StatusOK, protocol)
}

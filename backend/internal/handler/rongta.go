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
		protocols *repository.Protocols
		validator *validator.Validate
		logger    *logrus.Entry
	}
)

func NewRongtaHandler(
	rongta *repository.Rongta,
	settings *repository.Settings,
	protocols *repository.Protocols,
	logger *logrus.Logger,
) *Rongta {
	return &Rongta{
		rongta:    rongta,
		settings:  settings,
		protocols: protocols,
		validator: validator.New(),
		logger:    logger.WithFields(logrus.Fields{"component": "handler.Rongta"}),
	}
}

func (r Rongta) CheckConnection(c *gin.Context) {
	var req serialPortConnectionRequest
	if err := c.BindJSON(&req); err != nil {
		err := errors.WithMessage(err, "handler.Rongta.CheckConnection: Bind")
		r.logger.Error(err)
		c.JSON(http.StatusBadRequest,
			domain.NewDeliveryError(
				"Не удалось подключиться к прибору",
				err,
			))
		return
	}

	if err := r.validator.Struct(req); err != nil {
		err := errors.WithMessage(err, "handler.Rongta.CheckConnection: Validate")
		r.logger.Error(err)
		c.JSON(http.StatusBadRequest,
			domain.NewDeliveryError(
				"Не удалось подключиться к прибору",
				err,
			))
		return
	}

	if err := r.rongta.CheckConnection(req.Address, req.Port, req.BaudRate); err != nil {
		err := errors.WithMessage(err, "handler.Rongta.CheckConnection")
		r.logger.Error(err)
		c.JSON(http.StatusBadRequest,
			domain.NewDeliveryError(
				"Не удалось подключиться к прибору",
				err,
			))
		return
	}

	r.logger.Info("connection with Rongta established")

	c.Status(http.StatusOK)
}

func (r Rongta) Print(c *gin.Context) {
	var req PrintRequest
	if err := c.BindJSON(&req); err != nil {
		err := errors.WithMessage(err, "handler.Rongta.Print: Bind")
		r.logger.Error(err)
		c.JSON(http.StatusBadRequest,
			domain.NewDeliveryError(
				"Не удалось подключиться к прибору",
				err,
			))
		return
	}

	if err := r.validator.Struct(req); err != nil {
		err := errors.WithMessage(err, "handler.Rongta.Print: Validate")
		r.logger.Error(err)
		c.JSON(http.StatusBadRequest,
			domain.NewDeliveryError(
				"Не удалось подключиться к прибору",
				err,
			))
		return
	}

	protocols, err := r.protocols.ByIDs(c.Request.Context(), req.IDs...)
	if err != nil {
		err := errors.WithMessage(err, "handler.Rongta.Print: ByIDs")
		r.logger.Error(err)
		c.JSON(http.StatusBadRequest,
			domain.NewDeliveryError(
				"Не удалось найти протоколы",
				err,
			))
		return
	}

	if len(protocols) == 0 {
		err := errors.WithMessage(err, "handler.Rongta.Print: ByIDs")
		r.logger.Error(err)
		c.JSON(http.StatusBadRequest,
			domain.NewDeliveryError(
				"Не удалось найти протоколы",
				err,
			))
		return
	}

	if err := r.safe(); err != nil {
		c.JSON(http.StatusInternalServerError, err)
		return
	}

	if err := r.rongta.Print(protocols...); err != nil {
		err := errors.WithMessage(err, "handler.Rongta.CheckConnection")
		r.logger.Error(err)
		c.JSON(http.StatusBadRequest,
			domain.NewDeliveryError(
				"Не удалось подключиться к прибору",
				err,
			))
		return
	}

	r.logger.Info("connection with Rongta established")

	c.Status(http.StatusOK)
}
func (r Rongta) Disconnect(c *gin.Context) {
	if !r.rongta.Connected() {
		c.Status(http.StatusOK)
		return
	}

	if err := r.rongta.Disconnect(); err != nil {
		err := errors.WithMessage(err, "handler.Rongta.Disconnect: Disconnect")
		r.logger.Error(err)
		c.JSON(http.StatusInternalServerError,
			domain.NewDeliveryError(
				"Нет соединения с прибором",
				err,
			))
		return
	}

	r.logger.Info("disconnected from SPMK-700")
	c.Status(http.StatusOK)
}

func (r Rongta) safe() *domain.DeliveryError {
	if !r.rongta.Connected() {
		settings, err := r.settings.RestoreSettings(domain.TypeRongta)
		if err != nil {
			err := errors.WithMessage(err, "handler.Rongta.safe: RestoreSettings")
			r.logger.Error(err)
			return domain.NewDeliveryError(
				"Нет соединения с Rongta RP500",
				err,
			)
		}

		if settings == nil {
			err := errors.New("handler.SPMK.safe: empty settings")
			r.logger.Error(err)
			return domain.NewDeliveryError(
				"Нет соединения с Rongta RP500",
				err,
			)
		}

		if err := r.rongta.CheckConnection(settings.Address, settings.Port, settings.BaudRate); err != nil {
			err := errors.WithMessage(err, "handler.SPMK.safe: CheckConnection")
			r.logger.Error(err)
			return domain.NewDeliveryError(
				"Нет соединения с Rongta RP500",
				err,
			)
		}
	}

	return nil
}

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
	Additel struct {
		additel   *repository.Additel
		settings  *repository.Settings
		validator *validator.Validate
		logger    *logrus.Entry
	}
)

func NewAdditelHandler(additel *repository.Additel, settings *repository.Settings, logger *logrus.Logger) *Additel {
	return &Additel{
		additel:   additel,
		settings:  settings,
		validator: validator.New(),
		logger:    logger.WithFields(logrus.Fields{"component": "handler.Additel"}),
	}
}

func (a Additel) CheckConnection(c *gin.Context) {
	var req serialPortConnectionRequest
	if err := c.BindJSON(&req); err != nil {
		err := errors.WithMessage(err, "handler.Additel.CheckConnection: Bind")
		a.logger.Error(err)
		c.JSON(http.StatusBadRequest,
			domain.NewDeliveryError(
				"Не удалось подключиться к прибору",
				err,
			))
		return
	}

	if err := a.validator.Struct(req); err != nil {
		err := errors.WithMessage(err, "handler.Additel.CheckConnection: Validate")
		a.logger.Error(err)
		c.JSON(http.StatusBadRequest,
			domain.NewDeliveryError(
				"Не удалось подключиться к прибору",
				err,
			))
		return
	}

	if err := a.additel.CheckConnection(req.Port, req.BaudRate); err != nil {
		err := errors.WithMessage(err, "handler.Additel.CheckConnection")
		a.logger.Error(err)
		c.JSON(http.StatusBadRequest,
			domain.NewDeliveryError(
				"Не удалось подключиться к прибору",
				err,
			))
		return
	}

	a.logger.Info("connection with Additel ADT780 established")

	c.Status(http.StatusOK)
}

func (a Additel) SetZero(c *gin.Context) {
	if err := a.safe(); err != nil {
		c.JSON(http.StatusInternalServerError, err)
		return
	}

	if err := a.additel.SetZero(); err != nil {
		err := errors.WithMessage(err, "handler.Additel.SetZero: SetZero")
		a.logger.Error(err)
		c.JSON(http.StatusInternalServerError,
			domain.NewDeliveryError(
				"Невозможно обнулить, необходимо сбросить давление",
				err,
			))
		return
	}

	a.logger.Info("setZero on Additel ADT780")
	c.Status(http.StatusOK)
}

func (a Additel) SetPressure(c *gin.Context) {
	if err := a.safe(); err != nil {
		c.JSON(http.StatusInternalServerError, err)
		return
	}

	var req AdditelSetPointRequest

	if err := c.Bind(&req); err != nil {
		err := errors.WithMessage(err, "handler.Additel.SetPressure: Bind")
		a.logger.Error(err)
		c.JSON(http.StatusInternalServerError,
			domain.NewDeliveryError(
				"Не удалось подключиться к прибору",
				err,
			))
		return
	}

	if err := a.validator.Struct(req); err != nil {
		err := errors.WithMessage(err, "handler.Additel.SetPressure: Validate")
		a.logger.Error(err)
		c.JSON(http.StatusBadRequest,
			domain.NewDeliveryError(
				"Не удалось подключиться к прибору",
				err,
			))
		return
	}

	if err := a.additel.SetPressurePoint(req.Point); err != nil {
		switch e := err.(type) {
		case *domain.AdditelError:
			switch e.Code {
			case "-222":
				c.JSON(http.StatusBadRequest,
					domain.NewDeliveryError(
						"Невозможно установить давление: лимит датчика",
						err,
					))
				return
			}
		}
		err := errors.WithMessage(err, "handler.Additel.SetPressure: SetPressurePoint")
		a.logger.Error(err)
		c.JSON(http.StatusInternalServerError,
			domain.NewDeliveryError(
				"Не удалось подключиться к прибору",
				err,
			))
		return
	}

	a.logger.Infof("setting pressure on Additel ADT780: %v", req.Point)

	c.Status(http.StatusOK)
}

func (a Additel) IsPressureStable(c *gin.Context) {
	if err := a.safe(); err != nil {
		c.JSON(http.StatusInternalServerError, err)
		return
	}

	result, err := a.additel.GetPressureStable()
	if err != nil {
		err := errors.WithMessage(err, "handler.Additel.IsPressureStable: GetPressureStable")
		a.logger.Error(err)
		c.JSON(http.StatusInternalServerError,
			domain.NewDeliveryError(
				"Не удалось подключиться к прибору",
				err,
			))
		return
	}

	c.JSON(http.StatusOK, result)
}

func (a Additel) GetReferenceLimits(c *gin.Context) {
	if err := a.safe(); err != nil {
		c.JSON(http.StatusInternalServerError, err)
		return
	}

	lower, err := a.additel.GetReferenceLowerLimit()
	if err != nil {
		err := errors.WithMessage(err, "handler.Additel.GetReferenceDevice: GetReferenceLowerLimit")
		a.logger.Error(err)
		c.JSON(http.StatusInternalServerError,
			domain.NewDeliveryError(
				"Не удалось подключиться к прибору",
				err,
			))
		return
	}

	upper, err := a.additel.GetReferenceUpperLimit()
	if err != nil {
		err := errors.WithMessage(err, "handler.Additel.GetReferenceDevice: GetReferenceUpperLimit")
		a.logger.Error(err)
		c.JSON(http.StatusInternalServerError,
			domain.NewDeliveryError(
				"Не удалось подключиться к прибору",
				err,
			))
		return
	}

	a.logger.Infof("reference limits is: lower - %v,%v; upper:  %v,%v",
		lower.Value, lower.Unit, upper.Value, upper.Unit)

	c.JSON(http.StatusOK, gin.H{
		"lower": lower,
		"upper": upper,
	})
}
func (a Additel) GetSystemPressure(c *gin.Context) {
	if err := a.safe(); err != nil {
		c.JSON(http.StatusInternalServerError, err)
		return
	}

	pressure, err := a.additel.GetCurrentPressure(domain.GetPlusPressure)
	if err != nil {
		err := errors.WithMessage(err, "handler.Additel.GetLimits: GetLowerLimit")
		a.logger.Error(err)
		c.JSON(http.StatusInternalServerError,
			domain.NewDeliveryError(
				"Не удалось подключиться к прибору",
				err,
			))
		return
	}

	a.logger.Infof("current system pressure is: %v,%v", pressure.Value, pressure.Unit)

	c.JSON(http.StatusOK, pressure)
}

func (a Additel) GetPressure(c *gin.Context) {
	if err := a.safe(); err != nil {
		c.JSON(http.StatusInternalServerError, err)
		return
	}

	pressure, err := a.additel.GetCurrentPressure(domain.GetCurrentPressure)
	if err != nil {
		err := errors.WithMessage(err, "handler.Additel.SetZero: SetZero")
		a.logger.Error(err)
		c.JSON(http.StatusInternalServerError,
			domain.NewDeliveryError(
				"Не удалось подключиться к прибору",
				err,
			))
		return
	}

	a.logger.Infof("getting pressure on Additel ADT780: %v, %s", pressure.Value, pressure.Unit)
	c.JSON(http.StatusOK, pressure)
}

func (a Additel) Disconnect(c *gin.Context) {
	if !a.additel.Connected() {
		c.Status(http.StatusOK)
		return
	}

	if err := a.additel.Disconnect(); err != nil {
		err := errors.WithMessage(err, "handler.Additel.Disconnect: Disconnect")
		a.logger.Error(err)
		c.JSON(http.StatusInternalServerError,
			domain.NewDeliveryError(
				"Нет соединения с прибором",
				err,
			))
		return
	}

	a.logger.Info("disconnected from Additel ADT780")
	c.Status(http.StatusOK)
}

func (a Additel) safe() *domain.DeliveryError {
	if !a.additel.Connected() {
		settings, err := a.settings.RestoreSettings(domain.TypeAdditel)
		if err != nil {
			err := errors.WithMessage(err, "handler.Additel.safe: RestoreSettings")
			a.logger.Error(err)
			return domain.NewDeliveryError(
				"Нет соединения с Additel ADT780",
				err,
			)
		}

		if settings == nil {
			err := errors.New("handler.Additel.safe: empty settings")
			a.logger.Error(err)
			return domain.NewDeliveryError(
				"Нет соединения с Additel ADT780",
				err,
			)
		}

		if err := a.additel.CheckConnection(settings.Port, settings.BaudRate); err != nil {
			err := errors.WithMessage(err, "handler.Additel.safe: CheckConnection")
			a.logger.Error(err)
			return domain.NewDeliveryError(
				"Нет соединения с Additel ADT780",
				err,
			)
		}
	}

	return nil
}

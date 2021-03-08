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
	SPMK struct {
		spmk      *repository.SPMK
		settings  *repository.Settings
		validator *validator.Validate
		logger    *logrus.Entry
	}
)

func NewSPMKHandler(spmk *repository.SPMK, settings *repository.Settings, logger *logrus.Logger) *SPMK {
	return &SPMK{
		spmk:      spmk,
		settings:  settings,
		validator: validator.New(),
		logger:    logger.WithFields(logrus.Fields{"component": "handler.SPMK"}),
	}
}

func (s SPMK) CheckConnection(c *gin.Context) {
	var req serialPortConnectionRequest
	if err := c.BindJSON(&req); err != nil {
		err := errors.WithMessage(err, "handler.SPMK.CheckConnection: Bind")
		s.logger.Error(err)
		c.JSON(http.StatusBadRequest,
			domain.NewDeliveryError(
				"Не удалось подключиться к прибору",
				err,
			))
		return
	}

	if err := s.validator.Struct(req); err != nil {
		err := errors.WithMessage(err, "handler.SPMK.CheckConnection: Validate")
		s.logger.Error(err)
		c.JSON(http.StatusBadRequest,
			domain.NewDeliveryError(
				"Не удалось подключиться к прибору",
				err,
			))
		return
	}

	if err := s.spmk.CheckConnection(req.Address, req.Port, req.BaudRate); err != nil {
		err := errors.WithMessage(err, "handler.SPMK.CheckConnection")
		s.logger.Error(err)
		c.JSON(http.StatusBadRequest,
			domain.NewDeliveryError(
				"Не удалось подключиться к прибору",
				err,
			))
		return
	}

	s.logger.Info("connection with SPMK established")

	c.Status(http.StatusOK)
}

func (s SPMK) Disconnect(c *gin.Context) {
	if !s.spmk.Connected() {
		c.Status(http.StatusOK)
		return
	}

	if err := s.spmk.Disconnect(); err != nil {
		err := errors.WithMessage(err, "handler.SPMK.Disconnect: Disconnect")
		s.logger.Error(err)
		c.JSON(http.StatusInternalServerError,
			domain.NewDeliveryError(
				"Нет соединения с прибором",
				err,
			))
		return
	}

	s.logger.Info("disconnected from SPMK-700")
	c.Status(http.StatusOK)
}

func (s SPMK) SetZero(c *gin.Context) {
	if err := s.safe(); err != nil {
		c.JSON(http.StatusInternalServerError, err)
		return
	}

	if err := s.spmk.SetZero(); err != nil {
		err := errors.WithMessage(err, "handler.SPMK.SetZero: SetZero")
		s.logger.Error(err)
		c.JSON(http.StatusInternalServerError,
			domain.NewDeliveryError(
				"Не удалось подключиться к прибору",
				err,
			))
		return
	}

	s.logger.Info("setZero on SPMK-700")
	c.Status(http.StatusOK)
}

func (s SPMK) GetPressure(c *gin.Context) {
	if err := s.safe(); err != nil {
		c.JSON(http.StatusInternalServerError, err)
		return
	}

	pressure, err := s.spmk.GetPressure()
	if err != nil {
		err := errors.WithMessage(err, "handler.SPMK.GetMeasures: GetMeasures")
		s.logger.Error(err)
		c.JSON(http.StatusInternalServerError,
			domain.NewDeliveryError("Нет соединения с SPMK-700", err))
		return
	}

	s.logger.Infof("pressure: %+v", pressure)

	c.JSON(http.StatusOK, pressure)
}

func (s SPMK) ChangeUnit(c *gin.Context) {
	var req ChangeSPMKUnitsRequest
	if err := c.BindJSON(&req); err != nil {
		err := errors.WithMessage(err, "handler.SPMK.ChangeUnit: Bind")
		s.logger.Error(err)
		c.JSON(http.StatusBadRequest,
			domain.NewDeliveryError(
				"Не удалось подключиться к прибору",
				err,
			))
		return
	}

	if err := s.validator.Struct(req); err != nil {
		err := errors.WithMessage(err, "handler.SPMK.ChangeUnit: Validate")
		s.logger.Error(err)
		c.JSON(http.StatusBadRequest,
			domain.NewDeliveryError(
				"Не удалось подключиться к прибору",
				err,
			))
		return
	}

	if err := s.safe(); err != nil {
		c.JSON(http.StatusInternalServerError, err)
		return
	}

	if err := s.spmk.ChangeUnit(req.Unit); err != nil {
		err := errors.WithMessage(err, "handler.SPMK.ChangeUnit: SetZero")
		s.logger.Error(err)
		c.JSON(http.StatusInternalServerError,
			domain.NewDeliveryError(
				"Не удалось подключиться к прибору",
				err,
			))
		return
	}

	c.Status(http.StatusOK)
}

func (s SPMK) safe() *domain.DeliveryError {
	if !s.spmk.Connected() {
		settings, err := s.settings.RestoreSettings(domain.TypeSPMK700)
		if err != nil {
			err := errors.WithMessage(err, "handler.SPMK.safe: RestoreSettings")
			s.logger.Error(err)
			return domain.NewDeliveryError(
				"Нет соединения с SPMK-700",
				err,
			)
		}

		if settings == nil {
			err := errors.New("handler.SPMK.safe: empty settings")
			s.logger.Error(err)
			return domain.NewDeliveryError(
				"Нет соединения с SPMK-700",
				err,
			)
		}

		if err := s.spmk.CheckConnection(settings.Address, settings.Port, settings.BaudRate); err != nil {
			err := errors.WithMessage(err, "handler.SPMK.safe: CheckConnection")
			s.logger.Error(err)
			return domain.NewDeliveryError(
				"Нет соединения с SPMK-700",
				err,
			)
		}
	}

	return nil
}

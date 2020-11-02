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
		SPMKRepo     *repository.SPMK
		SettingsRepo *repository.Settings
		validator    *validator.Validate
		logger       *logrus.Entry
	}
)

func NewSPMKHandler(spmk *repository.SPMK, settings *repository.Settings, logger *logrus.Logger) *SPMK {
	return &SPMK{
		SPMKRepo:     spmk,
		SettingsRepo: settings,
		validator:    validator.New(),
		logger:       logger.WithFields(logrus.Fields{"component": "handler.SPMK"}),
	}
}

func (s SPMK) CheckConnection(c *gin.Context) {
	var req checkSerialPortConnectionRequest
	if err := c.BindJSON(&req); err != nil {
		err := errors.WithMessage(err, "handler.SPMK.CheckConnection: Bind")
		s.logger.Error(err)
		c.JSON(http.StatusBadRequest,
			domain.NewError(
				"Не удалось подключиться к прибору",
				err,
			))
		return
	}

	if err := s.validator.Struct(req); err != nil {
		err := errors.WithMessage(err, "handler.SPMK.CheckConnection: Validate")
		s.logger.Error(err)
		c.JSON(http.StatusBadRequest,
			domain.NewError(
				"Не удалось подключиться к прибору",
				err,
			))
		return
	}

	if err := s.SPMKRepo.CheckConnection(req.Address, req.Port, req.BaudRate); err != nil {
		err := errors.WithMessage(err, "handler.SPMK.CheckConnection")
		s.logger.Error(err)
		c.JSON(http.StatusBadRequest,
			domain.NewError(
				"Не удалось подключиться к прибору",
				err,
			))
		return
	}

	s.logger.Info("connection with SPMK established")

	c.Status(http.StatusOK)
}

func (s SPMK) AvailablePorts(c *gin.Context) {
	ports, err := s.SPMKRepo.GetAvailablePorts()
	if err != nil {
		err := errors.WithMessage(err, "handler.SPMK.AvailablePorts: GetAvailablePorts")
		s.logger.Error(err)
		c.JSON(http.StatusInternalServerError,
			domain.NewError(
				"Внутренняя ошибка: не удалось найти порты",
				err,
			))
		return
	}

	s.logger.Infof("ports: %v", ports)

	c.JSON(http.StatusOK, gin.H{
		"ports": ports,
	})
}

func (s SPMK) Disconnect(c *gin.Context) {
	if err := s.safe(); err != nil {
		c.JSON(http.StatusInternalServerError, err)
		return
	}

	if err := s.SPMKRepo.Disconnect(); err != nil {
		err := errors.WithMessage(err, "handler.SPMK.Disconnect: Disconnect")
		s.logger.Error(err)
		c.JSON(http.StatusInternalServerError,
			domain.NewError(
				"Не удалось отключиться к прибору",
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

	if err := s.SPMKRepo.SetZero(); err != nil {
		err := errors.WithMessage(err, "handler.SPMK.SetZero: SetZero")
		s.logger.Error(err)
		c.JSON(http.StatusInternalServerError,
			domain.NewError(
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

	pressure, err := s.SPMKRepo.GetPressure()
	if err != nil {
		err := errors.WithMessage(err, "handler.SPMK.GetPressure: GetPressure")
		s.logger.Error(err)
		c.JSON(http.StatusInternalServerError,
			domain.NewError("Нет соединения с SPMK-700", err))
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
			domain.NewError(
				"Не удалось подключиться к прибору",
				err,
			))
		return
	}

	if err := s.validator.Struct(req); err != nil {
		err := errors.WithMessage(err, "handler.SPMK.ChangeUnit: Validate")
		s.logger.Error(err)
		c.JSON(http.StatusBadRequest,
			domain.NewError(
				"Не удалось подключиться к прибору",
				err,
			))
		return
	}

	if err := s.safe(); err != nil {
		c.JSON(http.StatusInternalServerError, err)
		return
	}

	if err := s.SPMKRepo.ChangeUnit(req.Unit); err != nil {
		err := errors.WithMessage(err, "handler.SPMK.ChangeUnit: SetZero")
		s.logger.Error(err)
		c.JSON(http.StatusInternalServerError,
			domain.NewError(
				"Не удалось подключиться к прибору",
				err,
			))
		return
	}

	c.Status(http.StatusOK)
}

func (s SPMK) safe() *domain.Error {
	if !s.SPMKRepo.Connected() {
		settings, err := s.SettingsRepo.RestoreSettings(repository.TypeSPMK700)
		if err != nil {
			err := errors.WithMessage(err, "handler.SPMK.safe: RestoreSettings")
			s.logger.Error(err)
			return domain.NewError(
				"Нет соединения с SPMK-700",
				err,
			)
		}

		if settings == nil {
			err := errors.New("handler.SPMK.safe: empty settings")
			s.logger.Error(err)
			return domain.NewError(
				"Нет соединения с SPMK-700",
				err,
			)
		}

		if err := s.SPMKRepo.CheckConnection(settings.Address, settings.Port, settings.BaudRate); err != nil {
			err := errors.WithMessage(err, "handler.SPMK.safe: CheckConnection")
			s.logger.Error(err)
			return domain.NewError(
				"Нет соединения с SPMK-700",
				err,
			)
		}
	}

	return nil
}

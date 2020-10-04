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
		SPMKService *repository.SPMK
		validator   *validator.Validate
		logger      *logrus.Entry
	}
)

func NewSPMKHandler(spmk *repository.SPMK, logger *logrus.Logger) *SPMK {
	return &SPMK{
		SPMKService: spmk,
		validator:   validator.New(),
		logger:      logger.WithFields(logrus.Fields{"component": "handler.SPMK"}),
	}
}

func (s SPMK) CheckConnection(c *gin.Context) {
	var req checkSMPKConnectionRequest
	if err := c.BindJSON(&req); err != nil {
		err := errors.WithMessage(err, "handler.SPMK.CheckConnection: Bind")
		s.logger.Error(err)
		c.JSON(http.StatusBadRequest,
			domain.NewError(
				"Внутренняя ошибка: не правильный формат запроса на проверку соединения",
				err,
			))
		return
	}

	if err := s.validator.Struct(req); err != nil {
		err := errors.WithMessage(err, "handler.SPMK.CheckConnection: Validate")
		s.logger.Error(err)
		c.JSON(http.StatusBadRequest,
			domain.NewError(
				"Внутренняя ошибка: не валидные данные запроса на проверку соединения",
				err,
			))
		return
	}

	if err := s.SPMKService.CheckConnection(req.Address, req.Port, req.BaudRate); err != nil {
		err := errors.WithMessage(err, "handler.SPMK.CheckConnection")
		s.logger.Error(err)
		c.JSON(http.StatusBadRequest,
			domain.NewError(
				"Не удалось подключиться к прибору",
				err,
			))
		return
	}

	s.logger.Info("connection established")

	c.JSON(http.StatusOK, nil)
}

func (s SPMK) AvailablePorts(c *gin.Context) {
	ports, err := s.SPMKService.GetAvailablePorts()
	if err != nil {
		err := errors.WithMessage(err, "handler.SPMK.AvailablePorts: GetAvailablePorts")
		s.logger.Error(err)
		c.JSON(http.StatusInternalServerError,
			domain.NewError(
				"Внутренняя ошибка: не удалось подключиться к прибору",
				err,
			))
		return
	}

	s.logger.Infof("ports: %v", ports)

	c.JSON(http.StatusOK, gin.H{
		"ports": ports,
	})
}

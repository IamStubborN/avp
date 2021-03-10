package internal

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"

	"avp/backend/internal/config"
	"avp/backend/internal/handler"
)

type API struct {
	address string
	mode    string

	spmk      *handler.SPMK
	settings  *handler.Settings
	protocols *handler.Protocols
	data      *handler.Data
	vpg       *handler.VPG
	rongta    *handler.Rongta
	additel   *handler.Additel
	ek        *handler.EK

	logger *logrus.Entry
}

func NewAPI(
	cfg config.APIConfig,
	spmk *handler.SPMK,
	settings *handler.Settings,
	protocols *handler.Protocols,
	data *handler.Data,
	vpg *handler.VPG,
	rongta *handler.Rongta,
	additel *handler.Additel,
	ek *handler.EK,
	logger *logrus.Logger,
) *API {
	return &API{
		address:   cfg.Address,
		mode:      cfg.Mode,
		spmk:      spmk,
		data:      data,
		settings:  settings,
		protocols: protocols,
		vpg:       vpg,
		rongta:    rongta,
		additel:   additel,
		ek:        ek,
		logger:    logger.WithFields(logrus.Fields{"component": "api"}),
	}
}

func (a *API) Run(ctx context.Context) {
	gin.SetMode(a.mode)

	router := gin.Default()

	// Setting routes
	a.routes(router)

	s := &http.Server{
		Addr:         a.address,
		Handler:      router,
		ReadTimeout:  120 * time.Second,
		WriteTimeout: 20 * time.Second,
	}

	go func() {
		<-ctx.Done()

		// timeout for graceful shutdown cfg after signal
		shutdown, cancel := context.WithTimeout(
			context.Background(),
			5*time.Second,
		)
		defer cancel()

		if err := s.Shutdown(shutdown); err != nil {
			if err != http.ErrServerClosed {
				a.logger.Fatalf("failed to start server: %v", err)
			}

			a.logger.Infof("gin server shutdown: %v", err)
		}
	}()

	a.logger.Infof("Starting gin server on %s", a.address)

	if err := s.ListenAndServe(); err != nil {
		a.logger.Info(err)
	}
}

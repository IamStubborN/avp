package main

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"runtime"
	"sync"
	"syscall"
	"time"

	rice "github.com/GeertJohan/go.rice"
	_ "github.com/mutecomm/go-sqlcipher/v4"
	"github.com/sirupsen/logrus"

	"avp/backend/internal"
	"avp/backend/internal/config"
	"avp/backend/internal/domain"
	"avp/backend/internal/handler"
	"avp/backend/internal/repository"
)

func main() {
	data := rice.MustFindBox("./data")
	dist := rice.MustFindBox("../frontend/dist").HTTPBox()

	logger := logrus.New()

	l := logger.WithFields(logrus.Fields{"component": "main"})

	configData, err := data.Bytes("config.yaml")
	if err != nil {
		l.Fatalf("failed to find config.yaml: %v", err)
	}

	migrations, err := data.String("migration.sql")
	if err != nil {
		l.Fatalf("failed to find migration.sql: %v", err)
	}

	l.Info("load data: success")

	cfg := config.NewConfig(configData, logger)
	api := bindDependencies(cfg, migrations, logger)
	ctx := gracefulHandle(logger)

	var wg sync.WaitGroup

	count := 0

	apiCheck := testAPI()
	webCheck := testWEB()

	if !apiCheck {
		count++
	}

	if !webCheck {
		count++
	}

	wg.Add(count)

	if !apiCheck {
		go func() {
			defer wg.Done()
			api.Run(ctx)
		}()
	}

	if !webCheck {
		go func() {
			defer wg.Done()
			web(ctx, cfg.Web, dist, logger)
		}()
	}

	if err := openBrowser(cfg.Web.Address); err != nil {
		l.Fatalf("failed to open browser: %v", err)
	}

	wg.Wait()
}

func bindDependencies(cfg *config.Config, migrations string, logger *logrus.Logger) *internal.API {
	db := openDB(cfg.Database, migrations, logger)

	spmkRepository := repository.NewSPMKRepository(cfg.SPMK, domain.NewCommander(logger), logger)
	settingsRepository := repository.NewSettingsRepository(db)
	dataRepository := repository.NewDataRepository(db)
	calibrationRepository := repository.NewCalibrationRepository(db)

	spmkHandler := handler.NewSPMKHandler(spmkRepository, settingsRepository, logger)
	calibrationHandler := handler.NewCalibrationHandler(calibrationRepository, logger)
	settingsHandler := handler.NewSettingsHandler(settingsRepository, logger)
	dataHandler := handler.NewDataHandler(dataRepository, logger)

	return internal.NewAPI(cfg.API, spmkHandler, settingsHandler, calibrationHandler, dataHandler, logger)
}

func openDB(cfg config.DatabaseConfig, migrations string, logger *logrus.Logger) *sql.DB {

	l := logger.WithFields(logrus.Fields{"component": "database"})

	db, err := sql.Open("sqlite3", cfg.DSN)
	if err != nil {
		l.Fatalf("failed to open database: %v", err)
	}

	if _, err := db.Exec(migrations); err != nil {
		l.Fatalf("failed to exec migrations: %v", err)
	}

	return db
}

func gracefulHandle(logger *logrus.Logger) context.Context {
	l := logger.WithFields(logrus.Fields{"component": "graceful"})

	c := make(chan os.Signal, 1)
	signal.Notify(c, syscall.SIGHUP, os.Interrupt, syscall.SIGTERM)

	ctx, cancel := context.WithCancel(context.Background())

	go func() {
		osSignal := <-c
		l.Debugf("received signal %q", osSignal)
		cancel()
	}()

	return ctx
}

func web(ctx context.Context, cfg config.WebConfig, dist *rice.HTTPBox, logger *logrus.Logger) {
	l := logger.WithFields(logrus.Fields{"component": "web"})

	mux := http.NewServeMux()
	mux.Handle("/", http.FileServer(dist))

	s := &http.Server{
		Addr:         cfg.Address,
		Handler:      mux,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 40 * time.Second,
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
			l.Info("http server shutdown: %v", err)
		}
	}()

	l.Infof("Starting http server on %s", cfg.Address)
	// Starting server
	if err := s.ListenAndServe(); err != nil {
		l.Info(err)
	}
}

func openBrowser(url string) (err error) {
	url = "http://" + url
	switch runtime.GOOS {
	case "linux":
		err = exec.Command("xdg-open", url).Start()
	case "windows":
		err = exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
	case "darwin":
		err = exec.Command("open", url).Start()
	default:
		err = fmt.Errorf("unsupported platform")
	}
	return err
}

func testWEB() bool {
	resp, err := http.Get("http://localhost:8080")
	if err != nil {
		return false
	}

	return resp.StatusCode == http.StatusOK
}

func testAPI() bool {
	resp, err := http.Get("http://localhost:3000/api/v1/status")
	if err != nil {
		return false
	}

	return resp.StatusCode == http.StatusOK
}

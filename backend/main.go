package main

import (
	"context"
	"database/sql"
	"io"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	rice "github.com/GeertJohan/go.rice"
	"github.com/denisbrodbeck/machineid"
	_ "github.com/mutecomm/go-sqlcipher/v4"
	"github.com/sirupsen/logrus"

	"avp/backend/internal"
	"avp/backend/internal/config"
	"avp/backend/internal/domain"
	"avp/backend/internal/handler"
	"avp/backend/internal/repository"
	"avp/backend/internal/tools/encrypter"
)

func main() {
	if time.Now().After(time.Date(2021, 05, 1, 0, 0, 0, 0, time.Local)) {
		return
	}

	data := rice.MustFindBox("./data")
	dist := rice.MustFindBox("../frontend/dist").HTTPBox()

	logger := logrus.New()

	l := logger.WithFields(logrus.Fields{"component": "main"})

	cfgEnc, err := data.Bytes("config.enc")
	if err != nil {
		l.Fatalf("failed to find config.yaml: %v", err)
	}

	migrations, err := data.String("migration.sql")
	if err != nil {
		l.Fatalf("failed to find migration.sql: %v", err)
	}

	xlsTemplate, err := data.Open("sapphire_template.xlsx")
	if err != nil {
		l.Fatalf("failed to find sapphire_template.xlsx: %v", err)
	}

	template4025, err := data.String("40x25mm.tpl")
	if err != nil {
		l.Fatalf("failed to find 40x25mm.tpl: %v", err)
	}

	configData, err := encrypter.Decrypt(cfgEnc, []byte(migrations)[0:32])
	if err != nil {
		l.Fatalf("failed to decrypt config: %v", err)
	}

	id, err := machineid.ProtectedID(string(cfgEnc))
	if err != nil {
		l.Fatalf("failed to identify machine: %v", err)
	}

	cfg := config.NewConfig(configData, logger)
	opener := repository.NewOpener()
	api := bindDependencies(cfg, id, opener, xlsTemplate, template4025, migrations, logger)
	ctx := gracefulHandle(logger)

	http.DefaultClient.Timeout = 100 * time.Millisecond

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

	if err := opener.Browser(cfg.Web.Address); err != nil {
		l.Fatalf("failed to open browser: %v", err)
	}

	wg.Wait()
}

func bindDependencies(
	cfg *config.Config,
	id string,
	opener *repository.Opener,
	xlsTemplate io.ReadSeeker,
	template4025, migrations string,
	logger *logrus.Logger,
) *internal.API {
	db := openDB(cfg.Database, migrations, logger)

	securityRepository := repository.NewSecurityRepository(db)

	if err := securityRepository.Check(id, cfg.API.Mode); err != nil {
		logger.Fatalln("don't do this")
	}

	spmkRepository := repository.NewSPMKRepository(cfg.SPMK, domain.NewSPMKCommander(logger), logger)
	settingsRepository := repository.NewSettingsRepository(db)
	dataRepository := repository.NewDataRepository(db)
	protocolsRepository := repository.NewProtocolsRepository(db)
	excelRepository := repository.NewExcelRepository(opener, xlsTemplate)
	vpgRepository := repository.NewVPGRepository(logger)
	rongtaRepository := repository.NewRongtaRepository(cfg.SPMK, template4025, logger)
	additelRepository := repository.NewAdditelRepository(cfg.SPMK, domain.NewAdditelCommander(logger), logger)
	ekRepository := repository.NewEKRepository(cfg.SPMK, logger)

	spmkHandler := handler.NewSPMKHandler(spmkRepository, settingsRepository, logger)
	protocolsHandler := handler.NewProtocolsHandler(protocolsRepository, dataRepository, excelRepository, logger)
	settingsHandler := handler.NewSettingsHandler(settingsRepository, logger)
	dataHandler := handler.NewDataHandler(dataRepository, logger)
	vpgHandler := handler.NewVPGHandler(vpgRepository, settingsRepository, logger)
	rongtaHandler := handler.NewRongtaHandler(rongtaRepository, settingsRepository, protocolsRepository, logger)
	additelHandler := handler.NewAdditelHandler(additelRepository, settingsRepository, logger)
	ekHandler := handler.NewEKHandler(ekRepository, settingsRepository, logger)

	return internal.NewAPI(
		cfg.API,
		spmkHandler,
		settingsHandler,
		protocolsHandler,
		dataHandler,
		vpgHandler,
		rongtaHandler,
		additelHandler,
		ekHandler,
		logger,
	)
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
			l.Infof("http server shutdown: %v", err)
		}
	}()

	l.Infof("Starting http server on %s", cfg.Address)
	// Starting server
	if err := s.ListenAndServe(); err != nil {
		l.Info(err)
	}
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

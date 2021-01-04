package main

import (
	"context"
	"database/sql"
	"io"
	"net/http"
	"os"
	"os/signal"
	"strconv"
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

	xlsTemplate, err := data.Open("sapphire_template.xlsx")
	if err != nil {
		l.Fatalf("failed to find sapphire_template.xlsx: %v", err)
	}

	template4025, err := data.String("40x25mm.tpl")
	if err != nil {
		l.Fatalf("failed to find 40x25mm.tpl: %v", err)
	}

	cfg := config.NewConfig(configData, logger)
	opener := repository.NewOpener()
	api := bindDependencies(cfg, opener, xlsTemplate, template4025, migrations, logger)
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

	// if err := opener.Browser(cfg.Web.Address); err != nil {
	// 	l.Fatalf("failed to open browser: %v", err)
	// }

	wg.Wait()
}

func bindDependencies(
	cfg *config.Config,
	opener *repository.Opener,
	xlsTemplate io.ReadSeeker,
	template4025, migrations string,
	logger *logrus.Logger,
) *internal.API {
	db := openDB(cfg.Database, migrations, logger)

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

	// fill(db, l)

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

func fill(db *sql.DB, l *logrus.Entry) {
	queryProtocols := `insert into protocols (name, number, position, owner, accuracy, "limit", unit, points, date, result, 
                  		     result_id, humidity, pressure, temperature, comment, operator) 
                       		 values (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`

	queryPoints := `insert into results (pressures, uppers, downs, variations, errors, allowables, results) 
						values (?,?,?,?,?,?,?)`

	for i := 0; i < 20000; i++ {
		pressures := "0.0000,2.5000,5.0000,7.5000,10.0000"
		uppers := "0.0011,0.0011,0.0017,0.0017,0.0011"
		downs := "0.0016,0.0007,0.0007,0.0010,0.0010"
		variations := "0.0002,0.0000,0.0000,0.0010,0.0000"
		errors := "0.0017,2.4985,4.9985,7.4995,9.9995"
		allowables := "0.0250,0.0250,0.0250,0.0250,0.0250"
		results := "true,false,false,false,false"

		res, err := db.Exec(queryPoints, pressures, uppers, downs, variations, errors, allowables, results)
		if err != nil {
			l.Fatal(err)
		}

		id, err := res.LastInsertId()
		if err != nil {
			l.Fatal(err)
		}

		iter := strconv.Itoa(i)
		if _, err := db.Exec(
			queryProtocols,
			iter,
			iter,
			iter,
			iter,
			iter+"."+iter,
			iter+":"+iter,
			"kg",
			5,
			time.Now(),
			false,
			id,
			"50.5",
			"740.4",
			"23.3",
			"test",
			"Василий",
		); err != nil {
			l.Fatal(err)
		}
	}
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

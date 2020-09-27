package main

import (
	"database/sql"

	"github.com/leaanthony/mewn"
	"github.com/wailsapp/wails"
	"github.com/wailsapp/wails/lib/logger"

	"avp/internal"

	_ "github.com/mutecomm/go-sqlcipher/v4"
)

func basic() string {
	return "Hello World!"
}

func main() {
	js := mewn.String("./frontend/dist/app.js")
	css := mewn.String("./frontend/dist/app.css")
	cfg := mewn.Bytes("./config.yaml")
	migrations := mewn.String("./migration.sql")

	log := logger.NewCustomLogger("main")

	app := wails.CreateApp(&wails.AppConfig{
		Width:            1600,
		Height:           900,
		Title:            "AVP",
		JS:               js,
		CSS:              css,
		Colour:           "#131313",
		Resizable:        true,
		DisableInspector: false,
	})

	bindDependencies(cfg, migrations, app, log)

	if err := app.Run(); err != nil {
		log.Fatalf("failed to run application: %v", err)
	}
}

func bindDependencies(cfg []byte, migrations string, app *wails.App, log *logger.CustomLogger) {
	config := internal.NewConfig(cfg, log)
	emitter := internal.NewEmitter()
	spmk := internal.NewSPMKConnection(config.SPMK, internal.NewCommander(), emitter)
	db := openDB(config.Database, migrations, log)
	settingsRepo := internal.NewSettingsRepo(db)

	app.Bind(basic)
	app.Bind(spmk)
	app.Bind(settingsRepo)
	app.Bind(emitter)
}

func openDB(cfg internal.Database, migrations string, log *logger.CustomLogger) *sql.DB {
	db, err := sql.Open("sqlite3", cfg.DSN)
	if err != nil {
		log.Fatalf("failed to open database: %v", err)
	}

	if _, err := db.Exec(migrations); err != nil {
		log.Fatalf("failed to exec migrations: %v", err)
	}

	return db
}

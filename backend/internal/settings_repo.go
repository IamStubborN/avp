package internal

import (
	"database/sql"

	"github.com/wailsapp/wails/lib/logger"
)

type (
	SettingsRepo struct {
		db  *sql.DB
		log *logger.CustomLogger
	}
)

func NewSettingsRepo(db *sql.DB) *SettingsRepo {
	return &SettingsRepo{
		db:  db,
		log: logger.NewCustomLogger("SettingsRepo"),
	}
}

func (r SettingsRepo) SaveSPMKSettings(data map[string]interface{}) error {
	r.log.Infof("SettingsRepo.SaveSPMKSettings: received: %v", data)

	query := `insert into settings(id, baud_rate, com_port, address) values ($1, $2, $3, $4)
				on conflict (id) do update set baud_rate = $2, com_port = $3, address = $4`

	if _, err := r.db.Exec(query, 1, data["baudRate"], data["comPort"], data["address"]); err != nil {
		r.log.Errorf("SettingsRepo.SaveSPMKSettings: can't save SPMK settings: %v", err)
	}

	return nil
}

func (r SettingsRepo) RestoreSPMKSettings() (map[string]interface{}, error) {
	query := `select baud_rate, com_port, address from settings where id = $1`

	var baudRate, comPort, address sql.NullString
	if err := r.db.QueryRow(query, 1).Scan(&baudRate, &comPort, &address); err != nil {
		r.log.Errorf("SettingsRepo.SaveSPMKSettings: can't save SPMK settings: %v", err)
	}

	return map[string]interface{}{
		"baudRate": baudRate.String,
		"comPort":  comPort.String,
		"address":  address.String,
	}, nil
}

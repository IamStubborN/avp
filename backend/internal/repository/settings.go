package repository

import (
	"database/sql"

	"github.com/wailsapp/wails/lib/logger"

	"avp/backend/internal/domain"
)

const (
	TypeSPMK700 = "SPMK-700"
)

type (
	SettingsRepository struct {
		db  *sql.DB
		log *logger.CustomLogger
	}
)

func NewSettingsRepository(db *sql.DB) *SettingsRepository {
	return &SettingsRepository{
		db:  db,
		log: logger.NewCustomLogger("SettingsRepository"),
	}
}

func (r SettingsRepository) SaveSPMKSettings(address byte, port string, baud int) error {
	query := `insert into settings(type, baud_rate, com_port, address) values ($1, $2, $3, $4)
				on conflict (type) do update set baud_rate = $2, com_port = $3, address = $4`

	if _, err := r.db.Exec(query, TypeSPMK700, baud, port, address); err != nil {
		return err
	}

	return nil
}

func (r SettingsRepository) RestoreSPMKSettings() (*domain.SettingsSPMK, error) {
	query := `select baud_rate, com_port, address from settings where type = $1`

	var baudRate, address sql.NullInt64
	var port sql.NullString
	if err := r.db.QueryRow(query, TypeSPMK700).Scan(&baudRate, &port, &address); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}

		r.log.Errorf("SettingsRepository.SaveSPMKSettings: can't save SPMK settings: %v", err)
		return nil, err
	}

	return &domain.SettingsSPMK{
		Address:  byte(address.Int64),
		Port:     port.String,
		BaudRate: int(baudRate.Int64),
	}, nil
}

package repository

import (
	"database/sql"

	"avp/backend/internal/domain"
)

const (
	TypeSPMK700 = "SPMK-700"
	TypeVPG117  = "ВПЖ-117-5"
)

type (
	Settings struct {
		db *sql.DB
	}
)

func NewSettingsRepository(db *sql.DB) *Settings {
	return &Settings{
		db: db,
	}
}

func (r Settings) SaveSettings(address byte, port string, baud int, typ string) error {
	query := `insert into settings(type, baud_rate, com_port, address) values ($1, $2, $3, $4)
				on conflict (type) do update set baud_rate = $2, com_port = $3, address = $4`

	if _, err := r.db.Exec(query, typ, baud, port, address); err != nil {
		return err
	}

	return nil
}

func (r Settings) RestoreSettings(typ string) (*domain.Settings, error) {
	query := `select baud_rate, com_port, address from settings where type = $1`

	var baudRate, address sql.NullInt64
	var port sql.NullString
	if err := r.db.QueryRow(query, typ).Scan(&baudRate, &port, &address); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}

		return nil, err
	}

	return &domain.Settings{
		Address:  byte(address.Int64),
		Port:     port.String,
		BaudRate: int(baudRate.Int64),
	}, nil
}

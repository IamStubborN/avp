package repository

import (
	"database/sql"

	"github.com/pkg/errors"
	"go.bug.st/serial"

	"avp/backend/internal/domain"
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

func (s Settings) SaveSettings(address byte, port string, baud int, typ, paper string) error {
	query := `insert into settings(type, baud_rate, com_port, address) values ($1, $2, $3, $4)
				on conflict (type) do update set baud_rate = $2, com_port = $3, address = $4, paper = $5`

	if _, err := s.db.Exec(query, typ, baud, port, address, paper); err != nil {
		return err
	}

	return nil
}

func (s Settings) RestoreSettings(typ string) (*domain.Settings, error) {
	query := `select baud_rate, com_port, address, paper from settings where type = $1`

	var baudRate, address sql.NullInt64
	var port, paper sql.NullString
	if err := s.db.QueryRow(query, typ).Scan(&baudRate, &port, &address, &paper); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}

		return nil, err
	}

	return &domain.Settings{
		Address:  byte(address.Int64),
		Port:     port.String,
		Paper:    paper.String,
		BaudRate: int(baudRate.Int64),
	}, nil
}

func (s Settings) GetAvailablePorts() ([]string, error) {
	ports, err := serial.GetPortsList()
	if err != nil {
		return nil, errors.Errorf("Settings.GetAvailablePorts: %v", err)
	}

	return ports, nil
}

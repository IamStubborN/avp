package repository

import (
	"database/sql"
	"os"

	"github.com/pkg/errors"
)

type (
	Security struct {
		db *sql.DB
	}
)

func NewSecurityRepository(db *sql.DB) *Security {
	return &Security{
		db: db,
	}
}

func (s Security) Check(id, mode string) error {
	if len(os.Args) == 2 && os.Args[1] == mode {
		existID, err := s.ByID(1)
		if err != nil {
			return errors.Errorf("failed to get machine id: %v", err)
		}

		if existID == "" {
			if err := s.Store(id); err != nil {
				return errors.Errorf("failed to store machine id: %v", err)
			}
		}
	}

	existID, err := s.ByID(1)
	if err != nil {
		return errors.Errorf("failed to get machine id: %v", err)
	}

	if existID == "" {
		return errors.Errorf("empty machine id")
	}

	if existID != id {
		return errors.Errorf("wrong machine id")
	}

	return nil
}

func (s Security) ByID(id int) (string, error) {
	query := `SELECT machine FROM machines WHERE id=?`

	var machine string
	if err := s.db.QueryRow(query, id).Scan(&machine); err != nil {
		if err == sql.ErrNoRows {
			return "", nil
		}

		return "", err
	}

	return machine, nil
}

func (s Security) Store(machine string) error {
	query := `INSERT INTO machines(machine) VALUES (?)`

	res, err := s.db.Exec(query, machine)
	if err != nil {
		return errors.WithMessage(err, "failed to exec query")
	}

	n, err := res.RowsAffected()
	if err != nil {
		return errors.WithMessage(err, "failed to get rows affected")
	}

	if n == 0 {
		return errors.New("no rows inserted")
	}

	return nil
}

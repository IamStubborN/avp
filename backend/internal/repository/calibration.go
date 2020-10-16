package repository

import (
	"context"
	"database/sql"

	"avp/backend/internal/domain"
)

type (
	Calibration struct {
		db *sql.DB
	}
)

func NewCalibrationRepository(db *sql.DB) *Calibration {
	return &Calibration{
		db: db,
	}
}

func (c Calibration) Save(ctx context.Context, calibration domain.Calibration) error {
	tx, err := c.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	queryProtocols := `insert into protocols (name, number, position, owner, accuracy, "limit", unit, points, date, result, 
                  		     result_id, humidity, pressure, temperature, comment, operator) 
                       		 values (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`

	queryPoints := `insert into results (pressures, uppers, downs, variations, errors, allowables, results) 
						values (?,?,?,?,?,?,?)`

	for _, device := range calibration.Devices {
		res, err := tx.ExecContext(
			ctx,
			queryPoints,
			device.PackPressures(),
			device.PackUppers(),
			device.PackDowns(),
			device.PackValidationErrors(),
			device.PackResultErrors(),
			device.PackAllowableErrors(),
			device.PackResults(),
		)
		if err != nil {
			return err
		}

		id, err := res.LastInsertId()
		if err != nil {
			return err
		}

		if _, err := tx.ExecContext(
			ctx,
			queryProtocols,
			device.Name,
			device.Number,
			device.Position,
			device.Owner,
			device.Accuracy,
			device.Limit,
			device.Unit,
			device.Points,
			calibration.Date,
			device.GetOverallResultString(),
			id,
			calibration.Humidity,
			calibration.Pressure,
			calibration.Temperature,
			toNullString(device.Comment),
			calibration.Operator,
		); err != nil {
			return err
		}
	}

	return tx.Commit()
}

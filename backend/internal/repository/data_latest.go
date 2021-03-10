package repository

import (
	"context"
	"database/sql"

	"avp/backend/internal/domain"
)

func (d Data) SaveLatest(ctx context.Context, data domain.LatestData) error {
	query := `insert into latest (reference_number, reference_limit, operator, temperature, pressure, humidity, type, reference_unit) 
					values ($1, $2, $3, $4, $5, $6, $7, $8) on conflict (type) do update set 
					reference_number = $1, reference_limit = $2, operator = $3, 
					temperature = $4, pressure = $5, humidity = $6, type = $7, reference_unit = $8`

	_, err := d.db.ExecContext(
		ctx,
		query,
		data.ReferenceNumber,
		data.ReferenceLimit,
		data.Operator,
		data.Temperature,
		data.Pressure,
		data.Humidity,
		data.Type,
		data.ReferenceUnit,
	)
	if err != nil {
		return err
	}

	return nil
}

func (d Data) GetLatest(ctx context.Context, typ string) (*domain.LatestData, error) {
	query := `select reference_number, reference_limit, reference_unit, operator, temperature, pressure, humidity, type from latest where type = $1`

	var data domain.LatestData
	if err := d.db.QueryRowContext(ctx, query, typ).Scan(
		&data.ReferenceNumber,
		&data.ReferenceLimit,
		&data.ReferenceUnit,
		&data.Operator,
		&data.Temperature,
		&data.Pressure,
		&data.Humidity,
		&data.Type,
	); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}

		return nil, err
	}

	return &data, nil
}

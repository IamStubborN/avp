package repository

import (
	"context"

	"avp/backend/internal/domain"
)

func (d Data) SaveSPMKLatest(ctx context.Context, data domain.LatestSMPKData) error {
	query := `insert into latest (reference_number, reference_limit, operator, temperature, pressure, humidity, type, reference_unit, id) 
					values ($1, $2, $3, $4, $5, $6, $7, $8, $9) on conflict (id) do update set 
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
		domain.TypeSPMK700,
		data.ReferenceUnit,
		1,
	)
	if err != nil {
		return err
	}

	return nil
}

func (d Data) GetSPMKLatest(ctx context.Context) (domain.LatestSMPKData, error) {
	query := `select reference_number, reference_limit, reference_unit, operator, temperature, pressure, humidity from latest where id = $1`

	var data domain.LatestSMPKData
	if err := d.db.QueryRowContext(ctx, query, 1).Scan(
		&data.ReferenceNumber,
		&data.ReferenceLimit,
		&data.ReferenceUnit,
		&data.Operator,
		&data.Temperature,
		&data.Pressure,
		&data.Humidity,
	); err != nil {
		return domain.LatestSMPKData{}, err
	}

	return data, nil
}

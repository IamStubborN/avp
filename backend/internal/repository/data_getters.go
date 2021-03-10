package repository

import (
	"context"
	"database/sql"

	"avp/backend/internal/domain"
)

type (
	Data struct {
		db *sql.DB
	}
)

func NewDataRepository(db *sql.DB) *Data {
	return &Data{
		db: db,
	}
}

func (d Data) GetAccuracies(ctx context.Context) ([]domain.Accuracy, error) {
	query := `select id, name from accuracies order by name`

	rows, err := d.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	accuracies := make([]domain.Accuracy, 0)

	for rows.Next() {
		var accuracy domain.Accuracy
		if err := rows.Scan(&accuracy.ID, &accuracy.Name); err != nil {
			return nil, err
		}

		accuracies = append(accuracies, accuracy)
	}

	return accuracies, nil
}

func (d Data) GetLimits(ctx context.Context) ([]domain.Limit, error) {
	query := `select id, name from limits order by cast(substr(name,1,1) as integer), cast(substr(name,3) as double)`

	rows, err := d.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	limits := make([]domain.Limit, 0)

	for rows.Next() {
		var limit domain.Limit
		if err := rows.Scan(&limit.ID, &limit.Name); err != nil {
			return nil, err
		}

		limits = append(limits, limit)
	}

	return limits, nil
}

func (d Data) GetOwners(ctx context.Context) ([]domain.Owner, error) {
	query := `select id, name from owners order by name`

	rows, err := d.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	owners := make([]domain.Owner, 0)

	for rows.Next() {
		var owner domain.Owner
		if err := rows.Scan(&owner.ID, &owner.Name); err != nil {
			return nil, err
		}

		owners = append(owners, owner)
	}

	return owners, nil
}

func (d Data) GetDevices(ctx context.Context) ([]domain.Device, error) {
	query := `select id, name, type from devices order by name`

	rows, err := d.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	devices := make([]domain.Device, 0)

	for rows.Next() {
		var device domain.Device
		if err := rows.Scan(&device.ID, &device.Name, &device.Type); err != nil {
			return nil, err
		}

		devices = append(devices, device)
	}

	return devices, nil
}

func (d Data) GetOperators(ctx context.Context) ([]domain.Operator, error) {
	query := `select id, name, mark from operators order by name`

	rows, err := d.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	operators := make([]domain.Operator, 0)

	for rows.Next() {
		var o domain.Operator
		if err := rows.Scan(&o.ID, &o.Name, &o.Mark); err != nil {
			return nil, err
		}

		operators = append(operators, o)
	}

	return operators, nil
}

func (d Data) GetOperatorByMark(ctx context.Context, mark string) (*domain.Operator, error) {
	query := `select id, name, mark from operators where mark = ? order by name`

	var operator domain.Operator
	if err := d.db.QueryRowContext(ctx, query, mark).Scan(&operator.ID, &operator.Name, &operator.Mark); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}

		return nil, err
	}

	return &operator, nil
}

func (d Data) GetOperatorByName(ctx context.Context, name string) (*domain.Operator, error) {
	query := `select id, name, mark from operators where name = ? order by name`

	var operator domain.Operator
	if err := d.db.QueryRowContext(ctx, query, name).Scan(&operator.ID, &operator.Name, &operator.Mark); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}

		return nil, err
	}

	return &operator, nil
}

func (d Data) GetReferences(ctx context.Context) ([]domain.Reference, error) {
	query := `select id, number, name, "limit", unit, accuracy, type from "references" order by name`

	rows, err := d.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	references := make([]domain.Reference, 0)

	for rows.Next() {
		var reference domain.Reference
		if err := rows.Scan(
			&reference.ID,
			&reference.Number,
			&reference.Name,
			&reference.Limit,
			&reference.Unit,
			&reference.Accuracy,
			&reference.Type,
		); err != nil {
			return nil, err
		}

		references = append(references, reference)
	}

	return references, nil
}

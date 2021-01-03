package repository

import (
	"context"

	"avp/backend/internal/domain"
)

func (d Data) InsertAccuracy(ctx context.Context, accuracy domain.Accuracy) error {
	query := `insert into accuracies (name) values (?)`

	_, err := d.db.ExecContext(ctx, query, accuracy.Name)
	if err != nil {
		return err
	}

	return nil
}

func (d Data) InsertDevice(ctx context.Context, device domain.Device) error {
	query := `insert into devices (name, type) values (?,?)`

	_, err := d.db.ExecContext(ctx, query, device.Name, device.Type)
	if err != nil {
		return err
	}

	return nil
}

func (d Data) InsertLimit(ctx context.Context, limit domain.Limit) error {
	query := `insert into limits (name) values (?)`

	_, err := d.db.ExecContext(ctx, query, limit.Name)
	if err != nil {
		return err
	}

	return nil
}

func (d Data) InsertOperator(ctx context.Context, operator domain.Operator) error {
	query := `insert into operators (name, mark) values (?,?)`

	_, err := d.db.ExecContext(ctx, query, operator.Name, operator.Mark)
	if err != nil {
		return err
	}

	return nil
}

func (d Data) InsertOwner(ctx context.Context, owner domain.Owner) error {
	query := `insert into owners (name) values (?)`

	_, err := d.db.ExecContext(ctx, query, owner.Name)
	if err != nil {
		return err
	}

	return nil
}

func (d Data) InsertReference(ctx context.Context, reference domain.Reference) error {
	query := `insert into "references" (number, name, "limit", unit, accuracy, type) VALUES (?, ?, ?, ?, ?, ?)`

	_, err := d.db.ExecContext(
		ctx,
		query,
		reference.Number,
		reference.Name,
		reference.Limit,
		reference.Unit,
		reference.Accuracy,
		reference.Type,
	)
	if err != nil {
		return err
	}

	return nil
}

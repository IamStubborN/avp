package repository

import (
	"context"

	"avp/backend/internal/domain"
)

func (d Data) UpdateAccuracy(ctx context.Context, accuracy domain.Accuracy) error {
	query := `update accuracies set name = ? where id = ?`

	_, err := d.db.ExecContext(ctx, query, accuracy.Name, accuracy.ID)
	if err != nil {
		return err
	}

	return nil
}

func (d Data) UpdateDevice(ctx context.Context, device domain.Device) error {
	query := `update devices set name = ? where id = ?`

	_, err := d.db.ExecContext(ctx, query, device.Name, device.ID)
	if err != nil {
		return err
	}

	return nil
}

func (d Data) UpdateLimit(ctx context.Context, limit domain.Limit) error {
	query := `update limits set name = ? where id = ?`

	_, err := d.db.ExecContext(ctx, query, limit.Name, limit.ID)
	if err != nil {
		return err
	}

	return nil
}

func (d Data) UpdateOperator(ctx context.Context, operator domain.Operator) error {
	query := `update operators set name = ?, mark = ? where id = ?`

	_, err := d.db.ExecContext(ctx, query, operator.Name, operator.Mark, operator.ID)
	if err != nil {
		return err
	}

	return nil
}

func (d Data) UpdateOwner(ctx context.Context, owner domain.Owner) error {
	query := `update owners set name = ? where id = ?`

	_, err := d.db.ExecContext(ctx, query, owner.Name, owner.ID)
	if err != nil {
		return err
	}

	return nil
}

func (d Data) UpdateReference(ctx context.Context, reference domain.Reference) error {
	query := `update "references" set name = ?, "limit" = ?, unit = ?, accuracy = ?, type = ?, number = ? where id = ?`

	_, err := d.db.ExecContext(
		ctx,
		query,
		reference.Name,
		reference.Limit,
		reference.Unit,
		reference.Accuracy,
		reference.Type,
		reference.Number,
		reference.ID,
	)
	if err != nil {
		return err
	}

	return nil
}

package repository

import (
	"context"

	"avp/backend/internal/domain"
)

func (d Data) DeleteAccuracy(ctx context.Context, accuracy domain.Accuracy) error {
	query := `delete from accuracies where id = ?`

	_, err := d.db.ExecContext(ctx, query, accuracy.ID)
	if err != nil {
		return err
	}

	return nil
}

func (d Data) DeleteDevice(ctx context.Context, device domain.Device) error {
	query := `delete from devices where id = ?`

	_, err := d.db.ExecContext(ctx, query, device.ID)
	if err != nil {
		return err
	}

	return nil
}

func (d Data) DeleteLimit(ctx context.Context, limit domain.Limit) error {
	query := `delete from limits where id = ?`

	_, err := d.db.ExecContext(ctx, query, limit.ID)
	if err != nil {
		return err
	}

	return nil
}

func (d Data) DeleteOperator(ctx context.Context, operator domain.Operator) error {
	query := `delete from operators where id = ?`

	_, err := d.db.ExecContext(ctx, query, operator.ID)
	if err != nil {
		return err
	}

	return nil
}

func (d Data) DeleteOwner(ctx context.Context, owner domain.Owner) error {
	query := `delete from owners where id = ?`

	_, err := d.db.ExecContext(ctx, query, owner.ID)
	if err != nil {
		return err
	}

	return nil
}

func (d Data) DeleteReference(ctx context.Context, reference domain.Reference) error {
	query := `delete from "references" where id = ?`

	_, err := d.db.ExecContext(ctx, query, reference.ID)
	if err != nil {
		return err
	}

	return nil
}

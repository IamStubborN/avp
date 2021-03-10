package repository

import (
	"context"
	"database/sql"
	"strconv"
	"strings"
	"time"

	"avp/backend/internal/domain"
)

type (
	Protocols struct {
		db *sql.DB
	}
)

func NewProtocolsRepository(db *sql.DB) *Protocols {
	return &Protocols{
		db: db,
	}
}

func (p Protocols) Save(ctx context.Context, protocol domain.Protocol) ([]int64, error) {
	tx, err := p.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	queryProtocols := `insert into protocols (name, number, position, owner, accuracy, "limit", unit, points, date, next_calibration, result, 
                  		     result_id, humidity, pressure, temperature, comment, operator, reference, mark, type, output) 
                       		 values (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`

	queryPoints := `insert into results (pressures, uppers, downs, variations, errors, allowables, results) 
						values (?,?,?,?,?,?,?)`

	var ids []int64
	for _, device := range protocol.Devices {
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
			return nil, err
		}

		id, err := res.LastInsertId()
		if err != nil {
			return nil, err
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
			protocol.Date,
			device.NextCalibration,
			device.GetOverallResultString(),
			id,
			protocol.Humidity,
			protocol.Pressure,
			protocol.Temperature,
			toNullString(device.Comment),
			protocol.Operator,
			protocol.Reference,
			protocol.Mark,
			protocol.Type,
			toNullString(device.Output),
		); err != nil {
			return nil, err
		}

		ids = append(ids, id)
	}

	return ids, tx.Commit()
}

func (p Protocols) Counts(ctx context.Context) (map[string]int, error) {
	query := `select count(*) as protocols,
       (select count() from (select number from protocols
        group by number
        having max(next_calibration) between date('now','start of month')
           and date('now','start of month','+1 month','-1 day'))) as expiration
		from protocols;`

	var count, exp int
	if err := p.db.QueryRowContext(ctx, query).Scan(&count, &exp); err != nil {
		return nil, err
	}

	return map[string]int{
		"count":            count,
		"expiration_count": exp,
	}, nil
}

func (p Protocols) Autocompletes(ctx context.Context, typ string) (map[string][]string, error) {
	query := `select distinct number, position from protocols where type = ?`

	rows, err := p.db.QueryContext(ctx, query, typ)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	numbers := make([]string, 0)
	positions := make([]string, 0)

	for rows.Next() {
		var number, position string
		if err := rows.Scan(&number, &position); err != nil {
			return nil, err
		}

		numbers = append(numbers, number)
		positions = append(positions, position)
	}

	return map[string][]string{
		"numbers":   numbers,
		"positions": positions,
	}, nil
}

func (p Protocols) ByID(ctx context.Context, id int64) (*domain.Protocol, error) {
	query := `select protocols.id, name, number, position, owner, accuracy, "limit", unit, points, date, next_calibration, result, humidity, pressure, 
						temperature, comment, operator, reference, mark, type, output, pressures, uppers, downs, variations, errors, 
						allowables, results from protocols
			inner join results r on protocols.result_id = r.id where protocols.id = ?`

	var protocol domain.Protocol
	var di domain.DeviceInfo

	var pressures, uppers, downs, variations, errors, allowables, results string
	var result, date string
	var comment, output, nextCalibration sql.NullString

	err := p.db.QueryRowContext(ctx, query, id).Scan(
		&protocol.ID,
		&di.Name,
		&di.Number,
		&di.Position,
		&di.Owner,
		&di.Accuracy,
		&di.Limit,
		&di.Unit,
		&di.Points,
		&date,
		&nextCalibration,
		&result,
		&protocol.Humidity,
		&protocol.Pressure,
		&protocol.Temperature,
		&comment,
		&protocol.Operator,
		&protocol.Reference,
		&protocol.Mark,
		&protocol.Type,
		&output,
		&pressures,
		&uppers,
		&downs,
		&variations,
		&errors,
		&allowables,
		&results,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}

		return nil, err
	}

	protocol.Date, err = time.Parse("2006-01-02 15:04:05-07:00", date)
	if err != nil {
		return nil, err
	}

	if nextCalibration.Valid {
		t, err := time.Parse("2006-01-02 15:04:05-07:00", nextCalibration.String)
		if err != nil {
			return nil, err
		}

		di.NextCalibration = &t
	}

	di.Result, err = strconv.ParseBool(result)
	if err != nil {
		return nil, err
	}

	if err := di.Fill(pressures, uppers, downs, variations, errors, allowables, results); err != nil {
		return nil, err
	}

	if comment.Valid {
		di.Comment = comment.String
	}

	if output.Valid {
		di.Output = output.String
	}

	protocol.Devices = append(protocol.Devices, di)

	return &protocol, nil
}

func (p Protocols) ByIDs(ctx context.Context, ids ...int64) ([]domain.Protocol, error) {
	query := `select protocols.id, name, number, position, owner, accuracy, "limit", unit, 
       					points, date, next_calibration, result, humidity, pressure, 
						temperature, comment, operator, reference, mark, type, output, pressures, uppers, downs, variations, errors, 
						allowables, results from protocols
			inner join results r on protocols.result_id = r.id`

	args := make([]interface{}, 0, len(ids))
	for _, id := range ids {
		args = append(args, id)
	}

	if len(ids) == 1 {
		query += ` where protocols.id = ?`
	} else {
		query += ` where protocols.id in (`
		placeholder := strings.Repeat("?,", len(ids))
		query += placeholder[:len(placeholder)-1] + ")"
	}

	rows, err := p.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var protocols []domain.Protocol
	for rows.Next() {
		var protocol domain.Protocol
		var di domain.DeviceInfo

		var pressures, uppers, downs, variations, errors, allowables, results string
		var result, date string
		var comment, output, nextCalibration sql.NullString

		if err := rows.Scan(
			&protocol.ID,
			&di.Name,
			&di.Number,
			&di.Position,
			&di.Owner,
			&di.Accuracy,
			&di.Limit,
			&di.Unit,
			&di.Points,
			&date,
			&nextCalibration,
			&result,
			&protocol.Humidity,
			&protocol.Pressure,
			&protocol.Temperature,
			&comment,
			&protocol.Operator,
			&protocol.Reference,
			&protocol.Mark,
			&protocol.Type,
			&output,
			&pressures,
			&uppers,
			&downs,
			&variations,
			&errors,
			&allowables,
			&results,
		); err != nil {
			return nil, err
		}

		protocol.Date, err = time.Parse("2006-01-02 15:04:05-07:00", date)
		if err != nil {
			return nil, err
		}

		if nextCalibration.Valid {
			t, err := time.Parse("2006-01-02 15:04:05-07:00", nextCalibration.String)
			if err != nil {
				return nil, err
			}

			di.NextCalibration = &t
		}

		di.Result, err = strconv.ParseBool(result)
		if err != nil {
			return nil, err
		}

		if err := di.Fill(pressures, uppers, downs, variations, errors, allowables, results); err != nil {
			return nil, err
		}

		if comment.Valid {
			di.Comment = comment.String
		}

		if output.Valid {
			di.Output = output.String
		}

		protocol.Devices = append(protocol.Devices, di)
		protocols = append(protocols, protocol)
	}

	return protocols, nil
}

func (p Protocols) ByNumberAndType(ctx context.Context, number, typ string) (*domain.Protocol, error) {
	query := `select protocols.id, name, number, position, owner, accuracy, "limit", unit, points, date, next_calibration, result, humidity, pressure, 
						temperature, comment, operator, reference, mark, type, output, pressures, uppers, downs, variations, errors, 
						allowables, results from protocols
			inner join results r on protocols.result_id = r.id where protocols.number = ? and protocols.type = ? order by date desc limit 1`

	var protocol domain.Protocol
	var di domain.DeviceInfo

	var pressures, uppers, downs, variations, errors, allowables, results string
	var result, date string
	var comment, output, nextCalibration sql.NullString

	err := p.db.QueryRowContext(ctx, query, number, typ).Scan(
		&protocol.ID,
		&di.Name,
		&di.Number,
		&di.Position,
		&di.Owner,
		&di.Accuracy,
		&di.Limit,
		&di.Unit,
		&di.Points,
		&date,
		&nextCalibration,
		&result,
		&protocol.Humidity,
		&protocol.Pressure,
		&protocol.Temperature,
		&comment,
		&protocol.Operator,
		&protocol.Reference,
		&protocol.Mark,
		&protocol.Type,
		&output,
		&pressures,
		&uppers,
		&downs,
		&variations,
		&errors,
		&allowables,
		&results,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}

		return nil, err
	}

	protocol.Date, err = time.Parse("2006-01-02 15:04:05-07:00", date)
	if err != nil {
		return nil, err
	}

	if nextCalibration.Valid {
		t, err := time.Parse("2006-01-02 15:04:05-07:00", nextCalibration.String)
		if err != nil {
			return nil, err
		}

		di.NextCalibration = &t
	}

	di.Result, err = strconv.ParseBool(result)
	if err != nil {
		return nil, err
	}

	if err := di.Fill(pressures, uppers, downs, variations, errors, allowables, results); err != nil {
		return nil, err
	}

	if comment.Valid {
		di.Comment = comment.String
	}

	if output.Valid {
		di.Output = output.String
	}

	protocol.Devices = append(protocol.Devices, di)

	return &protocol, nil
}

func (p Protocols) GetAll(ctx context.Context, filter domain.Filter) ([]domain.Protocol, int, error) {
	query := `select protocols.id, name, number, position, owner, accuracy, "limit", unit, points, date, next_calibration, result, humidity, pressure, 
						temperature, comment, operator, reference, mark, type, output, pressures, uppers, downs, variations, errors, 
						allowables, results from protocols
			inner join results r on protocols.result_id = r.id`

	query, args := filter.Build(query)

	var count int
	if !filter.IsEmpty() {
		countQuery := `select count() over() from protocols`
		countQuery, args = filter.Build(countQuery)
		if err := p.db.QueryRowContext(ctx, countQuery, args...).Scan(&count); err != nil {
			if err == sql.ErrNoRows {
				return nil, 0, nil
			}

			return nil, 0, err
		}
	}

	rows, err := p.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var protocols []domain.Protocol
	for rows.Next() {
		var protocol domain.Protocol
		var di domain.DeviceInfo

		var pressures, uppers, downs, variations, errors, allowables, results string
		var result, date string
		var comment, output, nextCalibration sql.NullString

		if err := rows.Scan(
			&protocol.ID,
			&di.Name,
			&di.Number,
			&di.Position,
			&di.Owner,
			&di.Accuracy,
			&di.Limit,
			&di.Unit,
			&di.Points,
			&date,
			&nextCalibration,
			&result,
			&protocol.Humidity,
			&protocol.Pressure,
			&protocol.Temperature,
			&comment,
			&protocol.Operator,
			&protocol.Reference,
			&protocol.Mark,
			&protocol.Type,
			&output,
			&pressures,
			&uppers,
			&downs,
			&variations,
			&errors,
			&allowables,
			&results,
		); err != nil {
			return nil, 0, err
		}

		protocol.Date, err = time.Parse("2006-01-02 15:04:05-07:00", date)
		if err != nil {
			return nil, 0, err
		}

		if nextCalibration.Valid {
			t, err := time.Parse("2006-01-02 15:04:05-07:00", nextCalibration.String)
			if err != nil {
				return nil, 0, err
			}

			di.NextCalibration = &t
		}

		di.Result, err = strconv.ParseBool(result)
		if err != nil {
			return nil, 0, err
		}

		if err := di.Fill(pressures, uppers, downs, variations, errors, allowables, results); err != nil {
			return nil, 0, err
		}

		if comment.Valid {
			di.Comment = comment.String
		}

		if output.Valid {
			di.Output = output.String
		}

		protocol.Devices = append(protocol.Devices, di)

		protocols = append(protocols, protocol)
	}

	return protocols, count, nil
}

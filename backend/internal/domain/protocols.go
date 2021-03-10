package domain

import (
	"strconv"
	"strings"
	"time"
)

type (
	Filter struct {
		Dates                []string `json:"dates"`
		NextCalibrationDates []string `json:"next_cal_dates"`
		Numbers              []string `json:"numbers"`
		Positions            []string `json:"positions"`
		Owners               []string `json:"owners"`
		Page                 int      `json:"page" validation:"required"`
		Limit                int      `json:"limit" validation:"required"`
	}

	Protocol struct {
		ID          int64        `json:"id"`
		Operator    string       `json:"operator" validation:"required"`
		Mark        string       `json:"mark" validation:"required"`
		Humidity    string       `json:"humidity" validation:"required"`
		Pressure    string       `json:"pressure" validation:"required"`
		Temperature string       `json:"temperature" validation:"required"`
		Reference   string       `json:"reference" validation:"required"`
		Date        time.Time    `json:"date" validation:"required"`
		Type        string       `json:"type" validation:"required"`
		Devices     []DeviceInfo `json:"devices" validation:"required"`
	}

	DeviceInfo struct {
		Number            string             `json:"number" validation:"required"`
		Name              string             `json:"name" validation:"required"`
		Position          string             `json:"position" validation:"required"`
		Owner             string             `json:"owner" validation:"required"`
		Accuracy          string             `json:"accuracy" validation:"required"`
		Comment           string             `json:"comment" validation:"required"`
		Limit             string             `json:"limit" validation:"required"`
		Output            string             `json:"output,omitempty"`
		Unit              string             `json:"unit" validation:"required"`
		Points            int                `json:"points" validation:"required"`
		NextCalibration   *time.Time         `json:"next_calibration,omitempty" validation:"required"`
		Result            bool               `json:"result"` // only for retrieving
		CalibrationPoints []CalibrationPoint `json:"calibration" validation:"required"`
	}

	CalibrationPoint struct {
		Point          int    `json:"point" validation:"required"`
		Pressure       string `json:"pressure" validation:"required"`
		Upper          string `json:"upper" validation:"required"`
		Down           string `json:"down" validation:"required"`
		VariationError string `json:"variation_error" validation:"required"`
		ResultError    string `json:"result_error" validation:"required"`
		AllowableError string `json:"allowable_error" validation:"required"`
		Result         bool   `json:"result" validation:"required"`
	}
)

func (p *Protocol) FillOperatorMark(operators ...Operator) {
	for _, operator := range operators {
		if operator.Name == p.Operator {
			p.Mark = operator.Mark
		}
	}
}

func (f Filter) IsEmpty() bool {
	return len(f.Numbers) == 0 && len(f.Positions) == 0 && len(f.Owners) == 0 && len(f.Dates) == 0 && len(f.NextCalibrationDates) == 0
}

func (f Filter) Build(query string) (string, []interface{}) {
	var args []interface{}

	var count uint8

	if len(f.Numbers) != 0 {
		count++
	}

	if len(f.Positions) != 0 {
		count++
	}

	if len(f.Owners) != 0 {
		count++
	}

	if len(f.Dates) != 0 {
		count++
	}

	if len(f.NextCalibrationDates) != 0 {
		count++
	}

	if count >= 1 {
		query += " where"
	}

	if len(f.Numbers) != 0 {
		count--

		placeholder := strings.Repeat("?,", len(f.Numbers))

		query += " number in(" + placeholder[:len(placeholder)-1] + ")"
		if count > 0 {
			query += " and"
		}

		for _, v := range f.Numbers {
			args = append(args, v)
		}
	}

	if len(f.Positions) != 0 {
		count--

		placeholder := strings.Repeat("?,", len(f.Positions))

		query += " position in(" + placeholder[:len(placeholder)-1] + ")"
		if count > 0 {
			query += " and"
		}

		for _, v := range f.Positions {
			args = append(args, v)
		}
	}

	if len(f.Owners) != 0 {
		count--

		placeholder := strings.Repeat("?,", len(f.Owners))

		query += " owner in(" + placeholder[:len(placeholder)-1] + ")"
		if count > 0 {
			query += " and"
		}

		for _, v := range f.Owners {
			args = append(args, v)
		}
	}

	switch len(f.Dates) {
	case 1:
		query += " date between datetime(?, 'utc') and datetime(?, 'utc', '+1 day')"
		for _, v := range f.Dates {
			args = append(args, v, v)
		}
		count--

		if count > 0 {
			query += " and"
		}
	case 2:
		if f.Dates[0] == f.Dates[1] {
			query += " date between datetime(?, 'utc') and datetime(?, 'utc', '+1 day')"
			args = append(args, f.Dates[0], f.Dates[1])

			count--

			if count > 0 {
				query += " and"
			}
			break
		}

		query += " date between datetime(?, 'utc') and datetime(?, 'utc', '+1 day')"
		for _, v := range f.Dates {
			args = append(args, v)
		}

		count--

		if count > 0 {
			query += " and"
		}
	}

	switch len(f.NextCalibrationDates) {
	case 1:
		query += " next_calibration between datetime(?, 'utc') and datetime(?, 'utc', '+1 day')"
		for _, v := range f.NextCalibrationDates {
			args = append(args, v, v)
		}
		count--

		if count > 0 {
			query += " and"
		}
	case 2:
		if f.NextCalibrationDates[0] == f.NextCalibrationDates[1] {
			query += " next_calibration between datetime(?, 'utc') and datetime(?, 'utc', '+1 day')"
			args = append(args, f.NextCalibrationDates[0], f.NextCalibrationDates[1])
			count--

			if count > 0 {
				query += " and"
			}
			break
		}

		query += " next_calibration between datetime(?, 'utc') and datetime(?, 'utc', '+1 day')"
		for _, v := range f.NextCalibrationDates {
			args = append(args, v)
		}
		count--

		if count > 0 {
			query += " and"
		}
	}

	query += " order by date desc limit ?"
	args = append(args, f.Limit)

	if f.Page > 1 {
		query += " offset ?"
		args = append(args, (f.Page-1)*f.Limit)
	}

	return query, args
}

func (d *DeviceInfo) Fill(pressures, uppers, downs, variations, errors, allowables, results string) error {
	pressuresList := strings.Split(pressures, ",")
	uppersList := strings.Split(uppers, ",")
	downsList := strings.Split(downs, ",")
	variationsList := strings.Split(variations, ",")
	errorsList := strings.Split(errors, ",")
	allowablesList := strings.Split(allowables, ",")
	resultsList := strings.Split(results, ",")

	length := len(pressuresList)

	points := make([]CalibrationPoint, 0, length)
	for i := 0; i < length; i++ {

		result, err := strconv.ParseBool(resultsList[i])
		if err != nil {
			return err
		}

		points = append(points, CalibrationPoint{
			Point:          i + 1,
			Pressure:       pressuresList[i],
			Upper:          uppersList[i],
			Down:           downsList[i],
			VariationError: variationsList[i],
			ResultError:    errorsList[i],
			AllowableError: allowablesList[i],
			Result:         result,
		})
	}

	d.CalibrationPoints = points
	return nil
}

func (d DeviceInfo) GetOverallResult() bool {
	result := true

	for _, p := range d.CalibrationPoints {
		if !p.Result {
			result = false
		}
	}

	return result
}

func (d DeviceInfo) GetOverallResultString() string {
	result := true

	for _, p := range d.CalibrationPoints {
		if !p.Result {
			result = false
		}
	}

	return strconv.FormatBool(result)
}

func (d DeviceInfo) PackPressures() string {
	var data []string

	for _, p := range d.CalibrationPoints {
		data = append(data, p.Pressure)
	}

	return strings.Join(data, ",")
}

func (d DeviceInfo) PackUppers() string {
	var data []string

	for _, p := range d.CalibrationPoints {
		data = append(data, p.Upper)
	}

	return strings.Join(data, ",")
}

func (d DeviceInfo) PackDowns() string {
	var data []string

	for _, p := range d.CalibrationPoints {
		data = append(data, p.Down)
	}

	return strings.Join(data, ",")
}

func (d DeviceInfo) PackValidationErrors() string {
	var data []string

	for _, p := range d.CalibrationPoints {
		data = append(data, p.VariationError)
	}

	return strings.Join(data, ",")
}

func (d DeviceInfo) PackResultErrors() string {
	var data []string

	for _, p := range d.CalibrationPoints {
		data = append(data, p.ResultError)
	}

	return strings.Join(data, ",")
}

func (d DeviceInfo) PackAllowableErrors() string {
	var data []string

	for _, p := range d.CalibrationPoints {
		data = append(data, p.AllowableError)
	}

	return strings.Join(data, ",")
}

func (d DeviceInfo) PackResults() string {
	var data []string

	for _, p := range d.CalibrationPoints {
		data = append(data, strconv.FormatBool(p.Result))
	}

	return strings.Join(data, ",")
}

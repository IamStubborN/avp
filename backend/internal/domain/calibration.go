package domain

import (
	"strconv"
	"strings"
	"time"
)

type (
	Calibration struct {
		Operator    string       `json:"operator" validation:"required"`
		Humidity    string       `json:"humidity" validation:"required"`
		Pressure    string       `json:"pressure" validation:"required"`
		Temperature string       `json:"temperature" validation:"required"`
		Date        time.Time    `json:"date" validation:"required"`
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
		Unit              string             `json:"unit" validation:"required"`
		Points            int                `json:"points" validation:"required"`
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

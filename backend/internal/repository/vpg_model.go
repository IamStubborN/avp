package repository

import (
	"strconv"

	"avp/backend/internal/domain"
)

type (
	VPGResponse struct {
		Temperature int16 `validate:"required"`
		Humidity    int16 `validate:"required"`
		Pressure    int16 `validate:"required"`
		Frequency   int16 `validate:"required"`
		Voltage     int16 `validate:"required"`
	}
)

func (v VPGResponse) toResult() (domain.VPGResult, error) {
	temp := strconv.Itoa(int(v.Temperature))

	if len(temp) > 2 {
		temp = temp[0:2] + "." + temp[2:]
	}

	humidity := strconv.Itoa(int(v.Humidity))
	if len(humidity) > 2 {
		humidity = humidity[0:2] + "." + humidity[2:]
	}

	pressure := strconv.Itoa(int(v.Pressure))
	if len(pressure) > 3 {
		pressure = pressure[0:3] + "." + pressure[3:]
	}

	frequency := strconv.Itoa(int(v.Frequency))
	if len(frequency) > 2 {
		frequency = frequency[0:2] + "." + frequency[2:]
	}

	voltage := strconv.Itoa(int(v.Voltage))
	if len(voltage) > 3 {
		voltage = voltage[0:3] + "." + voltage[3:]
	}

	return domain.VPGResult{
		Temperature: temp,
		Humidity:    humidity,
		Pressure:    pressure,
		Frequency:   frequency,
		Voltage:     voltage,
	}, nil
}

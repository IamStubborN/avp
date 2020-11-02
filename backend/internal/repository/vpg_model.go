package repository

import (
	"strconv"

	"github.com/pkg/errors"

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
	temp = temp[0:2] + "." + temp[2:]
	tempValue, err := strconv.ParseFloat(temp, 64)
	if err != nil {
		return domain.VPGResult{}, errors.WithMessage(err, "failed to parse temperature")
	}

	humidity := strconv.Itoa(int(v.Humidity))
	humidity = humidity[0:2] + "." + humidity[2:]
	humidityValue, err := strconv.ParseFloat(humidity, 64)
	if err != nil {
		return domain.VPGResult{}, errors.WithMessage(err, "failed to parse humidity")
	}

	pressure := strconv.Itoa(int(v.Pressure))
	pressure = pressure[0:3] + "." + pressure[3:]
	pressureValue, err := strconv.ParseFloat(pressure, 64)
	if err != nil {
		return domain.VPGResult{}, errors.WithMessage(err, "failed to parse pressure")
	}

	frequency := strconv.Itoa(int(v.Frequency))
	frequency = frequency[0:2] + "." + frequency[2:]
	frequencyValue, err := strconv.ParseFloat(frequency, 64)
	if err != nil {
		return domain.VPGResult{}, errors.WithMessage(err, "failed to parse frequency")
	}

	voltage := strconv.Itoa(int(v.Voltage))
	voltage = voltage[0:3] + "." + voltage[3:]
	voltageValue, err := strconv.ParseFloat(voltage, 64)
	if err != nil {
		return domain.VPGResult{}, errors.WithMessage(err, "failed to parse voltage")
	}

	return domain.VPGResult{
		Temperature: tempValue,
		Humidity:    humidityValue,
		Pressure:    pressureValue,
		Frequency:   frequencyValue,
		Voltage:     voltageValue,
	}, nil
}

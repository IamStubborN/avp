package repository

import (
	"fmt"

	"avp/backend/internal/domain"
)

const (
	rongtaConnectRequest  = "SOUND 1,200\n~!T\n"
	rongtaConnectResponse = "RP500"
)

type (
	PrintProtocol struct {
		Year                string
		Mark                string
		CalibrationDate     string
		NextCalibrationDate string
		Name                string
		Number              string
		Operator            string
	}
)

func toPrintProtocols(protocols ...domain.Protocol) []PrintProtocol {
	prints := make([]PrintProtocol, 0, len(protocols))

	for _, p := range protocols {
		if !p.Devices[0].Result {
			continue
		}

		year := p.Date.Format("06")

		quarter := getQuarter(int(p.Date.Month()))

		printProtocol := PrintProtocol{
			Year:            fmt.Sprintf("%s %v %s", string(year[0]), quarter, string(year[1])),
			Mark:            p.Mark,
			CalibrationDate: p.Date.Format("02.01.06"),
			Name:            p.Devices[0].Name,
			Number:          p.Devices[0].Number,
			Operator:        p.Operator,
		}

		if p.Devices[0].NextCalibration != nil {
			printProtocol.NextCalibrationDate = p.Devices[0].NextCalibration.Format("02.01.06")
		}

		prints = append(prints, printProtocol)

	}

	return prints
}

func getQuarter(month int) string {
	remainder := month % 3
	quarter := month / 3

	if remainder != 0 {
		quarter++
	}

	switch quarter {
	case 1:
		return "I"
	case 2:
		return "II"
	case 3:
		return "III"
	case 4:
		return "IV"
	}

	return ""
}

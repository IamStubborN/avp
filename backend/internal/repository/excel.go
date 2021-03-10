package repository

import (
	"io"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/360EntSecGroup-Skylar/excelize/v2"

	"avp/backend/internal/domain"
)

type (
	Excel struct {
		opener   *Opener
		template io.ReadSeeker
	}
)

func NewExcelRepository(opener *Opener, template io.ReadSeeker) *Excel {
	return &Excel{
		opener:   opener,
		template: template,
	}
}

func (e Excel) FullProtocol(protocol *domain.Protocol) error {
	defer e.template.Seek(0, 0)
	xlsx, err := excelize.OpenReader(e.template)
	if err != nil {
		return err
	}

	for i := 3; i < 9; i++ {
		if i != protocol.Devices[0].Points {
			xlsx.DeleteSheet(strconv.Itoa(i))
		}
	}

	xlsx.SetActiveSheet(1)
	delete(xlsx.XLSX, "xl/calcChain.xml")

	sheet := strconv.Itoa(protocol.Devices[0].Points)

	if err = xlsx.SetCellStr(sheet, "C8", protocol.Date.In(time.Local).Format("02-01-2006 15:04")); err != nil {
		return err
	}
	if err := xlsx.SetCellStr(sheet, "C9", protocol.Devices[0].Name); err != nil {
		return err
	}
	if err := xlsx.SetCellStr(sheet, "C10", protocol.Devices[0].Number); err != nil {
		return err
	}
	if err := xlsx.SetCellStr(sheet, "C11", protocol.Devices[0].Position); err != nil {
		return err
	}
	if err := xlsx.SetCellStr(sheet, "C12", protocol.Devices[0].Owner); err != nil {
		return err
	}
	if err := xlsx.SetCellStr(sheet, "C13", protocol.Devices[0].Accuracy); err != nil {
		return err
	}
	if err := xlsx.SetCellStr(sheet, "C14", protocol.Devices[0].Limit+" "+protocol.Devices[0].Unit); err != nil {
		return err
	}

	if protocol.Devices[0].Output != "" {
		if err := xlsx.SetCellStr(sheet, "C15", protocol.Devices[0].Output); err != nil {
			return err
		}
	} else {
		if err := xlsx.SetCellStr(sheet, "B15", ""); err != nil {
			return err
		}
	}

	if err := xlsx.SetCellStr(sheet, "C16", protocol.Pressure+" мм рт. ст."); err != nil {
		return err
	}
	if err := xlsx.SetCellStr(sheet, "C17", protocol.Temperature+" °C"); err != nil {
		return err
	}
	if err := xlsx.SetCellStr(sheet, "C18", protocol.Humidity+" %"); err != nil {
		return err
	}

	splits := strings.Split(protocol.Reference, ";")

	if len(splits) == 1 {
		if err := xlsx.SetCellStr(sheet, "C19", protocol.Reference); err != nil {
			return err
		}
	} else {
		if err := xlsx.SetCellStr(sheet, "C19", splits[0]); err != nil {
			return err
		}

		if err := xlsx.SetCellStr(sheet, "C20", splits[1]); err != nil {
			return err
		}
	}

	if err := xlsx.SetCellStr(sheet, "F8", "Точки"); err != nil {
		return err
	}
	if err := xlsx.SetCellValue(sheet, "H8", "Расчетные данные, "+protocol.Devices[0].Unit); err != nil {
		return err
	}
	if err := xlsx.SetCellValue(sheet, "J8", "Показания прибора, "+protocol.Devices[0].Unit); err != nil {
		return err
	}
	if err := xlsx.SetCellValue(sheet, "Z8", "Макс. погрешность, "+protocol.Devices[0].Unit); err != nil {
		return err
	}
	if err := xlsx.SetCellValue(sheet, "AB8", "Допустимая погрешность, "+protocol.Devices[0].Unit); err != nil {
		return err
	}
	if err := xlsx.SetCellStr(sheet, "L23", protocol.Operator); err != nil {
		return err
	}

	allowable, err := strconv.ParseFloat(protocol.Devices[0].CalibrationPoints[0].AllowableError, 64)
	if err != nil {
		return err
	}

	if err := xlsx.SetCellValue(sheet, "AB12", allowable); err != nil {
		return err
	}

	if protocol.Devices[0].Comment != "" {
		if err := xlsx.SetCellValue(sheet, "B26", "Комментарий:"); err != nil {
			return err
		}

		if err := xlsx.SetCellValue(sheet, "C26", protocol.Devices[0].Comment); err != nil {
			return err
		}
	}

	startIndex := 11

	for _, point := range protocol.Devices[0].CalibrationPoints {
		pressure, err := strconv.ParseFloat(point.Pressure, 64)
		if err != nil {
			return err
		}

		upper, err := strconv.ParseFloat(point.Upper, 64)
		if err != nil {
			return err
		}

		down, err := strconv.ParseFloat(point.Down, 64)
		if err != nil {
			return err
		}

		if err := xlsx.SetCellInt(sheet, "F"+strconv.Itoa(startIndex+point.Point), point.Point); err != nil {
			return err
		}
		if err := xlsx.SetCellValue(sheet, "H"+strconv.Itoa(startIndex+point.Point), pressure); err != nil {
			return err
		}
		if err := xlsx.SetCellValue(sheet, "J"+strconv.Itoa(startIndex+point.Point), upper); err != nil {
			return err
		}
		if err := xlsx.SetCellValue(sheet, "L"+strconv.Itoa(startIndex+point.Point), down); err != nil {
			return err
		}
	}

	if err := xlsx.UpdateLinkedValue(); err != nil {
		return err
	}

	name := os.TempDir() +
		string(os.PathSeparator) +
		protocol.Date.In(time.Local).Format("02-01-2006 15-04-05") +
		" - " +
		protocol.Devices[0].Name +
		" - " +
		protocol.Devices[0].Number + ".xlsx"

	_ = os.Remove(name)

	tempFile, err := os.Create(name)
	if err != nil {
		return err
	}

	_, err = xlsx.WriteTo(tempFile)
	if err != nil {
		return err
	}

	if err := tempFile.Close(); err != nil {
		return err
	}

	if err := e.opener.File(tempFile.Name()); err != nil {
		return err
	}

	return nil
}

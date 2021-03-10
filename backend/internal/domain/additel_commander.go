package domain

import (
	"fmt"
	"strconv"
	"strings"
	"unicode"

	"github.com/pkg/errors"
	"github.com/sirupsen/logrus"
)

const (
	GetCurrentPressure = iota + 1
	GetInternalPressure
	GetExternalPressure
	GetPlusPressure
	GetMinusPressure
	GetAtmospherePressure
)

const (
	CheckProduct = "*idn?"           // '822190C0003',MPC-HOST 1.1.4.1
	CheckVersion = "system:version?" // 1999.0
	CheckError   = "system:error?"   // 0,"No error"; -110,"Command header error;sense

	Clear = "*cls" // EOF

	GetUpperLimit = "calculate:limit:upper?" // 1,KGF
	SetUpperLimit = "calculate:limit:upper " // EOF; value [1...n]

	GetLowerLimit = "calculate:limit:lower?" // 0,KGF
	SetLowerLimit = "calculate:limit:lower " // EOF; value [1...n]

	GetReferenceUpperLimit = "sense:range:upper?" // 20.39432,KGF
	GetReferenceLowerLimit = "sense:range:lower?" // 0,KGF

	GetDigits = "sense:digit?"  // 5
	SetDigits = "sense:digit 5" // EOF; value [4...6, minimum, maximum]

	// 1 - current pressure; 								0.001784242,KGF
	// 2 - internal current pressure ? probably like 1		0.002130162,KGF
	// 3 - external current pressure ? probably like 1		0.001846238,KGF
	// 4 - plus pressure from in							1.385815,KGF
	// 5 - minus pressure from in							0.006697106,KGF
	// 6 - atmosphere pressure (in HPA)						990.6201,HPA
	GetMeasurePressure = "measure:pressure%s?"

	GetOutputStable = "output:stable?" // pressure is stable or not; [0, 1]

	GetPressurePoint = "pressure?" // current pressure point
	SetPressurePoint = "pressure " // EOF; value [1...n]

	SetZero = "sense:pressure:zero"

	GetPressureSpeed = "pressure:slew?" // 10.19716,KGF
	SetPressureSpeed = "pressure:slew " // EOF; value 0.120 KGF - 10.19716 KGF

	GetPressureMode = "sense:mode?" // GAUGE
	SetPressureMode = "mode: "      // EOF; value [absolute, gauge]

	GetTurnLimit = "calculate:limit:state?"
	SetTurnLimit = "calculate:limit:state " // EOF; value [on, off]

	GetUnit = "unit?" // KGF
	SetUnit = "unit " // EOF; value [unit_id]
)

const (
	KGF = "KGF"
)

type (
	AdditelUnit string

	AdditelCommander struct {
		logger *logrus.Entry
	}

	AdditelStable struct {
		IsStable bool `json:"stable"`
	}

	AdditelError struct {
		Code    string
		Message string
	}

	AdditelProduct struct {
		Number string
		Host   string
	}

	AdditelPressure struct {
		Value float64 `json:"value"`
		Unit  string  `json:"unit"`
	}
)

func (a AdditelError) Error() string {
	return fmt.Sprintf("code: %v, message: %v", a.Code, a.Message)
}

func NewAdditelCommander(logger *logrus.Logger) *AdditelCommander {
	return &AdditelCommander{logger: logger.WithFields(logrus.Fields{"component": "additel"})}
}

func (ac AdditelCommander) CheckProductRequest() []byte {
	return []byte(CheckProduct + "\n")
}

func (ac AdditelCommander) CheckProductResponse(response []byte) (*AdditelProduct, error) {
	var product AdditelProduct

	split := strings.Split(string(response), ",")

	if len(split) != 2 {
		return nil, errors.New("empty response CheckProductResponse")
	}

	product.Number, product.Host = split[0], split[1]

	return &product, nil
}

func (ac AdditelCommander) CheckErrorRequest() []byte {
	return []byte(CheckError + "\n")
}

func (ac AdditelCommander) CheckErrorResponse(response []byte) (*AdditelError, error) {
	var err AdditelError

	split := strings.Split(string(response), ",")

	if len(split) != 2 {
		return nil, errors.New("invalid response for CheckErrorResponse")
	}

	err.Code, err.Message = split[0], split[1]

	return &err, nil
}

func (ac AdditelCommander) GetReferenceUpperLimitRequest() []byte {
	return []byte(GetReferenceUpperLimit + "\n")
}

func (ac AdditelCommander) GetReferenceUpperLimitResponse(response []byte) (*AdditelPressure, error) {
	var resp AdditelPressure
	var err error

	split := strings.Split(string(response), ",")

	if len(split) != 2 {
		return nil, errors.New("invalid response for GetReferenceUpperLimitResponse")
	}

	resp.Value, err = strconv.ParseFloat(split[0], 64)
	if err != nil {
		return nil, errors.WithMessage(err, "invalid response for GetReferenceUpperLimitResponse")
	}

	u := AdditelUnit(split[1])
	if err := u.Validate(); err != nil {
		return nil, err
	}

	resp.Unit = u.clear().response()

	return &resp, nil
}

func (ac AdditelCommander) GetReferenceLowerLimitRequest() []byte {
	return []byte(GetReferenceLowerLimit + "\n")
}

func (ac AdditelCommander) SetZeroRequest() []byte {
	return []byte(SetZero + "\n")
}

func (ac AdditelCommander) GetReferenceLowerLimitResponse(response []byte) (*AdditelPressure, error) {
	var resp AdditelPressure
	var err error

	split := strings.Split(string(response), ",")

	if len(split) != 2 {
		return nil, errors.New("invalid response for GetReferenceLowerLimitResponse")
	}

	resp.Value, err = strconv.ParseFloat(split[0], 64)
	if err != nil {
		return nil, errors.WithMessage(err, "invalid response for GetReferenceLowerLimitResponse")
	}

	u := AdditelUnit(split[1])
	if err := u.Validate(); err != nil {
		return nil, err
	}

	resp.Unit = u.clear().response()

	return &resp, nil
}

func (ac AdditelCommander) GetUpperLimitRequest() []byte {
	return []byte(GetUpperLimit + "\n")
}

func (ac AdditelCommander) GetUpperLimitResponse(response []byte) (*AdditelPressure, error) {
	var resp AdditelPressure
	var err error

	split := strings.Split(string(response), ",")

	if len(split) != 2 {
		return nil, errors.New("invalid response for GetUpperLimitResponse")
	}

	resp.Value, err = strconv.ParseFloat(split[0], 64)
	if err != nil {
		return nil, errors.WithMessage(err, "invalid response for GetUpperLimitResponse")
	}

	u := AdditelUnit(split[1])
	if err := u.Validate(); err != nil {
		return nil, err
	}

	resp.Unit = u.clear().response()

	return &resp, nil
}

func (ac AdditelCommander) GetLowerLimitRequest() []byte {
	return []byte(GetLowerLimit + "\n")
}

func (ac AdditelCommander) GetLowerLimitResponse(response []byte) (*AdditelPressure, error) {
	var resp AdditelPressure
	var err error

	split := strings.Split(string(response), ",")

	if len(split) != 2 {
		return nil, errors.New("invalid response for GetUpperLimitResponse")
	}

	resp.Value, err = strconv.ParseFloat(split[0], 64)
	if err != nil {
		return nil, errors.WithMessage(err, "invalid response for GetUpperLimitResponse")
	}

	u := AdditelUnit(split[1])
	if err := u.Validate(); err != nil {
		return nil, err
	}

	resp.Unit = u.clear().response()

	return &resp, nil
}

func (ac AdditelCommander) SetUpperLimit(value float64) []byte {
	return []byte(SetUpperLimit + strconv.FormatFloat(value, 'f', 5, 64) + "\n")
}

func (ac AdditelCommander) SetLowerLimit(value float64) []byte {
	return []byte(SetLowerLimit + strconv.FormatFloat(value, 'f', 5, 64) + "\n")
}

func (ac AdditelCommander) GetPressureRequest(value int64) []byte {
	return []byte(fmt.Sprintf(GetMeasurePressure, strconv.FormatInt(value, 10)) + "\n")
}

func (ac AdditelCommander) GetPressureResponse(response []byte) (*AdditelPressure, error) {
	var resp AdditelPressure
	var err error

	split := strings.Split(string(response), ",")

	if len(split) != 2 {
		return nil, errors.New("invalid response for GetPressureResponse")
	}

	resp.Value, err = strconv.ParseFloat(split[0], 64)
	if err != nil {
		return nil, errors.WithMessage(err, "invalid response for GetPressureResponse")
	}

	u := AdditelUnit(split[1])
	if err := u.Validate(); err != nil {
		return nil, err
	}

	resp.Unit = u.clear().response()

	return &resp, nil
}

func (ac AdditelCommander) GetPressureStableRequest() []byte {
	return []byte(GetOutputStable + "\n")
}

func (ac AdditelCommander) GetPressureStableResponse(response []byte) (*AdditelStable, error) {
	if len(response) == 0 {
		return nil, errors.New("empty response")
	}

	isStable, err := strconv.ParseInt(string(response[0]), 10, 64)
	if err != nil {
		return nil, errors.WithMessage(err, "invalid response for GetPressureStableResponse")
	}

	return &AdditelStable{IsStable: isStable != 0}, err
}

func (ac AdditelCommander) GetPressurePointRequest() []byte {
	return []byte(GetPressurePoint + "\n")
}

func (ac AdditelCommander) GetPressurePointResponse(response []byte) (*AdditelPressure, error) {
	var resp AdditelPressure
	var err error

	split := strings.Split(string(response), ",")

	if len(split) != 2 {
		return nil, errors.New("invalid response for GetPressurePointResponse")
	}

	resp.Value, err = strconv.ParseFloat(split[0], 64)
	if err != nil {
		return nil, errors.WithMessage(err, "invalid response for GetPressurePointResponse")
	}

	u := AdditelUnit(split[1])
	if err := u.Validate(); err != nil {
		return nil, err
	}

	fmt.Println(u)

	resp.Unit = u.clear().response()

	fmt.Println(resp.Unit)

	return &resp, nil
}

func (ac AdditelCommander) SetPressurePoint(value float64) []byte {
	return []byte(SetPressurePoint + strconv.FormatFloat(value, 'f', 5, 64) + "\n")
}

func (ac AdditelCommander) Clear() []byte {
	return []byte(Clear + "\n")
}

func (ac AdditelCommander) SetUnit(value int) []byte {
	return []byte(SetUnit + strconv.FormatInt(int64(value), 64) + "\n")
}

func (ac AdditelCommander) GetUnitRequest() []byte {
	return []byte(GetUnit + "\n")
}

func (ac AdditelCommander) GetUnitResponse(response []byte) (AdditelUnit, error) {
	u := AdditelUnit(response)

	if err := u.Validate(); err != nil {
		return "", err
	}

	return u, nil
}

func (au AdditelUnit) Validate() error {
	if au == "" {
		return errors.New("empty response for additel unit")
	}

	return nil
}

func (au AdditelUnit) response() string {
	switch au {
	case KGF:
		return kgcm2.String()
	}

	return ""
}

func (au AdditelUnit) clear() AdditelUnit {
	var u []byte

	for _, c := range string(au) {
		if unicode.IsLetter(c) {
			u = append(u, byte(c))
			continue
		}

		break
	}

	return AdditelUnit(u)
}

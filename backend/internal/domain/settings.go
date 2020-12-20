package domain

const (
	TypeSPMK700 = "SPMK-700"
	TypeVPG117  = "ВПЖ-117"
	TypeRongta  = "Rongta RP500"

	tSPMK   = "spmk"
	tVPG    = "vpg"
	tRongta = "rongta"
)

type (
	Settings struct {
		Address  byte   `json:"address,omitempty"`
		Port     string `json:"com_port,omitempty"`
		Paper    string `json:"paper,omitempty"`
		BaudRate int    `json:"baud_rate,omitempty"`
	}
)

func ParseType(typ string) string {
	switch typ {
	case tSPMK:
		return TypeSPMK700
	case tVPG:
		return TypeVPG117
	case tRongta:
		return TypeRongta
	default:
		return ""
	}
}

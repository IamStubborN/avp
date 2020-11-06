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
		Address  byte   `json:"address"`
		Port     string `json:"com_port"`
		BaudRate int    `json:"baud_rate"`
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

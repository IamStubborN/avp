package domain

type (
	SettingsSPMK struct {
		Address  byte   `json:"address"`
		Port     string `json:"com_port"`
		BaudRate int    `json:"baud_rate"`
	}
)

package domain

type (
	Settings struct {
		Address  byte   `json:"address"`
		Port     string `json:"com_port"`
		BaudRate int    `json:"baud_rate"`
	}
)

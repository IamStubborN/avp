package handler

type (
	serialPortConnectionRequest struct {
		Type     string `json:"type,omitempty"`
		Address  byte   `json:"address"`
		Paper    string `json:"paper"`
		Port     string `json:"com_port" validate:"required"`
		BaudRate int    `json:"baud_rate" validate:"required"`
	}
)

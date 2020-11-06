package handler

type (
	serialPortConnectionRequest struct {
		Type     string `json:"type,omitemtpy"`
		Address  byte   `json:"address" validate:"required"`
		Port     string `json:"com_port" validate:"required"`
		BaudRate int    `json:"baud_rate" validate:"required"`
	}
)

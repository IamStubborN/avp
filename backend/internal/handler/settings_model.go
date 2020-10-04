package handler

type (
	saveSettingsRequest struct {
		Address  byte   `json:"address" validate:"required"`
		Port     string `json:"com_port" validate:"required"`
		BaudRate int    `json:"baud_rate" validate:"required"`
	}
)

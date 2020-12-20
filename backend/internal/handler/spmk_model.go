package handler

type (
	ChangeSPMKUnitsRequest struct {
		Unit string `json:"unit" validate:"required"`
	}
)

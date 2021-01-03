package handler

type (
	FormExcelRequest struct {
		ID int64 `json:"id" validate:"required"`
	}

	byNumberRequest struct {
		Number string `json:"number" validate:"required"`
		Type   string `json:"type" validate:"required"`
	}
)

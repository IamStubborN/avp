package handler

type (
	FormExcelRequest struct {
		ID int64 `json:"id" validate:"required"`
	}
)

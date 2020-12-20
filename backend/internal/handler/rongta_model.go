package handler

type (
	PrintRequest struct {
		IDs []int64 `json:"ids" validate:"required,min=1"`
	}
)

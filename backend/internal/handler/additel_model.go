package handler

type (
	AdditelSetPointRequest struct {
		Point float64 `json:"point" validate:"gte=0,lte=21"`
	}
)

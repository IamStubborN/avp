package domain

type (
	DeliveryError struct {
		Message string `json:"message"`
		Err     string `json:"err"`
	}
)

func NewDeliveryError(message string, err error) *DeliveryError {
	return &DeliveryError{
		Message: message,
		Err:     err.Error(),
	}
}

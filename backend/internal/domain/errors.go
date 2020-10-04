package domain

type (
	Error struct {
		Message string `json:"message"`
		Err     string `json:"err"`
	}
)

func NewError(message string, err error) *Error {
	return &Error{
		Message: message,
		Err:     err.Error(),
	}
}

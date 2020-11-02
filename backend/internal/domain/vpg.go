package domain

type (
	VPGResult struct {
		Temperature float64 `json:"temperature"`
		Humidity    float64 `json:"humidity"`
		Pressure    float64 `json:"pressure"`
		Frequency   float64 `json:"frequency"`
		Voltage     float64 `json:"voltage"`
	}
)

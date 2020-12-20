package domain

type (
	VPGResult struct {
		Temperature string `json:"temperature"`
		Humidity    string `json:"humidity"`
		Pressure    string `json:"pressure"`
		Frequency   string `json:"frequency"`
		Voltage     string `json:"voltage"`
	}
)

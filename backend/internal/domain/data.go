package domain

const (
	DeviceTypeManometer = "manometer"
	DeviceTypeSapphire  = "sapphire"
)

type (
	Accuracy struct {
		ID   int    `json:"id,omitempty"`
		Name string `json:"name"`
	}

	Limit struct {
		ID   int    `json:"id,omitempty"`
		Name string `json:"name"`
	}

	Operator struct {
		ID   int    `json:"id,omitempty"`
		Name string `json:"name"`
		Mark string `json:"mark"`
	}

	Owner struct {
		ID   int    `json:"id,omitempty"`
		Name string `json:"name"`
	}

	Device struct {
		ID   int    `json:"id,omitempty"`
		Name string `json:"name"`
		Type string `json:"type"`
	}

	Reference struct {
		ID       int    `json:"id,omitempty"`
		Number   string `json:"number"`
		Name     string `json:"name"`
		Type     string `json:"type"`
		Limit    string `json:"limit"`
		Unit     string `json:"unit"`
		Accuracy string `json:"accuracy"`
	}

	LatestData struct {
		ReferenceNumber string `json:"reference_number" validate:"required"`
		ReferenceLimit  string `json:"reference_limit" validate:"required"`
		ReferenceUnit   string `json:"reference_unit" validate:"required"`
		Type            string `json:"type" validate:"required"`
		Operator        string `json:"operator" validate:"required"`
		Temperature     string `json:"temperature" validate:"required"`
		Pressure        string `json:"pressure" validate:"required"`
		Humidity        string `json:"humidity" validate:"required"`
	}
)

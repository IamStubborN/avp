package domain

type (
	Accuracy struct {
		Name string `json:"name"`
	}

	Limit struct {
		Name string `json:"name"`
	}

	Operator struct {
		Name string `json:"name"`
	}

	Owner struct {
		Name string `json:"name"`
	}

	Device struct {
		Name string `json:"name"`
	}

	Reference struct {
		Number   string `json:"number"`
		Name     string `json:"name"`
		Limit    string `json:"limit"`
		Accuracy string `json:"accuracy"`
	}
)

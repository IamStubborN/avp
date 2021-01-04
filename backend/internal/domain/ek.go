package domain

type (
	EKDevices struct {
		Code    [2]byte `json:"-"`
		Device1 uint16  `json:"device_1"`
		Device2 uint16  `json:"device_2"`
		Device3 uint16  `json:"device_3"`
		Device4 uint16  `json:"device_4"`
	}
)

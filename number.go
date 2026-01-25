package tinyhome

//go:generate go run github.com/json-iterator/tinygo/gen
type NumberConfig struct {
	EntityConfig
	CommandTopic string  `json:"cmd_t,omitempty"`
	Min          float64 `json:"min,omitempty"`
	Max          float64 `json:"max,omitempty"`
	Step              float64 `json:"step,omitempty"`
	Mode              string  `json:"mode,omitempty"` // auto, box, slider
	UnitOfMeasurement Unit    `json:"unit_of_meas,omitempty"`
}

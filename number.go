package tinyhome

// NumberConfig is the configuration for a number.
// Source: https://www.home-assistant.io/integrations/number.mqtt/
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

// String returns the JSON representation of the configuration.
func (c NumberConfig) String() string {
	data, _ := MarshalConfig(c)
	return string(data)
}

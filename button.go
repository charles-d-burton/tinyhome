package tinyhome

// ButtonConfig is the configuration for a button.
// Source: https://www.home-assistant.io/integrations/button.mqtt/
//go:generate go run github.com/json-iterator/tinygo/gen
type ButtonConfig struct {
	EntityConfig
	CommandTopic string `json:"cmd_t,omitempty"`
	PayloadPress string `json:"payload_press,omitempty"`
}

// String returns the JSON representation of the configuration.
func (c ButtonConfig) String() string {
	data, _ := MarshalConfig(c)
	return string(data)
}

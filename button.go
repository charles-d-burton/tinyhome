package tinyhome

//go:generate go run github.com/json-iterator/tinygo/gen
type ButtonConfig struct {
	EntityConfig
	CommandTopic string `json:"cmd_t,omitempty"`
	PayloadPress string `json:"payload_press,omitempty"`
}

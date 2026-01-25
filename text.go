package tinyhome

// TextConfig is the configuration for a text entity.
// Source: https://www.home-assistant.io/integrations/text.mqtt/
//go:generate go run github.com/json-iterator/tinygo/gen
type TextConfig struct {
	EntityConfig
	CommandTopic string `json:"cmd_t,omitempty"`
	CommandTemplate string `json:"cmd_tpl,omitempty"`
	Min          int    `json:"min,omitempty"`
	Max          int    `json:"max,omitempty"`
	Mode         string `json:"mode,omitempty"`
	Pattern      string `json:"pattern,omitempty"`
}

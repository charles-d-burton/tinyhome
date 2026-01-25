package tinyhome

// SelectConfig is the configuration for a select entity.
// Source: https://www.home-assistant.io/integrations/select.mqtt/
//go:generate go run github.com/json-iterator/tinygo/gen
type SelectConfig struct {
	EntityConfig
	CommandTopic string   `json:"cmd_t,omitempty"`
	Options      []string `json:"ops,omitempty"`
}

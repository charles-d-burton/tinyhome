package tinyhome

// SwitchConfig is the configuration for a switch.
// Source: https://www.home-assistant.io/integrations/switch.mqtt/
//go:generate go run github.com/json-iterator/tinygo/gen
type SwitchConfig struct {
	EntityConfig
	CommandTopic string `json:"cmd_t,omitempty"`
	PayloadOff   string `json:"pl_off,omitempty"`
	PayloadOn    string `json:"pl_on,omitempty"`
	StateOff     string `json:"stat_off,omitempty"`
	StateOn      string `json:"stat_on,omitempty"`
	Optimistic   bool   `json:"opt,omitempty"`
	Retain       bool   `json:"ret,omitempty"`
}

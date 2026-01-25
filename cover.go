package tinyhome

// CoverConfig is the configuration for a cover.
// Source: https://www.home-assistant.io/integrations/cover.mqtt/
//go:generate go run github.com/json-iterator/tinygo/gen
type CoverConfig struct {
	EntityConfig
	CommandTopic     string `json:"cmd_t,omitempty"`
	PayloadOpen      string `json:"pl_open,omitempty"`
	PayloadClose     string `json:"pl_cls,omitempty"`
	PayloadStop      string `json:"pl_stop,omitempty"`
	StateOpen        string `json:"state_open,omitempty"`
	StateClosed      string `json:"state_closed,omitempty"`
	StateStopped     string `json:"state_stopped,omitempty"`
	PositionTopic    string `json:"pos_t,omitempty"`
	SetPositionTopic string `json:"set_pos_t,omitempty"`
	TiltCommandTopic string `json:"tilt_cmd_t,omitempty"`
	TiltStatusTopic  string `json:"tilt_stat_t,omitempty"`
	Optimistic       bool   `json:"opt,omitempty"`
	Retain           bool   `json:"ret,omitempty"`
}

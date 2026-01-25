package tinyhome

// ValveConfig is the configuration for a valve.
// Source: https://www.home-assistant.io/integrations/valve.mqtt/
//go:generate go run github.com/json-iterator/tinygo/gen
type ValveConfig struct {
	EntityConfig
	CommandTopic     string `json:"cmd_t,omitempty"`
	PayloadClose     string `json:"pl_cls,omitempty"`
	PayloadOpen      string `json:"pl_open,omitempty"`
	PayloadStop      string `json:"pl_stop,omitempty"`
	PositionTopic    string `json:"pos_t,omitempty"`
	SetPositionTopic string `json:"set_pos_t,omitempty"`
	StateClosed      string `json:"stat_closed,omitempty"`
	StateClosing     string `json:"stat_closing,omitempty"`
	StateOpen        string `json:"stat_open,omitempty"`
	StateOpening     string `json:"stat_opening,omitempty"`
	StateTopic       string `json:"stat_t,omitempty"`
	Optimistic       bool   `json:"opt,omitempty"`
	Retain           bool   `json:"ret,omitempty"`
	ReportsPosition  bool   `json:"reports_position,omitempty"`
}

// String returns the JSON representation of the configuration.
func (c ValveConfig) String() string {
	data, _ := MarshalConfig(c)
	return string(data)
}

// NewValveConfig creates a new ValveConfig.
func NewValveConfig(uniqueID, name, commandTopic, stateTopic string, device Device) ValveConfig {
	return ValveConfig{
		EntityConfig: EntityConfig{
			UniqueID:   uniqueID,
			Name:       name,
			StateTopic: stateTopic,
			Device:     device,
		},
		CommandTopic: commandTopic,
	}
}

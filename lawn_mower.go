package tinyhome

// LawnMowerConfig is the configuration for a lawn mower.
// Source: https://www.home-assistant.io/integrations/lawn_mower.mqtt/
//go:generate go run github.com/json-iterator/tinygo/gen
type LawnMowerConfig struct {
	EntityConfig
	ActivityStateTopic          string `json:"act_stat_t,omitempty"`
	DockCommandTopic            string `json:"dock_cmd_t,omitempty"`
	PauseCommandTopic           string `json:"pause_cmd_t,omitempty"`
	StartMowingCommandTopic     string `json:"start_mow_cmd_t,omitempty"`
	Optimistic                  bool   `json:"opt,omitempty"`
	Retain                      bool   `json:"ret,omitempty"`
}

// String returns the JSON representation of the configuration.
func (c LawnMowerConfig) String() string {
	data, _ := MarshalConfig(c)
	return string(data)
}

// NewLawnMowerConfig creates a new LawnMowerConfig.
func NewLawnMowerConfig(uniqueID, name, activityTopic string, device Device) LawnMowerConfig {
	return LawnMowerConfig{
		EntityConfig: EntityConfig{
			UniqueID: uniqueID,
			Name:     name,
			Device:   device,
		},
		ActivityStateTopic: activityTopic,
	}
}

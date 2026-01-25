package tinyhome

// HumidifierConfig is the configuration for a humidifier.
// Source: https://www.home-assistant.io/integrations/humidifier.mqtt/
//go:generate go run github.com/json-iterator/tinygo/gen
type HumidifierConfig struct {
	EntityConfig
	CommandTopic                string `json:"cmd_t,omitempty"`
	TargetHumidityCommandTopic  string `json:"tar_hum_cmd_t,omitempty"`
	TargetHumidityStateTopic    string `json:"tar_hum_stat_t,omitempty"`
	ModeCommandTopic            string `json:"mode_cmd_t,omitempty"`
	ModeStateTopic              string `json:"mode_stat_t,omitempty"`
	MinHumidity                 int    `json:"min_hum,omitempty"`
	MaxHumidity                 int    `json:"max_hum,omitempty"`
	PayloadOff                  string `json:"pl_off,omitempty"`
	PayloadOn                   string `json:"pl_on,omitempty"`
	StateOff                    string `json:"stat_off,omitempty"`
	StateOn                     string `json:"stat_on,omitempty"`
}

// String returns the JSON representation of the configuration.
func (c HumidifierConfig) String() string {
	data, _ := MarshalConfig(c)
	return string(data)
}

// NewHumidifierConfig creates a new HumidifierConfig.
func NewHumidifierConfig(uniqueID, name, commandTopic, targetHumCmdTopic, targetHumStateTopic string, device Device) HumidifierConfig {
	return HumidifierConfig{
		EntityConfig: EntityConfig{
			UniqueID: uniqueID,
			Name:     name,
			Device:   device,
		},
		CommandTopic:               commandTopic,
		TargetHumidityCommandTopic: targetHumCmdTopic,
		TargetHumidityStateTopic:   targetHumStateTopic,
	}
}

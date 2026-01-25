package tinyhome

// FanConfig is the configuration for a fan.
// Source: https://www.home-assistant.io/integrations/fan.mqtt/
//go:generate go run github.com/json-iterator/tinygo/gen
type FanConfig struct {
	EntityConfig
	CommandTopic           string `json:"cmd_t,omitempty"`
	PercentageCommandTopic string `json:"pct_cmd_t,omitempty"`
	PercentageStateTopic   string `json:"pct_stat_t,omitempty"`
	PresetModeCommandTopic string `json:"pres_mode_cmd_t,omitempty"`
	PresetModeStateTopic   string `json:"pres_mode_stat_t,omitempty"`
	OscillateCommandTopic  string `json:"osc_cmd_t,omitempty"`
	OscillateStateTopic    string `json:"osc_stat_t,omitempty"`
	PayloadOff             string `json:"pl_off,omitempty"`
	PayloadOn              string `json:"pl_on,omitempty"`
	PayloadOscillateOff    string `json:"pl_osc_off,omitempty"`
	PayloadOscillateOn     string `json:"pl_osc_on,omitempty"`
	PayloadResetPercentage string `json:"pl_rst_pct,omitempty"`
	SpeedRangeMin          int    `json:"spd_rng_min,omitempty"`
	SpeedRangeMax          int    `json:"spd_rng_max,omitempty"`
	Optimistic             bool   `json:"opt,omitempty"`
	Retain                 bool   `json:"ret,omitempty"`
}

// String returns the JSON representation of the configuration.
func (c FanConfig) String() string {
	data, _ := MarshalConfig(c)
	return string(data)
}

// NewFanConfig creates a new FanConfig.
func NewFanConfig(uniqueID, name, commandTopic, stateTopic string, device Device) FanConfig {
	return FanConfig{
		EntityConfig: EntityConfig{
			UniqueID:   uniqueID,
			Name:       name,
			StateTopic: stateTopic,
			Device:     device,
		},
		CommandTopic: commandTopic,
	}
}

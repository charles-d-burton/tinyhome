package tinyhome

// ClimateConfig is the configuration for a climate device.
// Source: https://www.home-assistant.io/integrations/climate.mqtt/
//go:generate go run github.com/json-iterator/tinygo/gen
type ClimateConfig struct {
	EntityConfig
	ActionTopic                string          `json:"act_t,omitempty"`
	ActionTemplate             string          `json:"act_tpl,omitempty"`
	AvailabilityMode           string          `json:"avty_mode,omitempty"`
	CurrentHumidityTopic       string          `json:"curr_hum_t,omitempty"`
	CurrentHumidityTemplate    string          `json:"curr_hum_tpl,omitempty"`
	CurrentTemperatureTopic    string          `json:"curr_temp_t,omitempty"`
	CurrentTemperatureTemplate string          `json:"curr_temp_tpl,omitempty"`
	MaxTemp                    float64         `json:"temp_max,omitempty"`
	MinTemp                    float64         `json:"temp_min,omitempty"`
	ModeCommandTopic           string          `json:"mode_cmd_t,omitempty"`
	ModeStateTopic             string          `json:"mode_stat_t,omitempty"`
	PresetModeCommandTopic     string          `json:"pres_mode_cmd_t,omitempty"`
	PresetModeStateTopic       string          `json:"pres_mode_stat_t,omitempty"`
	Retain                     bool            `json:"ret,omitempty"`
	Optimistic                 bool            `json:"opt,omitempty"`
	TemperatureCommandTopic    string          `json:"temp_cmd_t,omitempty"`
	TemperatureStateTopic      string          `json:"temp_stat_t,omitempty"`
	TemperatureUnit            TemperatureUnit `json:"temp_unit,omitempty"`
	FanModeCommandTopic        string          `json:"fan_mode_cmd_t,omitempty"`
	FanModeStateTopic          string          `json:"fan_mode_stat_t,omitempty"`
	SwingModeCommandTopic      string          `json:"swing_mode_cmd_t,omitempty"`
	SwingModeStateTopic        string          `json:"swing_mode_stat_t,omitempty"`
	Precision                  float64         `json:"precision,omitempty"`
	TempStep                   float64         `json:"temp_step,omitempty"`
}

// String returns the JSON representation of the configuration.
func (c ClimateConfig) String() string {
	data, _ := MarshalConfig(c)
	return string(data)
}

// NewClimateConfig creates a new ClimateConfig with basic fields.
func NewClimateConfig(uniqueID, name, tempCmdTopic, tempStateTopic string, device Device) ClimateConfig {
	return ClimateConfig{
		EntityConfig: EntityConfig{
			UniqueID: uniqueID,
			Name:     name,
			Device:   device,
		},
		TemperatureCommandTopic: tempCmdTopic,
		TemperatureStateTopic:   tempStateTopic,
	}
}

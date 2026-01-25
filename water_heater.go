package tinyhome

// WaterHeaterConfig is the configuration for a water heater.
// Source: https://www.home-assistant.io/integrations/water_heater.mqtt/
//go:generate go run github.com/json-iterator/tinygo/gen
type WaterHeaterConfig struct {
	EntityConfig
	ModeCommandTopic           string          `json:"mode_cmd_t,omitempty"`
	ModeStateTopic             string          `json:"mode_stat_t,omitempty"`
	PowerCommandTopic          string          `json:"pow_cmd_t,omitempty"`
	PowerStateTopic            string          `json:"pow_stat_t,omitempty"`
	TemperatureCommandTopic    string          `json:"temp_cmd_t,omitempty"`
	TemperatureStateTopic      string          `json:"temp_stat_t,omitempty"`
	CurrentTemperatureTopic    string          `json:"curr_temp_t,omitempty"`
	CurrentTemperatureTemplate string          `json:"curr_temp_tpl,omitempty"`
	MinTemp                    float64         `json:"temp_min,omitempty"`
	MaxTemp                    float64         `json:"temp_max,omitempty"`
	Precision                  float64         `json:"precision,omitempty"`
	TemperatureUnit            TemperatureUnit `json:"temp_unit,omitempty"`
	Modes                      []string        `json:"modes,omitempty"`
}

// String returns the JSON representation of the configuration.
func (c WaterHeaterConfig) String() string {
	data, _ := MarshalConfig(c)
	return string(data)
}

// NewWaterHeaterConfig creates a new WaterHeaterConfig.
func NewWaterHeaterConfig(uniqueID, name, tempCmdTopic, currentTempTopic string, device Device) WaterHeaterConfig {
	return WaterHeaterConfig{
		EntityConfig: EntityConfig{
			UniqueID: uniqueID,
			Name:     name,
			Device:   device,
		},
		TemperatureCommandTopic: tempCmdTopic,
		CurrentTemperatureTopic: currentTempTopic,
	}
}

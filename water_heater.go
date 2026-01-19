package tinyhome

//go:generate go run github.com/json-iterator/tinygo/gen
type WaterHeaterConfig struct {
	EntityConfig
	ModeCommandTopic        string   `json:"mode_cmd_t,omitempty"`
	ModeStateTopic          string   `json:"mode_stat_t,omitempty"`
	PowerCommandTopic       string   `json:"pwr_cmd_t,omitempty"`
	PowerStateTopic         string   `json:"pwr_stat_t,omitempty"` // Note: documentation might vary, checking generic pattern
	TemperatureCommandTopic string   `json:"temp_cmd_t,omitempty"`
	TemperatureStateTopic   string   `json:"temp_stat_t,omitempty"`
	CurrentTemperatureTopic string   `json:"curr_temp_t,omitempty"`
	CurrentTemperatureTemplate string `json:"curr_temp_tpl,omitempty"`
	MinTemp                 float64  `json:"min_temp,omitempty"`
	MaxTemp                 float64         `json:"max_temp,omitempty"`
	Precision               float64         `json:"precision,omitempty"`
	TemperatureUnit         TemperatureUnit `json:"unit_of_meas,omitempty"` // Reusing unit_of_meas as per common patterns or temp_unit
	Modes                   []string        `json:"modes,omitempty"`
}

package tinyhome

// SensorConfig is the configuration for a sensor.
// Source: https://www.home-assistant.io/integrations/sensor.mqtt/
//go:generate go run github.com/json-iterator/tinygo/gen
type SensorConfig struct {
	EntityConfig
	StateClass                 string `json:"stat_cla,omitempty"`
	UnitOfMeasurement          Unit   `json:"unit_of_meas,omitempty"`
	SuggestedDisplayPrecision int    `json:"sug_dsp_prc,omitempty"`
	ExpireAfter               int    `json:"exp_aft,omitempty"`
	ForceUpdate               bool   `json:"frc_upd,omitempty"`
}

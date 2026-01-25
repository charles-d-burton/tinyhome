package tinyhome

//go:generate go run github.com/json-iterator/tinygo/gen
type SensorConfig struct {
	EntityConfig
	StateClass                 string `json:"stat_cla,omitempty"`
	UnitOfMeasurement          Unit   `json:"unit_of_meas,omitempty"`
	SuggestedDisplayPrecision int    `json:"sug_dsp_prc,omitempty"`
}

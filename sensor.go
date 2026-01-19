package tinyhome

//go:generate go run github.com/json-iterator/tinygo/gen
type SensorConfig struct {
	EntityConfig
	StateClass string `json:"stat_cla,omitempty"`
}

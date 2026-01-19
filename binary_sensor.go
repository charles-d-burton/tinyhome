package tinyhome

//go:generate go run github.com/json-iterator/tinygo/gen
type BinarySensorConfig struct {
	EntityConfig
	PayloadOff string `json:"pl_off,omitempty"`
	PayloadOn  string `json:"pl_on,omitempty"`
}

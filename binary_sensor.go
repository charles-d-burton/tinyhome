package tinyhome

//go:generate go run github.com/json-iterator/tinygo/gen
type BinarySensorConfig struct {
	EntityConfig
	PayloadOff  string `json:"pl_off,omitempty"`
	PayloadOn   string `json:"pl_on,omitempty"`
	OffDelay    int    `json:"off_dly,omitempty"`
	ForceUpdate bool   `json:"fa,omitempty"`
}

package tinyhome

// BinarySensorConfig is the configuration for a binary sensor.
// Source: https://www.home-assistant.io/integrations/binary_sensor.mqtt/
//go:generate go run github.com/json-iterator/tinygo/gen
type BinarySensorConfig struct {
	EntityConfig
	PayloadOff  string `json:"pl_off,omitempty"`
	PayloadOn   string `json:"pl_on,omitempty"`
	OffDelay    int    `json:"off_dly,omitempty"`
	ForceUpdate bool   `json:"fa,omitempty"`
	ExpireAfter int    `json:"exp_aft,omitempty"`
}

// String returns the JSON representation of the configuration.
func (c BinarySensorConfig) String() string {
	data, _ := MarshalConfig(c)
	return string(data)
}

// NewBinarySensorConfig creates a new BinarySensorConfig with basic fields.
func NewBinarySensorConfig(uniqueID, name, stateTopic string, device Device) BinarySensorConfig {
	return BinarySensorConfig{
		EntityConfig: EntityConfig{
			UniqueID:   uniqueID,
			Name:       name,
			StateTopic: stateTopic,
			Device:     device,
		},
	}
}

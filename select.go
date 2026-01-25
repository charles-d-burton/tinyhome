package tinyhome

// SelectConfig is the configuration for a select entity.
// Source: https://www.home-assistant.io/integrations/select.mqtt/
//go:generate go run github.com/json-iterator/tinygo/gen
type SelectConfig struct {
	EntityConfig
	CommandTopic string   `json:"cmd_t,omitempty"`
	Options      []string `json:"ops,omitempty"`
}

// String returns the JSON representation of the configuration.
func (c SelectConfig) String() string {
	data, _ := MarshalConfig(c)
	return string(data)
}

// NewSelectConfig creates a new SelectConfig.
func NewSelectConfig(uniqueID, name, commandTopic, stateTopic string, options []string, device Device) SelectConfig {
	return SelectConfig{
		EntityConfig: EntityConfig{
			UniqueID:   uniqueID,
			Name:       name,
			StateTopic: stateTopic,
			Device:     device,
		},
		CommandTopic: commandTopic,
		Options:      options,
	}
}

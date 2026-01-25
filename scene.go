package tinyhome

// SceneConfig is the configuration for a scene.
// Source: https://www.home-assistant.io/integrations/scene.mqtt/
//go:generate go run github.com/json-iterator/tinygo/gen
type SceneConfig struct {
	EntityConfig
	CommandTopic string `json:"cmd_t,omitempty"`
	PayloadOn    string `json:"pl_on,omitempty"`
}

// String returns the JSON representation of the configuration.
func (c SceneConfig) String() string {
	data, _ := MarshalConfig(c)
	return string(data)
}

// NewSceneConfig creates a new SceneConfig.
func NewSceneConfig(uniqueID, name, commandTopic string, device Device) SceneConfig {
	return SceneConfig{
		EntityConfig: EntityConfig{
			UniqueID: uniqueID,
			Name:     name,
			Device:   device,
		},
		CommandTopic: commandTopic,
	}
}

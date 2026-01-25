package tinyhome

// NotifyConfig is the configuration for notifications.
// Source: https://www.home-assistant.io/integrations/notify.mqtt/
//go:generate go run github.com/json-iterator/tinygo/gen
type NotifyConfig struct {
	EntityConfig
	CommandTopic string `json:"cmd_t,omitempty"`
}

// String returns the JSON representation of the configuration.
func (c NotifyConfig) String() string {
	data, _ := MarshalConfig(c)
	return string(data)
}

// NewNotifyConfig creates a new NotifyConfig.
func NewNotifyConfig(uniqueID, name, commandTopic string, device Device) NotifyConfig {
	return NotifyConfig{
		EntityConfig: EntityConfig{
			UniqueID: uniqueID,
			Name:     name,
			Device:   device,
		},
		CommandTopic: commandTopic,
	}
}

package tinyhome

// EventConfig is the configuration for an event.
// Source: https://www.home-assistant.io/integrations/event.mqtt/
//go:generate go run github.com/json-iterator/tinygo/gen
type EventConfig struct {
	EntityConfig
	EventTypes []string `json:"event_types,omitempty"`
}

// String returns the JSON representation of the configuration.
func (c EventConfig) String() string {
	data, _ := MarshalConfig(c)
	return string(data)
}

// NewEventConfig creates a new EventConfig.
func NewEventConfig(uniqueID, name, stateTopic string, eventTypes []string, device Device) EventConfig {
	return EventConfig{
		EntityConfig: EntityConfig{
			UniqueID:   uniqueID,
			Name:       name,
			StateTopic: stateTopic,
			Device:     device,
		},
		EventTypes: eventTypes,
	}
}

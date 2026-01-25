package tinyhome

// EventConfig is the configuration for an event.
// Source: https://www.home-assistant.io/integrations/event.mqtt/
//go:generate go run github.com/json-iterator/tinygo/gen
type EventConfig struct {
	EntityConfig
	EventTypes []string `json:"event_types,omitempty"`
}

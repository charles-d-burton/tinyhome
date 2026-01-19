package tinyhome

//go:generate go run github.com/json-iterator/tinygo/gen
type EventConfig struct {
	EntityConfig
	EventTypes []string `json:"event_types,omitempty"`
}

package tinyhome

// NotifyConfig is the configuration for notifications.
// Source: https://www.home-assistant.io/integrations/notify.mqtt/
//go:generate go run github.com/json-iterator/tinygo/gen
type NotifyConfig struct {
	EntityConfig
	CommandTopic string `json:"cmd_t,omitempty"`
}

package tinyhome

//go:generate go run github.com/json-iterator/tinygo/gen
type NotifyConfig struct {
	EntityConfig
	CommandTopic string `json:"cmd_t,omitempty"`
}

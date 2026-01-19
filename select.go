package tinyhome

//go:generate go run github.com/json-iterator/tinygo/gen
type SelectConfig struct {
	EntityConfig
	CommandTopic string   `json:"cmd_t,omitempty"`
	Options      []string `json:"ops,omitempty"`
}

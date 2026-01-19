package tinyhome

//go:generate go run github.com/json-iterator/tinygo/gen
type SceneConfig struct {
	EntityConfig
	CommandTopic string `json:"cmd_t,omitempty"`
	PayloadOn    string `json:"pl_on,omitempty"`
}

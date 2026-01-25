package tinyhome

// LawnMowerConfig is the configuration for a lawn mower.
// Source: https://www.home-assistant.io/integrations/lawn_mower.mqtt/
//go:generate go run github.com/json-iterator/tinygo/gen
type LawnMowerConfig struct {
	EntityConfig
	ActivityStateTopic          string `json:"act_stat_t,omitempty"`
	DockCommandTopic            string `json:"dock_cmd_t,omitempty"`
	PauseCommandTopic           string `json:"pause_cmd_t,omitempty"`
	StartMowingCommandTopic     string `json:"start_mow_cmd_t,omitempty"`
	Optimistic                  bool   `json:"opt,omitempty"`
	Retain                      bool   `json:"ret,omitempty"`
}

package tinyhome

// UpdateConfig is the configuration for an update entity.
// Source: https://www.home-assistant.io/integrations/update.mqtt/
//go:generate go run github.com/json-iterator/tinygo/gen
type UpdateConfig struct {
	EntityConfig
	CommandTopic        string `json:"cmd_t,omitempty"`
	LatestVersionTopic  string `json:"latest_ver_t,omitempty"`
	LatestVersionTemplate string `json:"latest_ver_tpl,omitempty"`
	PayloadInstall      string `json:"pl_install,omitempty"`
	Title               string `json:"title,omitempty"`
	ReleaseSummary      string `json:"rel_s,omitempty"`
	EntityPicture       string `json:"ent_pic,omitempty"`
}

// String returns the JSON representation of the configuration.
func (c UpdateConfig) String() string {
	data, _ := MarshalConfig(c)
	return string(data)
}

// NewUpdateConfig creates a new UpdateConfig.
func NewUpdateConfig(uniqueID, name, stateTopic, latestVersionTopic string, device Device) UpdateConfig {
	return UpdateConfig{
		EntityConfig: EntityConfig{
			UniqueID:   uniqueID,
			Name:       name,
			StateTopic: stateTopic,
			Device:     device,
		},
		LatestVersionTopic: latestVersionTopic,
	}
}

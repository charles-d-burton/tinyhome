package tinyhome

// SirenConfig is the configuration for a siren.
// Source: https://www.home-assistant.io/integrations/siren.mqtt/
//go:generate go run github.com/json-iterator/tinygo/gen
type SirenConfig struct {
	EntityConfig
	CommandTopic      string   `json:"cmd_t,omitempty"`
	AvailableTones    []string `json:"av_tones,omitempty"`
	Icon              string   `json:"ic,omitempty"`
	Optimistic        bool     `json:"opt,omitempty"`
	PayloadAvailable  string   `json:"pl_avail,omitempty"`
	PayloadNotAvailable string `json:"pl_not_avail,omitempty"`
	PayloadOff        string   `json:"pl_off,omitempty"`
	PayloadOn         string   `json:"pl_on,omitempty"`
	Retain            bool     `json:"ret,omitempty"`
	StateOff          string   `json:"stat_off,omitempty"`
	StateOn           string   `json:"stat_on,omitempty"`
	StateTopic        string   `json:"stat_t,omitempty"`
	SupportDuration   bool     `json:"sup_dur,omitempty"`
	SupportVolume     bool     `json:"sup_vol,omitempty"`
}

// String returns the JSON representation of the configuration.
func (c SirenConfig) String() string {
	data, _ := MarshalConfig(c)
	return string(data)
}

// NewSirenConfig creates a new SirenConfig.
func NewSirenConfig(uniqueID, name, commandTopic string, device Device) SirenConfig {
	return SirenConfig{
		EntityConfig: EntityConfig{
			UniqueID: uniqueID,
			Name:     name,
			Device:   device,
		},
		CommandTopic: commandTopic,
	}
}

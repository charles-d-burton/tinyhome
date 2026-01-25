package tinyhome

// LightConfig is the configuration for a light.
// Source: https://www.home-assistant.io/integrations/light.mqtt/
//go:generate go run github.com/json-iterator/tinygo/gen
type LightConfig struct {
	EntityConfig
	CommandTopic           string   `json:"cmd_t,omitempty"`
	BrightnessCommandTopic string   `json:"bri_cmd_t,omitempty"`
	BrightnessScale        int      `json:"bri_scl,omitempty"`
	BrightnessStateTopic   string   `json:"bri_stat_t,omitempty"`
	ColorMode              bool     `json:"clrm,omitempty"`
	ColorTempCommandTopic  string   `json:"clr_temp_cmd_t,omitempty"`
	ColorTempStateTopic    string   `json:"clr_temp_stat_t,omitempty"`
	EffectCommandTopic     string   `json:"fx_cmd_t,omitempty"`
	EffectList             []string `json:"fx_list,omitempty"`
	EffectStateTopic       string   `json:"fx_stat_t,omitempty"`
	HsCommandTopic         string   `json:"hs_cmd_t,omitempty"`
	HsStateTopic           string   `json:"hs_stat_t,omitempty"`
	OnCommandType          string   `json:"on_cmd_type,omitempty"`
	PayloadOff             string   `json:"pl_off,omitempty"`
	PayloadOn              string   `json:"pl_on,omitempty"`
	RgbCommandTopic        string   `json:"rgb_cmd_t,omitempty"`
	RgbStateTopic          string   `json:"rgb_stat_t,omitempty"`
	XyCommandTopic         string   `json:"xy_cmd_t,omitempty"`
	XyStateTopic           string   `json:"xy_stat_t,omitempty"`
	WhiteCommandTopic      string   `json:"whit_cmd_t,omitempty"`
	SupportedColorModes    []string `json:"sup_clrm,omitempty"`
	Optimistic             bool     `json:"opt,omitempty"`
	Retain                 bool     `json:"ret,omitempty"`
}

// String returns the JSON representation of the configuration.
func (c LightConfig) String() string {
	data, _ := MarshalConfig(c)
	return string(data)
}

// NewLightConfig creates a new LightConfig.
func NewLightConfig(uniqueID, name, commandTopic, stateTopic string, device Device) LightConfig {
	return LightConfig{
		EntityConfig: EntityConfig{
			UniqueID:   uniqueID,
			Name:       name,
			StateTopic: stateTopic,
			Device:     device,
		},
		CommandTopic: commandTopic,
	}
}

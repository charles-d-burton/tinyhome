package tinyhome

// VacuumConfig is the configuration for a vacuum.
// Source: https://www.home-assistant.io/integrations/vacuum.mqtt/
//go:generate go run github.com/json-iterator/tinygo/gen
type VacuumConfig struct {
	EntityConfig
	CommandTopic          string   `json:"cmd_t,omitempty"`
	BatteryLevelTopic     string   `json:"bat_lev_t,omitempty"`
	BatteryLevelTemplate  string   `json:"bat_lev_tpl,omitempty"`
	ChargingTopic         string   `json:"chrg_t,omitempty"`
	ChargingTemplate      string   `json:"chrg_tpl,omitempty"`
	CleaningTopic         string   `json:"cln_t,omitempty"`
	CleaningTemplate      string   `json:"cln_tpl,omitempty"`
	DockedTopic           string   `json:"dock_t,omitempty"`
	DockedTemplate        string   `json:"dock_tpl,omitempty"`
	ErrorTopic            string   `json:"err_t,omitempty"`
	ErrorTemplate         string   `json:"err_tpl,omitempty"`
	FanSpeedTopic         string   `json:"fanspd_t,omitempty"`
	FanSpeedTemplate      string   `json:"fanspd_tpl,omitempty"`
	FanSpeedList          []string `json:"fanspd_lst,omitempty"`
	PayloadCleanSpot      string   `json:"pl_cln_spot,omitempty"`
	PayloadLocate         string   `json:"pl_loc,omitempty"`
	PayloadReturnToBase   string   `json:"pl_ret,omitempty"`
	PayloadStart          string   `json:"pl_strt,omitempty"`
	PayloadStop           string   `json:"pl_stop,omitempty"`
	PayloadPause          string   `json:"pl_paus,omitempty"`
	PayloadTurnOn         string   `json:"pl_on,omitempty"`
	PayloadTurnOff        string   `json:"pl_off,omitempty"`
	SendCommandTopic      string   `json:"send_cmd_t,omitempty"`
	SetFanSpeedTopic      string   `json:"set_fanspd_t,omitempty"`
	SupportedFeatures     []string `json:"sup_feat,omitempty"`
}

// String returns the JSON representation of the configuration.
func (c VacuumConfig) String() string {
	data, _ := MarshalConfig(c)
	return string(data)
}

// NewVacuumConfig creates a new VacuumConfig.
func NewVacuumConfig(uniqueID, name, commandTopic string, device Device) VacuumConfig {
	return VacuumConfig{
		EntityConfig: EntityConfig{
			UniqueID: uniqueID,
			Name:     name,
			Device:   device,
		},
		CommandTopic: commandTopic,
	}
}

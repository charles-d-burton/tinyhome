package tinyhome

// LockConfig is the configuration for a lock.
// Source: https://www.home-assistant.io/integrations/lock.mqtt/
//go:generate go run github.com/json-iterator/tinygo/gen
type LockConfig struct {
	EntityConfig
	CommandTopic       string `json:"cmd_t,omitempty"`
	PayloadLock        string `json:"pl_lock,omitempty"`
	PayloadUnlock      string `json:"pl_unlk,omitempty"`
	PayloadOpen        string `json:"pl_open,omitempty"`
	StateLocked        string `json:"stat_locked,omitempty"`
	StateUnlocked      string `json:"stat_unlocked,omitempty"`
	StateLocking       string `json:"stat_locking,omitempty"`
	StateUnlocking     string `json:"stat_unlocking,omitempty"`
	StateJamming       string `json:"stat_jamming,omitempty"`
	Optimistic         bool   `json:"opt,omitempty"`
	Retain             bool   `json:"ret,omitempty"`
}

// String returns the JSON representation of the configuration.
func (c LockConfig) String() string {
	data, _ := MarshalConfig(c)
	return string(data)
}

// NewLockConfig creates a new LockConfig.
func NewLockConfig(uniqueID, name, commandTopic, stateTopic string, device Device) LockConfig {
	return LockConfig{
		EntityConfig: EntityConfig{
			UniqueID:   uniqueID,
			Name:       name,
			StateTopic: stateTopic,
			Device:     device,
		},
		CommandTopic: commandTopic,
	}
}
